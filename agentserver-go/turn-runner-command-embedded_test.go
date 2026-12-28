package agentserver

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// TestMain makes the test binary the run client, as the server binary is,
// since a server under test names os.Executable in ++host-client-command.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "client" {
		if err := ClientRun(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "agent-server client:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// turnRunnerCase is a recorded agent run of the agent tests: the spiffs/
// files and clock values of a committed test and the messages of its turns.
type turnRunnerCase struct {
	agent    string
	fixture  string
	messages []string
}

var turnRunnerCases = []turnRunnerCase{
	{"femtoclaw", "../t0-femtoclaw-cx.test/before-after", []string{"Hi, I am Sam", "What time is it? Also read /spiffs/memory/MEMORY.md"}},
	{"cx-agent", "../t0-cx-agent-cx.test/replay-determinism", []string{
		"Read /spiffs/notes/a.txt and tell me the time.",
		`Edit and list. [[tool edit_file {"path":"/spiffs/notes/a.txt","old_string":"line two","new_string":"line 2"}]] [[tool list_dir {"prefix":"/spiffs/notes/"}]] [[then]] [[tool list_dir {}]] [[tool get_current_time {}]]`,
		// A failed model request ends cx-agent with os.Exit(1).
		"This one fails. [[status 502 retry-after 0]]",
	}},
}

// turnRunnerTurn is what a runner left of one turn.
type turnRunnerTurn struct {
	exitCode int
	tape     []byte
	stdout   []byte
	tree     string
	// interruptedTape is the tape a checkpoint left, before the resume.
	interruptedTape []byte
}

// TestIntegrationTurnRunnerTapeIdentity records the same runs with the process runner
// and the in-process runner, against the stub model, and wants the same
// tape, output, exit code and spiffs/ tree from both. The checkpoint runs
// end the last turn at a model request, which kills the process or cancels
// the in-process run, and resume it from the tape it left.
func TestIntegrationTurnRunnerTapeIdentity(t *testing.T) {
	cx, err := filepath.Abs("../build/microagents/cx")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cx); err != nil {
		t.Skip("no cx at ../build/microagents/cx, make cx builds it")
	}
	for _, c := range turnRunnerCases {
		for _, executor := range []string{api.ExecutorOld, api.ExecutorAuto} {
			for _, checkpoint := range []bool{false, true} {
				name := c.agent + "/" + executor
				if checkpoint {
					name += "/checkpoint"
				}
				t.Run(name, func(t *testing.T) {
					turnRunnerCompare(t, turnRunnerRecord(t, cx, turnRunnerKindCommand, c, executor, checkpoint), turnRunnerRecord(t, cx, turnRunnerKindEmbedded, c, executor, checkpoint))
				})
			}
		}
	}
}

// turnRunnerCompare wants the turns of the in-process runner, embedded, to
// be those of the process runner, command.
func turnRunnerCompare(t *testing.T, command, embedded []turnRunnerTurn) {
	t.Helper()
	if len(embedded) != len(command) {
		t.Fatalf("%d turns, process runner %d", len(embedded), len(command))
	}
	if !bytes.Contains(command[0].tape, []byte("net-reply\t200")) {
		t.Fatalf("the process runner's first tape has no model reply:\n%s", command[0].tape)
	}
	for i := range command {
		want, got := command[i], embedded[i]
		t.Logf("turn %d: exit code %d, tape %d bytes, interrupted tape %d bytes, output %q", i+1, want.exitCode, len(want.tape), len(want.interruptedTape), want.stdout)
		if got.exitCode != want.exitCode {
			t.Errorf("turn %d: exit code %d, process runner %d", i+1, got.exitCode, want.exitCode)
		}
		if !bytes.Equal(got.tape, want.tape) {
			t.Errorf("turn %d: the tapes differ\nprocess:\n%s\nin-process:\n%s", i+1, want.tape, got.tape)
		}
		if !bytes.Equal(got.interruptedTape, want.interruptedTape) {
			t.Errorf("turn %d: the interrupted tapes differ\nprocess:\n%s\nin-process:\n%s", i+1, want.interruptedTape, got.interruptedTape)
		}
		if !bytes.Equal(got.stdout, want.stdout) {
			t.Errorf("turn %d: the output differs\nprocess: %q\nin-process: %q", i+1, want.stdout, got.stdout)
		}
		if got.tree != want.tree {
			t.Errorf("turn %d: spiffs/ tree %s, process runner %s", i+1, got.tree, want.tree)
		}
	}
}

