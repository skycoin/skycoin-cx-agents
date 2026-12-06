package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// TestIntegrationListenPolicy starts the server on loopback and on public
// addresses, with and without -listen-public.
func TestIntegrationListenPolicy(t *testing.T) {
	serverBinary, _ := binariesBuild(t)
	for _, listen := range []string{"0.0.0.0:0", ":0", "192.168.1.2:0"} {
		command := exec.Command(serverBinary, "-data", filepath.Join(t.TempDir(), "data"), "-listen", listen, "-agents", "..", "-cx", cxFake(t))
		if out, err := command.CombinedOutput(); err == nil || !strings.Contains(string(out), "-listen-public") {
			t.Errorf("%s without -listen-public: %v %s", listen, err, out)
		}
	}
	for _, flags := range [][]string{{"-listen", "localhost:0"}, {"-listen", "0.0.0.0:0", "-listen-public"}} {
		e := e2eStart(t, cxFake(t), flags...)
		if strings.HasPrefix(flags[1], "localhost") {
			var server api.Server
			e.json(&server, "server")
			if server.CXVersion != "cx fake" {
				t.Errorf("%v: server %+v", flags, server)
			}
		}
	}
}

// TestIntegrationTokenFile checks that the API token is made once with mode
// 0600, kept over a restart, replaced by -token-rotate, and refused when
// others can read the file.
func TestIntegrationTokenFile(t *testing.T) {
	e := e2eStart(t, cxFake(t))
	path := filepath.Join(e.data, "api.token")
	first := e.token
	if len(first) != 64 {
		t.Fatalf("token %q", first)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("token file %v %v", info, err)
	}
	e.restart()
	if e.token != first {
		t.Fatal("the token changed without -token-rotate")
	}
	e.stop()
	e.args = append(e.args, "-token-rotate")
	serverBinary, _ := binariesBuild(t)
	e.start(serverBinary)
	if e.token == first {
		t.Fatal("-token-rotate kept the token")
	}
	e.stop()
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	args := []string{"-data", e.data, "-listen", "127.0.0.1:0", "-agents", "..", "-cx", cxFake(t)}
	if out, err := exec.Command(serverBinary, args...).CombinedOutput(); err == nil {
		t.Fatalf("a token file readable by others was accepted: %s", out)
	}
}

var runIDPattern = regexp.MustCompile(`^r-[0-9]{8}T[0-9]{6}-[0-9a-f]{4}$`)

// TestIntegrationRunIDOrder starts runs in quick succession, over a restart
// and next to a run id that ended its second, and wants every run id to sort
// after the one before it. It also wants the sandbox and the first run to
// read back the same after the restart.
func TestIntegrationRunIDOrder(t *testing.T) {
	cx := cxPath(t)
	e := e2eStart(t, cx)
	var created api.Sandbox
	e.json(&created, "sandbox", "create", "ids", "-history", "snapshots")
	var ids []string
	for count := 0; count < 6; count++ {
		ids = append(ids, e.runStartWait("-sandbox", "ids", "-agent", "femtoclaw", "-message", "one two\nthree").Identifier)
	}
	var before api.Run
	e.json(&before, "run", "show", ids[0])
	e.restart()
	ids = append(ids, e.runStartWait("-sandbox", "ids", "-agent", "femtoclaw", "-message", "four").Identifier)
	var sandbox api.Sandbox
	e.json(&sandbox, "sandbox", "show", "ids")
	if sandbox.SandboxName != "ids" || sandbox.History != api.HistorySnapshots || !sandbox.Created.Equal(created.Created) {
		t.Fatalf("sandbox after the restart %+v, was %+v", sandbox, created)
	}
	var after api.Run
	e.json(&after, "run", "show", ids[0])
	if after.State != before.State || len(after.Turns) != 1 || after.Turns[0].UserRequestText != before.Turns[0].UserRequestText || after.Turns[0].Answer != before.Turns[0].Answer || after.Turns[0].TapeHash != before.Turns[0].TapeHash || !after.Created.Equal(before.Created) || !reflect.DeepEqual(after.Totals, before.Totals) {
		t.Fatalf("run %s after the restart\n%+v\nbefore it\n%+v", ids[0], after, before)
	}
	if len(before.Turns) != 1 || before.Turns[0].UserRequestText != "one two\nthree" {
		t.Fatalf("the turns of the first run read back as %+v", before.Turns)
	}
	previous := ""
	for _, id := range ids {
		if !runIDPattern.MatchString(id) || id <= previous {
			t.Fatalf("run id %q after %q in %v", id, previous, ids)
		}
		previous = id
	}

	// A run id that ends its second, as 65536 runs in one second would
	// leave, makes the next run take the following second.
	fresh := e2eStart(t, cx)
	secondLast := time.Now().UTC().Add(time.Hour)
	last := "r-" + secondLast.Format("20060102T150405") + "-ffff"
	if err := os.MkdirAll(filepath.Join(fresh.data, "runs", last), 0o700); err != nil {
		t.Fatal(err)
	}
	fresh.run("sandbox", "create", "ids")
	next := fresh.runStartWait("-sandbox", "ids", "-agent", "femtoclaw", "-message", "hi").Identifier
	if want := "r-" + secondLast.Add(time.Second).Format("20060102T150405") + "-0000"; next != want {
		t.Fatalf("the run id after %s is %s, want %s", last, next, want)
	}
}
