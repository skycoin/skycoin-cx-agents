package cxtetrismatch

import (
	"bytes"
	"context"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3/vt"
	cxtcell "github.com/skycoin/cx-tcell"
	extension "github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

const matchTestDeadline = 30 * time.Second

func TestMain(m *testing.M) {
	if err := extension.LibraryRegister(cxtcell.Library()); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// matchTestPlayer is one side of a match: its screen, its keys and what it
// printed.
type matchTestPlayer struct {
	matchTestPlayerLock     sync.Mutex
	matchTestPlayerTerminal vt.MockTerm
	matchTestPlayerKeys     []byte
	matchTestPlayerPrinted  bytes.Buffer
	matchTestPlayerStop     context.CancelFunc
	matchTestPlayerEnd      chan struct{}
}

func (player *matchTestPlayer) ScreenSizeGet() (int32, int32) { return 80, 24 }

func (player *matchTestPlayer) ScreenRawSet(bool) bool { return true }

func (player *matchTestPlayer) ScreenWrite(sequence []byte) {
	player.matchTestPlayerLock.Lock()
	defer player.matchTestPlayerLock.Unlock()
	_, _ = player.matchTestPlayerTerminal.Write(sequence)
}

func (player *matchTestPlayer) ScreenInputRead(buffer []byte) int {
	player.matchTestPlayerLock.Lock()
	defer player.matchTestPlayerLock.Unlock()
	count := copy(buffer, player.matchTestPlayerKeys)
	player.matchTestPlayerKeys = player.matchTestPlayerKeys[count:]
	return count
}

// Write takes what the program prints.
func (player *matchTestPlayer) Write(printed []byte) (int, error) {
	player.matchTestPlayerLock.Lock()
	defer player.matchTestPlayerLock.Unlock()
	return player.matchTestPlayerPrinted.Write(printed)
}

func (player *matchTestPlayer) keysType(keys string) {
	player.matchTestPlayerLock.Lock()
	defer player.matchTestPlayerLock.Unlock()
	player.matchTestPlayerKeys = append(player.matchTestPlayerKeys, keys...)
}

func matchTestPlayerStart(t *testing.T, arguments ...string) *matchTestPlayer {
	t.Helper()
	terminal := vt.NewMockTerm(vt.MockOptSize{X: 80, Y: 24})
	if err := terminal.Start(); err != nil {
		t.Fatal(err)
	}
	// Nobody answers the questions the program asks the terminal, as when it
	// starts in a visor before a player opens its screen.
	go func() { _, _ = io.Copy(io.Discard, terminal) }()
	t.Cleanup(func() { _ = terminal.Close() })
	ctx, stop := context.WithCancel(context.Background())
	player := &matchTestPlayer{matchTestPlayerTerminal: terminal, matchTestPlayerStop: stop, matchTestPlayerEnd: make(chan struct{})}
	root := t.TempDir()
	go func() {
		defer close(player.matchTestPlayerEnd)
		code, err := Run(arguments, RunOptions{
			RunOptionsStdoutWriter: player,
			RunOptionsStderrWriter: player,
			RunOptionsScreen:       player,
			RunOptionsStopContext:  ctx,
			RunOptionsSourceRoot:   root,
		})
		if code != 0 || err != nil {
			t.Errorf("%v ended with code %d, %v: %s", arguments, code, err, player.printedText())
		}
	}()
	t.Cleanup(func() {
		stop()
		<-player.matchTestPlayerEnd
	})
	return player
}

func (player *matchTestPlayer) printedText() string {
	player.matchTestPlayerLock.Lock()
	defer player.matchTestPlayerLock.Unlock()
	return player.matchTestPlayerPrinted.String()
}

func (player *matchTestPlayer) drawnText() string {
	player.matchTestPlayerLock.Lock()
	defer player.matchTestPlayerLock.Unlock()
	var text strings.Builder
	for row := range vt.Row(24) {
		for column := range vt.Col(80) {
			cell := player.matchTestPlayerTerminal.GetCell(vt.Coord{X: column, Y: row}).C
			if cell == "" {
				cell = " "
			}
			text.WriteString(cell)
		}
		text.WriteString("\n")
	}
	return text.String()
}

// matchTestTextWait returns text once it holds wanted count times.
func matchTestTextWait(t *testing.T, text func() string, wanted string, count int) string {
	t.Helper()
	for start := time.Now(); time.Since(start) < matchTestDeadline; time.Sleep(5 * time.Millisecond) {
		if strings.Count(text(), wanted) >= count {
			return text()
		}
	}
	t.Fatalf("%q did not come %d times:\n%s", wanted, count, text())
	return ""
}

// resultWait returns the result line of match number count.
func (player *matchTestPlayer) resultWait(t *testing.T, count int) string {
	t.Helper()
	matchTestTextWait(t, player.printedText, " ended by ", count)
	var results []string
	for _, line := range strings.Split(matchTestTextWait(t, player.printedText, "\n", 1), "\n") {
		if strings.Contains(line, " ended by ") {
			results = append(results, line)
		}
	}
	return results[count-1]
}

func (player *matchTestPlayer) endWait(t *testing.T) {
	t.Helper()
	select {
	case <-player.matchTestPlayerEnd:
	case <-time.After(matchTestDeadline):
		t.Fatal("the program did not end")
	}
}

// matchTestLink carries connections from its port to the port of the host,
// as a skynet forward does, until it is cut.
type matchTestLink struct {
	matchTestLinkListener    net.Listener
	matchTestLinkHost        string
	matchTestLinkLock        sync.Mutex
	matchTestLinkCut         bool
	matchTestLinkConnections []net.Conn
}

func matchTestLinkStart(t *testing.T, hostPort string) *matchTestLink {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	link := &matchTestLink{matchTestLinkListener: listener, matchTestLinkHost: "127.0.0.1:" + hostPort}
	t.Cleanup(func() {
		_ = listener.Close()
		link.cutSet(true)
	})
	go func() {
		for {
			guest, err := listener.Accept()
			if err != nil {
				return
			}
			host, err := net.Dial("tcp", link.matchTestLinkHost)
			if err != nil {
				_ = guest.Close()
				continue
			}
			link.matchTestLinkLock.Lock()
			link.matchTestLinkConnections = append(link.matchTestLinkConnections, guest, host)
			if link.matchTestLinkCut {
				_, _ = guest.Close(), host.Close()
			}
			link.matchTestLinkLock.Unlock()
			for _, ends := range [][2]net.Conn{{guest, host}, {host, guest}} {
				go func() {
					_, _ = io.Copy(ends[0], ends[1])
					_, _ = ends[0].Close(), ends[1].Close()
				}()
			}
		}
	}()
	return link
}

func (link *matchTestLink) port() string {
	return strconv.Itoa(link.matchTestLinkListener.Addr().(*net.TCPAddr).Port)
}

// cutSet closes every connection, and with cut the later ones too.
func (link *matchTestLink) cutSet(cut bool) {
	link.matchTestLinkLock.Lock()
	defer link.matchTestLinkLock.Unlock()
	link.matchTestLinkCut = cut
	for _, connection := range link.matchTestLinkConnections {
		_ = connection.Close()
	}
	link.matchTestLinkConnections = nil
}

// portFree returns a port nothing listens on.
func portFree(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	return strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
}

func matchTestPairStart(t *testing.T, arguments ...string) (host *matchTestPlayer, guest *matchTestPlayer, link *matchTestLink) {
	t.Helper()
	port := portFree(t)
	link = matchTestLinkStart(t, port)
	host = matchTestPlayerStart(t, append([]string{"++match=host", "++port=" + port, "++seed=11"}, arguments...)...)
	guest = matchTestPlayerStart(t, append([]string{"++match=guest", "++port=" + link.port()}, arguments...)...)
	return host, guest, link
}

// Two programs in one process play a whole match by themselves, over a link
// that is cut twice, and both print the same result.
func TestIntegrationMatchSameResultOverLostConnection(t *testing.T) {
	host, guest, link := matchTestPairStart(t, "++player=auto", "++move-milliseconds=5")
	for lost := 1; lost <= 2; lost++ {
		matchTestTextWait(t, host.drawnText, "blocks "+strconv.Itoa(8*lost), 1)
		link.cutSet(true)
		matchTestTextWait(t, host.printedText, "match 11: connection lost", lost)
		matchTestTextWait(t, guest.printedText, "match 11: connection lost", lost)
		link.cutSet(false)
		matchTestTextWait(t, host.printedText, "match 11: connection back", lost)
		matchTestTextWait(t, guest.printedText, "match 11: connection back", lost)
	}
	hostResult, guestResult := host.resultWait(t, 1), guest.resultWait(t, 1)
	if hostResult != guestResult || !strings.HasPrefix(hostResult, "match 11 ended by score, winner ") {
		t.Errorf("the host printed %q and the guest %q", hostResult, guestResult)
	}
	t.Log(hostResult)
}

// A connection that stays away ends the match on both sides, and nobody wins.
func TestIntegrationMatchConnectionLostEnds(t *testing.T) {
	host, guest, link := matchTestPairStart(t, "++player=auto", "++resume-seconds=1")
	matchTestTextWait(t, guest.printedText, "match 11: connected", 1)
	time.Sleep(300 * time.Millisecond)
	link.cutSet(true)
	for _, player := range []*matchTestPlayer{host, guest} {
		if result := player.resultWait(t, 1); !strings.HasPrefix(result, "match 11 ended by connection-lost, winner none, ") {
			t.Errorf("result %q", result)
		}
		matchTestTextWait(t, player.drawnText, "nobody wins, the connection was lost", 1)
	}
}

// Players type their keys: Enter when ready, a drop each, and Esc, which
// loses the match. Enter then starts another one.
func TestIntegrationMatchKeysLeaveAndAgain(t *testing.T) {
	host, guest, _ := matchTestPairStart(t)
	for _, player := range []*matchTestPlayer{host, guest} {
		matchTestTextWait(t, player.drawnText, "press Enter when you are ready", 1)
	}
	guest.keysType("\r")
	matchTestTextWait(t, guest.drawnText, "waiting for the other player to press Enter", 1)
	host.keysType("\r")
	matchTestTextWait(t, guest.drawnText, "playing", 1)
	host.keysType("s")
	matchTestTextWait(t, guest.drawnText, "blocks 1", 1)
	guest.keysType("s")
	time.Sleep(200 * time.Millisecond)
	guest.keysType("\x1b")
	guest.endWait(t)
	hostResult, guestResult := host.resultWait(t, 1), guest.resultWait(t, 1)
	if hostResult != guestResult || !strings.HasPrefix(hostResult, "match 11 ended by leave, winner host, host rows 0 blocks 1 ") || !strings.Contains(hostResult, "guest rows 0 blocks 1 ") {
		t.Errorf("the host printed %q and the guest %q", hostResult, guestResult)
	}
	matchTestTextWait(t, host.drawnText, "you win, the other player left", 1)
}

// Enter after a match starts the next one, in which that player is ready.
func TestIntegrationMatchAgain(t *testing.T) {
	host, guest, link := matchTestPairStart(t, "++resume-seconds=1")
	both := []*matchTestPlayer{host, guest}
	for _, player := range both {
		matchTestTextWait(t, player.drawnText, "press Enter when you are ready", 1)
		player.keysType("\r")
	}
	for _, player := range both {
		matchTestTextWait(t, player.drawnText, "playing", 1)
	}
	link.cutSet(true)
	for _, player := range both {
		player.resultWait(t, 1)
	}
	link.cutSet(false)
	for _, player := range both {
		matchTestTextWait(t, player.printedText, ": connected\n", 2)
		player.keysType("\r")
	}
	matchTestTextWait(t, host.drawnText, "playing", 1)
	host.keysType("s")
	matchTestTextWait(t, guest.drawnText, "blocks 1", 1)
}

func TestFunctionalMatchArgumentsRefused(t *testing.T) {
	var printed bytes.Buffer
	code, err := Run([]string{"++match=both"}, RunOptions{RunOptionsStdoutWriter: &printed, RunOptionsStderrWriter: &printed, RunOptionsSourceRoot: t.TempDir()})
	if code != 1 || err != nil || !strings.Contains(printed.String(), "++match must be host or guest") {
		t.Errorf("code %d, %v: %s", code, err, printed.String())
	}
}