// turnRunnerRecord records c on a new server with the runner of kind and
// returns its turns. With checkpoint the last turn is paused at its first
// model request, checkpointed by the hold limit and resumed.
func turnRunnerRecord(t *testing.T, cx, kind string, c turnRunnerCase, executor string, checkpoint bool, serverChanges ...func(*server)) []turnRunnerTurn {
	t.Helper()
	s, h := serverTest(t, cx, func(o *serverOptions) {
		o.turnRunnerKind = kind
		if checkpoint {
			o.holdSeconds = 1
		}
	})
	if kind == turnRunnerKindEmbedded {
		// The in-process runner must answer the client in Go, never start it.
		s.clientBinary = filepath.Join(t.TempDir(), "no-such-client")
	}
	for _, change := range serverChanges {
		change(s)
	}
	client := api.ClientMake(h.URL, s.token)
	if _, err := client.SandboxCreate(api.SandboxCreate{SandboxName: "tape"}); err != nil {
		t.Fatal(err)
	}
	matches, err := filepath.Glob(c.fixture + ".spiffs+*")
	if err != nil {
		t.Fatal(err)
	}
	for _, match := range matches {
		content, err := os.ReadFile(match)
		if err != nil {
			t.Fatal(err)
		}
		path := strings.ReplaceAll(strings.TrimPrefix(match, c.fixture+".spiffs+"), "+", "/")
		if _, err := client.FileWrite("tape", path, content); err != nil {
			t.Fatal(err)
		}
	}
	var clock []int64
	clockText, err := os.ReadFile(c.fixture + ".clock.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Fields(string(clockText)) {
		second, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		clock = append(clock, second)
	}
	maxCost := 0.0
	started, err := client.RunStart(api.RunStart{Sandbox: "tape", Agent: c.agent, UserRequestText: c.messages[0], Mode: api.ModeRecord, Backend: api.BackendStub, Cache: api.CacheOff, Executor: executor, Clock: clock, MaxCostUSD: &maxCost})
	if err != nil {
		t.Fatal(err)
	}
	ended := turnRunnerWait(t, client, started.Identifier)
	for i, message := range c.messages[1:] {
		if _, err := client.RunSend(started.Identifier, message); err != nil {
			t.Fatal(err)
		}
		if checkpoint && i == len(c.messages)-2 {
			// The turn compiles for longer than this takes, so the pause is
			// asked before its first model request.
			if _, err := client.RunPause(started.Identifier); err != nil {
				t.Fatal(err)
			}
			held := turnRunnerWait(t, client, started.Identifier)
			if held.State != api.RunStateCheckpointed || held.Reason != api.ReasonHoldLimit {
				t.Fatalf("%s runner: the paused turn ended %s, %s", kind, held.State, held.Reason)
			}
			if _, err := client.RunResume(started.Identifier, api.RunResume{}); err != nil {
				t.Fatal(err)
			}
		}
		ended = turnRunnerWait(t, client, started.Identifier)
	}
	if ended.State != api.RunStateIdle {
		t.Fatalf("%s runner: run %s, %s", kind, ended.State, ended.Reason)
	}
	var turns []turnRunnerTurn
	for _, turn := range ended.Turns {
		read := func(suffix string) []byte {
			content, err := os.ReadFile(filepath.Join(s.runDir(started.Identifier), fmt.Sprintf("turn-%d.%s", turn.TurnIndex, suffix)))
			if err != nil {
				t.Fatal(err)
			}
			return content
		}
		recorded := turnRunnerTurn{exitCode: turn.ExitCode, tape: read("tape"), stdout: read("stdout.txt"), tree: turn.EndSnapshot}
		if checkpoint && turn.TurnIndex == len(ended.Turns) {
			// Only an agent that streams its tape, femtoclaw, leaves one.
			recorded.interruptedTape, _ = os.ReadFile(filepath.Join(s.runDir(started.Identifier), fmt.Sprintf("turn-%d.interrupted.tape", turn.TurnIndex)))
		}
		turns = append(turns, recorded)
	}
	return turns
}

