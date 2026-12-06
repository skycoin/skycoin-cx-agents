package main

import (
	"bytes"
	"strings"
	"syscall"
	"testing"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// loopProgram is a CX program that runs for about a second.
const loopProgram = "package main\n\nimport \"sys/string\"\n\nfunc main() {\n\tvar n i32 = 0\n\tfor i := 0; i < 20000000; i++ {\n\t\tn = n + 1\n\t}\n\tstring.PrintLine(i32.str(n))\n}\n"

// threeSteps writes a file in each of three model steps, the first with
// a run_cx of about a second, so a pause after round 1 lands in the turn.
func threeSteps() string {
	return toolDirective("write_file", map[string]any{"path": "/spiffs/loop.cx", "content": loopProgram}) +
		toolDirective("write_file", map[string]any{"path": "/spiffs/one.txt", "content": "one"}) +
		"[[then]]" + toolDirective("run_cx", map[string]any{"files": []string{"/spiffs/loop.cx"}}) +
		toolDirective("write_file", map[string]any{"path": "/spiffs/two.txt", "content": "two"}) +
		"[[then]]" + toolDirective("write_file", map[string]any{"path": "/spiffs/three.txt", "content": "three"})
}

func (e *e2e) sandboxTree(name string) string {
	e.t.Helper()
	var shown api.Sandbox
	e.json(&shown, "sandbox", "show", name)
	return shown.TreeHash
}

// runRoundsWait polls until the run's live turn has done rounds model
// rounds. The totals of a live turn are only in the turn record, so this
// waits on the tape the client writes instead: it waits for the state.
func (e *e2e) runPauseAfterStart(id string) api.Run {
	e.t.Helper()
	e.run("run", "pause", id)
	return e.runWaitState(id, api.RunStatePaused)
}

// TestIntegrationPauseResume is the T58e acceptance.
func TestIntegrationPauseResume(t *testing.T) {
	cx := cxPath(t)
	e := e2eStart(t, cx, "-hold-seconds", "3")
	for _, name := range []string{"plain", "paused", "held", "killed"} {
		e.run("sandbox", "create", name)
	}
	common := []string{"-agent", "femtoclaw", "-message", threeSteps(), "-clock", "1796225984", "-code-tools", "run_cx"}

	plain := e.runStartWait(append([]string{"-sandbox", "plain", "-cache", "off"}, common...)...)
	if plain.State != api.RunStateIdle || plain.Turns[0].Totals.Rounds != 4 {
		t.Fatalf("unpaused run: %s %+v", plain.State, plain.Turns[0].Totals)
	}
	plainTape := e.tape(plain.Identifier, 1)
	plainTree := e.sandboxTree("plain")

	// A pause right after start holds the first host boundary; nothing of
	// the turn has happened, the hold keeps it so, and resume ends with the
	// tape of the unpaused run.
	var started api.Run
	e.json(&started, append([]string{"run", "start", "-sandbox", "paused", "-cache", "off"}, common...)...)
	paused := e.runPauseAfterStart(started.Identifier)
	if paused.Boundary != api.BoundaryModel || paused.Reason != api.ReasonUser {
		t.Fatalf("paused at %q for %q", paused.Boundary, paused.Reason)
	}
	time.Sleep(time.Second)
	if again := e.runWaitState(started.Identifier, api.RunStatePaused); again.Boundary != api.BoundaryModel {
		t.Fatalf("hold moved to %s", again.Boundary)
	}
	if out, err := e.runErr("run", "send", started.Identifier, "more"); err == nil || !strings.Contains(out, api.CodeRunStateInvalid) || !strings.Contains(out, "resume it first") || !strings.Contains(out, "run resume "+started.Identifier) {
		t.Fatalf("send to a paused run: %v %s", err, out)
	}
	e.run("run", "resume", started.Identifier)
	resumed := e.runWait(started.Identifier)
	if resumed.State != api.RunStateIdle || !bytes.Equal(e.tape(resumed.Identifier, 1), plainTape) {
		t.Fatalf("resumed run: %s, tape same %v", resumed.State, bytes.Equal(e.tape(resumed.Identifier, 1), plainTape))
	}
	if e.sandboxTree("paused") != plainTree {
		t.Fatal("the paused run left other files than the unpaused one")
	}

	// A pause held past -hold-seconds becomes a checkpoint: the process is
	// ended and the folder is back at the turn start. Resume reruns the
	// turn from the tape it left (T58j), and the end tree is the unpaused one.
	startTree := e.sandboxTree("held")
	e.json(&started, append([]string{"run", "start", "-sandbox", "held"}, common...)...)
	held := e.runWaitAfterRound(started.Identifier)
	if held.Boundary != api.BoundaryModel && held.Boundary != api.BoundaryTool {
		t.Fatalf("held at %q", held.Boundary)
	}
	checkpointed := e.runWaitState(started.Identifier, api.RunStateCheckpointed)
	if checkpointed.Reason != api.ReasonHoldLimit || !checkpointed.Turns[0].Interrupted {
		t.Fatalf("checkpoint: %s %+v", checkpointed.Reason, checkpointed.Turns[0])
	}
	if tree := e.sandboxTree("held"); tree != startTree {
		t.Fatal("the checkpoint did not put the folder back at the turn start")
	}
	e.run("run", "resume", started.Identifier)
	rerun := e.runWait(started.Identifier)
	if rerun.State != api.RunStateIdle || len(rerun.Turns) != 1 || rerun.Turns[0].Interrupted {
		t.Fatalf("rerun: %s %+v", rerun.State, rerun.Turns)
	}
	if e.sandboxTree("held") != plainTree || !bytes.Equal(e.tape(rerun.Identifier, 1), plainTape) {
		t.Fatal("the rerun of the checkpoint ended with other files or another tape than the unpaused run")
	}

	// A server ended mid turn comes back with the run checkpointed and the
	// folder at the turn start, by SIGTERM and by SIGKILL.
	for _, signal := range []syscall.Signal{syscall.SIGTERM, syscall.SIGKILL} {
		startTree = e.sandboxTree("killed")
		e.json(&started, append([]string{"run", "start", "-sandbox", "killed"}, common...)...)
		e.runWaitAfterRound(started.Identifier)
		e.server.Process.Signal(signal)
		<-e.done
		e.server = nil
		e.restart()
		recovered := e.runWaitState(started.Identifier, api.RunStateCheckpointed)
		if recovered.Reason != api.ReasonServerStop {
			t.Fatalf("%v: reason %s", signal, recovered.Reason)
		}
		if e.sandboxTree("killed") != startTree {
			t.Fatalf("%v: the folder is not at the turn start", signal)
		}
		e.run("run", "resume", started.Identifier)
		if done := e.runWait(started.Identifier); done.State != api.RunStateIdle {
			t.Fatalf("%v: resume after restart: %s", signal, done.State)
		}
	}

	// Stop without -force ends the turn at its next boundary and keeps the
	// whole turns.
	e.json(&started, append([]string{"run", "start", "-sandbox", "plain"}, common...)...)
	var stopped api.Run
	e.json(&stopped, "run", "stop", started.Identifier)
	stopped = e.runWait(started.Identifier)
	if stopped.State != api.RunStateStopped {
		t.Fatalf("stop: %s", stopped.State)
	}
	if out, err := e.runErr("run", "pause", stopped.Identifier); err == nil {
		t.Fatalf("pause of a stopped run: %s", out)
	}
}

// runWaitAfterRound pauses the run once its first model round is done, so
// the hold lands on the run_cx of step 1 or on request 2.
func (e *e2e) runWaitAfterRound(id string) api.Run {
	e.t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for {
		var r api.Run
		e.json(&r, "run", "show", id)
		if r.Turns[len(r.Turns)-1].Totals.Rounds >= 1 || r.Totals.Rounds >= 1 {
			break
		}
		if time.Now().After(deadline) || !api.RunActive(r.State) {
			e.t.Fatalf("run %s did no round: %s", id, r.State)
		}
		time.Sleep(10 * time.Millisecond)
	}
	e.run("run", "pause", id)
	return e.runWaitState(id, api.RunStatePaused)
}
