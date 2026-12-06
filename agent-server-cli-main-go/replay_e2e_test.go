package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

func (e *e2e) checkWait(id string) api.Check {
	e.t.Helper()
	deadline := time.Now().Add(10 * time.Minute)
	for {
		var c api.Check
		e.json(&c, "check", "show", id)
		if c.State != api.CheckStateRunning {
			return c
		}
		if time.Now().After(deadline) {
			e.t.Fatalf("check %s still running", id)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// TestIntegrationReplayAndCheck is the T58g acceptance: a run of two turns that
// writes, edits and runs code replays the same on old and vm, a check on
// old, vm and cx.wasm (when built) twice passes, and one changed byte in a
// tape is reported with the turn and the agent's own message.
func TestIntegrationReplayAndCheck(t *testing.T) {
	cx := cxPath(t)
	e := e2eStart(t, cx)
	var server api.Server
	e.json(&server, "server")
	executors := "old,vm"
	if strings.Contains(strings.Join(server.Executors, ","), "wasm") {
		executors += ",wasm"
	} else {
		t.Log("no build/microagents/cx.wasm, the check runs old and vm only")
	}
	e.run("sandbox", "create", "det")
	turn1 := toolDirective("write_file", map[string]any{"path": "/spiffs/loop.cx", "content": loopProgram}) +
		"[[then]]" + toolDirective("edit_file", map[string]any{"path": "/spiffs/loop.cx", "old_string": "20000000", "new_string": "2000"}) +
		"[[then]]" + toolDirective("run_cx", map[string]any{"files": []string{"/spiffs/loop.cx"}})
	r := e.runStartWait("-sandbox", "det", "-agent", "femtoclaw", "-code-tools", "run_cx", "-message", turn1, "-clock", "1796225984")
	r = e.sendWait(r.Identifier, toolDirective("write_file", map[string]any{"path": "/spiffs/notes.md", "content": "# two\n"}))
	if r.State != api.RunStateIdle || len(r.Turns) != 2 {
		t.Fatalf("run %s %+v", r.State, r.Turns)
	}
	treeBefore := e.sandboxTree("det")

	for _, executor := range []string{"old", "vm"} {
		var started api.Run
		e.json(&started, "replay", r.Identifier, "-executor", executor)
		replayed := e.runWaitState(started.Identifier, api.RunStateFinished)
		if replayed.ReplayOf != r.Identifier || replayed.Replay == nil || !replayed.Replay.Same || len(replayed.Turns) != 2 {
			t.Fatalf("replay on %s: %+v first %+v", executor, replayed.Replay, replayed.Replay.First)
		}
		if replayed.Turns[1].EndSnapshot != r.Turns[1].EndSnapshot {
			t.Fatalf("replay on %s rebuilt another tree", executor)
		}
	}
	if e.sandboxTree("det") != treeBefore {
		t.Fatal("a replay changed the sandbox")
	}

	var started api.Check
	e.json(&started, "check", r.Identifier, "-executors", executors, "-repeats", "2")
	done := e.checkWait(started.Identifier)
	want := len(strings.Split(executors, ",")) * 2 * 2
	if done.Verdict != api.VerdictSame || len(done.Results) != want {
		t.Fatalf("check: %s, %d results, want %d: %+v", done.Verdict, len(done.Results), want, done.First)
	}
	for _, v := range done.Results {
		if v.ChainHash == "" || v.TreeHash == "" || !v.Same {
			t.Fatalf("check values %+v", v)
		}
	}
	if !strings.Contains(e.run("check", "show", started.Identifier), "same") {
		t.Fatal("check show text")
	}

	tapePath := filepath.Join(e.data, "runs", r.Identifier, "turn-1.tape")
	tape, _ := os.ReadFile(tapePath)
	changed := bytes.Replace(tape, []byte("You are FemtoClaw"), []byte("You are FemtoClax"), 1)
	if bytes.Equal(changed, tape) {
		t.Fatal("the tape has no system prompt to change")
	}
	os.WriteFile(tapePath, changed, 0o600)
	e.json(&started, "check", r.Identifier, "-executors", "vm", "-repeats", "1")
	differs := e.checkWait(started.Identifier)
	if differs.Verdict != api.VerdictDiffers || differs.First == nil || differs.First.Turn != 1 || differs.First.ValueName != "tape" || !strings.Contains(differs.First.FailureText, "net-request body") {
		t.Fatalf("changed tape: %s %+v", differs.Verdict, differs.First)
	}
}
