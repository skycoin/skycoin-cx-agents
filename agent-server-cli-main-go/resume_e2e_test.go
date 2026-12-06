package main

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// resumeSteps is a stub run of four model rounds whose first two steps
// run a program of about a second, so a pause after round k holds model
// request k+1.
func resumeSteps() string {
	return toolDirective("write_file", map[string]any{"path": "/spiffs/loop.cx", "content": loopProgram}) +
		toolDirective("run_cx", map[string]any{"files": []string{"/spiffs/loop.cx"}}) +
		"[[then]]" + toolDirective("write_file", map[string]any{"path": "/spiffs/b.txt", "content": "bee"}) +
		toolDirective("run_cx", map[string]any{"files": []string{"/spiffs/loop.cx"}}) +
		"[[then]]" + toolDirective("edit_file", map[string]any{"path": "/spiffs/b.txt", "old_string": "bee", "new_string": "BEE"})
}

// TestIntegrationExactResume is the T58j acceptance: a checkpoint before each of the
// first three model requests of a stub run resumes, with the model cache
// cleared, to a tape and folder byte identical to the unpaused run. zclaw
// has no slow tool to pause behind, so it checkpoints before request 1.
func TestIntegrationExactResume(t *testing.T) {
	cx := cxPath(t)
	e := e2eStart(t, cx, "-hold-seconds", "1")
	zclawSteps := toolDirective("memory_set", map[string]any{"key": "u_color", "value": "blue"}) +
		"[[then]]" + toolDirective("memory_get", map[string]any{"key": "u_color"})
	cases := []struct {
		agent   string
		message string
		rounds  int
		pauses  int
		tools   []string
	}{
		{"femtoclaw", resumeSteps(), 4, 3, []string{"-code-tools", "run_cx"}},
		{"mimiclaw", resumeSteps(), 4, 3, []string{"-code-tools", "run_cx"}},
		{"zclaw", zclawSteps, 3, 1, nil},
	}
	for _, c := range cases {
		common := append([]string{"-agent", c.agent, "-message", c.message, "-clock", "1796225984"}, c.tools...)
		plainBox := c.agent + "-plain"
		e.run("sandbox", "create", plainBox)
		plain := e.runStartWait(append([]string{"-sandbox", plainBox, "-cache", "off"}, common...)...)
		if plain.State != api.RunStateIdle || plain.Turns[0].Totals.Rounds != c.rounds {
			t.Fatalf("%s unpaused run %s %+v", c.agent, plain.State, plain.Turns[0].Totals)
		}
		plainTape := e.tape(plain.Identifier, 1)
		plainTree := e.sandboxTree(plainBox)
		for k := 0; k < c.pauses; k++ {
			sandbox := fmt.Sprintf("%s-resume%d", c.agent, k)
			e.run("sandbox", "create", sandbox)
			var started api.Run
			e.json(&started, append([]string{"run", "start", "-sandbox", sandbox}, common...)...)
			deadline := time.Now().Add(60 * time.Second)
			for {
				var r api.Run
				e.json(&r, "run", "show", started.Identifier)
				if r.Turns[0].Totals.Rounds >= k {
					break
				}
				if time.Now().After(deadline) || !api.RunActive(r.State) {
					t.Fatalf("%s round %d: run %s did not get there", c.agent, k, r.State)
				}
				time.Sleep(10 * time.Millisecond)
			}
			e.run("run", "pause", started.Identifier)
			checkpointed := e.runWaitState(started.Identifier, api.RunStateCheckpointed)
			done := checkpointed.Turns[0].Totals.Rounds
			if done != k {
				t.Logf("%s round %d: the checkpoint came after %d rounds", c.agent, k, done)
			}
			e.run("cache", "clear")
			e.run("run", "resume", started.Identifier)
			resumed := e.runWait(started.Identifier)
			if resumed.State != api.RunStateIdle {
				t.Fatalf("%s round %d: resumed run %s", c.agent, k, resumed.State)
			}
			if !bytes.Equal(e.tape(resumed.Identifier, 1), plainTape) {
				t.Fatalf("%s round %d: the resumed tape differs from the unpaused one", c.agent, k)
			}
			if e.sandboxTree(sandbox) != plainTree {
				t.Fatalf("%s round %d: the resumed folder differs from the unpaused one", c.agent, k)
			}
			if hits := resumed.Turns[0].Totals.CacheHits; hits != 0 {
				t.Fatalf("%s round %d: %d cache hits after the cache was cleared", c.agent, k, hits)
			}
			if asked := resumed.Turns[0].Totals.Rounds; asked != c.rounds-done {
				t.Fatalf("%s round %d: the resume asked the model %d times, want %d", c.agent, k, asked, c.rounds-done)
			}
		}
	}
}
