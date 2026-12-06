package main

import (
	"strings"
	"testing"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// cxAgentWriteRead writes /spiffs/hello.txt in one model step and reads it
// back in the next, two tool calls of the agent's own tools.
func cxAgentWriteRead() string {
	return toolDirective("write_file", map[string]any{"path": "/spiffs/hello.txt", "content": "hi"}) +
		"[[then]]" + toolDirective("read_file", map[string]any{"path": "/spiffs/hello.txt"})
}

// TestIntegrationRunCxAgentStarts wants cx-agent first in the agent list and a run
// start with no -agent to run cx-agent on the stub, which writes its file
// into the sandbox.
func TestIntegrationRunCxAgentStarts(t *testing.T) {
	e := e2eStart(t, cxPath(t))
	var agents []api.Agent
	e.json(&agents, "agent", "list")
	if len(agents) == 0 || agents[0].AgentName != "cx-agent" {
		t.Fatalf("agents %+v", agents)
	}
	e.run("sandbox", "create", "cx")
	r := e.runStartWait("-sandbox", "cx", "-message", cxAgentWriteRead())
	if r.Agent != "cx-agent" || r.State != api.RunStateIdle || len(r.Turns) != 1 || r.Turns[0].ExitCode != 0 {
		t.Fatalf("cx-agent run %s %+v", r.State, r.Turns)
	}
	if got := e.fileOr("cx", "hello.txt"); got != "hi" {
		t.Fatalf("hello.txt %q", got)
	}
	if !strings.Contains(r.Turns[0].Answer, "the tools returned 1 result(s):\nhi") {
		t.Fatalf("answer %q", r.Turns[0].Answer)
	}
}

// TestIntegrationRunToolRunCount wants a turn to count the calls of the agent's own
// tools, which run in the agent and not in the server.
func TestIntegrationRunToolRunCount(t *testing.T) {
	e := e2eStart(t, cxPath(t))
	e.run("sandbox", "create", "count")
	r := e.runStartWait("-sandbox", "count", "-agent", "cx-agent", "-message", cxAgentWriteRead())
	if r.Turns[0].Totals.ToolRuns != 2 || r.Totals.ToolRuns != 2 || r.Turns[0].Totals.Rounds != 3 {
		t.Fatalf("turn totals %+v, run totals %+v", r.Turns[0].Totals, r.Totals)
	}
}

// TestIntegrationReplayAnswer wants each turn of a replay run to carry the answer the
// replayed agent printed, the same as the original's, and its counts.
func TestIntegrationReplayAnswer(t *testing.T) {
	e := e2eStart(t, cxPath(t))
	e.run("sandbox", "create", "again")
	r := e.runStartWait("-sandbox", "again", "-agent", "cx-agent", "-message", cxAgentWriteRead())
	r = e.sendWait(r.Identifier, "Hello. What is in hello.txt?")
	var started api.Run
	e.json(&started, "replay", r.Identifier)
	replayed := e.runWaitState(started.Identifier, api.RunStateFinished)
	if replayed.Replay == nil || !replayed.Replay.Same || len(replayed.Turns) != 2 {
		t.Fatalf("replay %+v", replayed.Replay)
	}
	for i, turn := range replayed.Turns {
		if turn.Answer == "" || turn.Answer != r.Turns[i].Answer {
			t.Errorf("turn %d: replay answer %q, original %q", turn.TurnIndex, turn.Answer, r.Turns[i].Answer)
		}
		if turn.Totals.ToolRuns != r.Turns[i].Totals.ToolRuns || turn.Totals.Rounds != r.Turns[i].Totals.Rounds {
			t.Errorf("turn %d: replay totals %+v, original %+v", turn.TurnIndex, turn.Totals, r.Turns[i].Totals)
		}
	}
}