// turnRunnerWait waits until the run's turn has ended.
func turnRunnerWait(t *testing.T, client *api.Client, id string) api.Run {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	for time.Now().Before(deadline) {
		shown, err := client.RunShow(id)
		if err != nil {
			t.Fatal(err)
		}
		if !api.RunActive(shown.State) {
			return shown
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("run %s did not end", id)
	return api.Run{}
}

// turnRunnerOverlap is a runner that holds each turn at its start until all
// the turns of the test are there, so they overlap, and counts how many ran
// at once.
type turnRunnerOverlap struct {
	turnRunner
	arrived chan struct{}
	active  *atomic.Int32
	peak    *atomic.Int32
}

func (runner turnRunnerOverlap) turnProgramRun(ctx context.Context, program turnProgram) turnProgramEnd {
	runner.arrived <- struct{}{}
	for len(runner.arrived) < cap(runner.arrived) {
		time.Sleep(10 * time.Millisecond)
	}
	now := runner.active.Add(1)
	defer runner.active.Add(-1)
	for peak := runner.peak.Load(); now > peak && !runner.peak.CompareAndSwap(peak, now); peak = runner.peak.Load() {
	}
	return runner.turnRunner.turnProgramRun(ctx, program)
}

// turnRunnerCxFind returns the cx the tests run, or skips the test.
func turnRunnerCxFind(t *testing.T) string {
	t.Helper()
	cx, err := filepath.Abs("../build/microagents/cx")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cx); err != nil {
		t.Skip("no cx at ../build/microagents/cx, make cx builds it")
	}
	return cx
}

// TestIntegrationTurnRunnerEmbeddedConcurrent runs the first turn of two different runs
// in the process at the same time and wants each tape to be the tape of the
// process runner.
func TestIntegrationTurnRunnerEmbeddedConcurrent(t *testing.T) {
	cx := turnRunnerCxFind(t)
	cases := make([]turnRunnerCase, len(turnRunnerCases))
	for i, c := range turnRunnerCases {
		c.messages = c.messages[:1]
		cases[i] = c
	}
	command := make([][]turnRunnerTurn, len(cases))
	for i, c := range cases {
		command[i] = turnRunnerRecord(t, cx, turnRunnerKindCommand, c, api.ExecutorAuto, false)
	}
	overlap := turnRunnerOverlap{arrived: make(chan struct{}, len(cases)), active: new(atomic.Int32), peak: new(atomic.Int32)}
	embedded := make([][]turnRunnerTurn, len(cases))
	t.Run("record", func(t *testing.T) {
		for i, c := range cases {
			t.Run(c.agent, func(t *testing.T) {
				t.Parallel()
				embedded[i] = turnRunnerRecord(t, cx, turnRunnerKindEmbedded, c, api.ExecutorAuto, false, func(s *server) {
					runner := overlap
					runner.turnRunner = s.turnRunner
					s.turnRunner = runner
				})
			})
		}
	})
	if t.Failed() {
		return
	}
	if peak := overlap.peak.Load(); peak != int32(len(cases)) {
		t.Fatalf("%d turns ran at once, want %d", peak, len(cases))
	}
	for i, c := range cases {
		t.Run("compare/"+c.agent, func(t *testing.T) {
			turnRunnerCompare(t, command[i], embedded[i])
		})
	}
}

// TestIntegrationTurnRunnerEmbeddedStop stops a turn while it runs in the process and
// wants a stopped run with the cancelled result and no panic.
func TestIntegrationTurnRunnerEmbeddedStop(t *testing.T) {
	cx := turnRunnerCxFind(t)
	s, h := serverTest(t, cx, func(o *serverOptions) { o.turnRunnerKind = turnRunnerKindEmbedded })
	s.clientBinary = filepath.Join(t.TempDir(), "no-such-client")
	client := api.ClientMake(h.URL, s.token)
	if _, err := client.SandboxCreate(api.SandboxCreate{SandboxName: "stop"}); err != nil {
		t.Fatal(err)
	}
	maxCost := 0.0
	for _, executor := range []string{api.ExecutorOld, api.ExecutorAuto} {
		started, err := client.RunStart(api.RunStart{Sandbox: "stop", Agent: "femtoclaw", UserRequestText: "Hi, I am Sam", Mode: api.ModeRecord, Backend: api.BackendStub, Cache: api.CacheOff, Executor: executor, MaxCostUSD: &maxCost})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := client.RunStop(started.Identifier, true); err != nil {
			t.Fatal(err)
		}
		ended := turnRunnerWait(t, client, started.Identifier)
		if ended.State != api.RunStateStopped || ended.Reason != api.ReasonUser {
			t.Fatalf("%s: the stopped run is %s, %s", executor, ended.State, ended.Reason)
		}
		if len(ended.Turns) != 1 || ended.Turns[0].ExitCode != -1 {
			t.Fatalf("%s: turns %+v, want one with exit code -1", executor, ended.Turns)
		}
		stderr, err := os.ReadFile(filepath.Join(s.runDir(started.Identifier), "turn-1.stderr.txt"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(stderr), "panic") {
			t.Errorf("%s: the stopped turn panicked: %s", executor, stderr)
		}
	}
}

// TestIntegrationTurnRunnerEmbeddedWithoutCX opens an in-process server with
// no cx binary and no agent folders, as the skywire visor app does, and runs
// a cx-agent turn on the stub model with the cx and cx-agent built in.
func TestIntegrationTurnRunnerEmbeddedWithoutCX(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	t.Chdir(t.TempDir())
	s, h := serverTest(t, "", func(o *serverOptions) {
		o.agentsDir = ""
		o.turnRunnerKind = turnRunnerKindEmbedded
	})
	s.clientBinary = filepath.Join(t.TempDir(), "no-such-client")
	client := api.ClientMake(h.URL, s.token)
	shown, err := client.ServerShow()
	if err != nil {
		t.Fatal(err)
	}
	if shown.CX != "" || !strings.HasPrefix(shown.CXVersion, "built in: ") || shown.AgentsDir != filepath.Join(s.stateFolder, "agents") {
		t.Fatalf("server cx %q, version %q, agents %q", shown.CX, shown.CXVersion, shown.AgentsDir)
	}
	if shown.ExecutionMode != api.ExecutionModeHost || shown.TurnRunner != turnRunnerKindEmbedded || shown.RunsMost < 1 || shown.MemoryBytes <= 0 || shown.HeapBytes <= 0 || shown.Platform == "" {
		t.Fatalf("server engine fields %+v", shown)
	}
	if runtime.GOOS == "linux" && shown.DiskFreeBytes <= 0 {
		t.Fatalf("disk free %d on linux", shown.DiskFreeBytes)
	}
	if _, err := client.SandboxCreate(api.SandboxCreate{SandboxName: "built-in"}); err != nil {
		t.Fatal(err)
	}
	maxCost := 0.0
	started, err := client.RunStart(api.RunStart{Sandbox: "built-in", Agent: api.AgentNameDefault, UserRequestText: "Hi, I am Sam", Mode: api.ModeRecord, Backend: api.BackendStub, Cache: api.CacheOff, Executor: api.ExecutorAuto, MaxCostUSD: &maxCost})
	if err != nil {
		t.Fatal(err)
	}
	ended := turnRunnerWait(t, client, started.Identifier)
	if ended.State != api.RunStateIdle || len(ended.Turns) != 1 || ended.Turns[0].ExitCode != 0 {
		stderr, _ := os.ReadFile(filepath.Join(s.runDir(started.Identifier), "turn-1.stderr.txt"))
		t.Fatalf("run %s, %s, turns %+v\n%s", ended.State, ended.Reason, ended.Turns, stderr)
	}
}
