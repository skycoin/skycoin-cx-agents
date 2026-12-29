package agentserver

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// TestIntegrationLLMRequestFailedRepeat sends a failed LLM request again on
// both runners, until it is answered, and replays every turn.
func TestIntegrationLLMRequestFailedRepeat(t *testing.T) {
	cx, err := filepath.Abs("../build/microagents/cx")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cx); err != nil {
		t.Skip("no cx at ../build/microagents/cx, make cx builds it")
	}
	for _, kind := range []string{turnRunnerKindCommand, turnRunnerKindEmbedded} {
		t.Run(kind, func(t *testing.T) { llmRequestFailedRepeatCheck(t, cx, kind) })
	}
}

func llmRequestFailedRepeatCheck(t *testing.T, cx, kind string) {
	s, h := serverTest(t, cx, func(o *serverOptions) { o.turnRunnerKind = kind })
	client := api.ClientMake(h.URL, s.token)
	if _, err := client.SandboxCreate(api.SandboxCreate{SandboxName: "repeat"}); err != nil {
		t.Fatal(err)
	}
	maxCost := 0.0
	start := func(agent, message string) string {
		t.Helper()
		run, err := client.RunStart(api.RunStart{Sandbox: "repeat", Agent: agent, UserRequestText: message, Mode: api.ModeRecord, Backend: api.BackendStub, MaxCostUSD: &maxCost})
		if err != nil {
			t.Fatal(err)
		}
		turnRunnerWait(t, client, run.Identifier)
		return run.Identifier
	}
	turnLast := func(runIdentifier string) api.Turn {
		t.Helper()
		turns := turnRunnerWait(t, client, runIdentifier).Turns
		return turns[len(turns)-1]
	}
	refused := func(runIdentifier, want string) {
		t.Helper()
		before := len(turnRunnerWait(t, client, runIdentifier).Turns)
		if _, err := client.RunLLMRequestFailedRepeat(runIdentifier); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("refused with %v, want %q", err, want)
		}
		if after := len(turnRunnerWait(t, client, runIdentifier).Turns); after != before {
			t.Errorf("a refused repeat made %d turns", after-before)
		}
	}

	// The first two turns use 4 attempts each.
	runIdentifier := start("cx-agent", `Write, then fail. [[tool write_file {"path":"/spiffs/a.txt","content":"by the agent"}]] [[then]] `+
		strings.Repeat("[[status 503 retry-after 0]] [[next attempt]] ", 8)+`[[tool write_file {"path":"/spiffs/b.txt","content":"after the repeat"}]] [[then]] [[say Answered.]]`)
	failed := turnLast(runIdentifier)
	if event := failed.FailureEvent; event == nil || event.OutcomeCode != 10 || !event.LLMRequestFailed || event.HTTPStatusCode != 503 || event.LLMRequestSentCount != 5 || time.Since(event.FailedAt) > time.Hour {
		t.Fatalf("the event of the failed turn is %+v, the answer %q", event, failed.Answer)
	}
	if !strings.Contains(failed.Answer, "Send the failed request again, or send a new user message.") {
		t.Errorf("the failed turn answers %q", failed.Answer)
	}
	// What the user changes in between stays, since the tool does not run again.
	if _, err := client.FileWrite("repeat", "a.txt", []byte("by the user")); err != nil {
		t.Fatal(err)
	}
	if _, err := client.RunLLMRequestFailedRepeat(runIdentifier); err != nil {
		t.Fatal(err)
	}
	if again := turnLast(runIdentifier); again.FailureEvent == nil || again.FailureEvent.LLMRequestSentCount != 4 {
		t.Fatalf("the repeat gave %+v, %q", again.FailureEvent, again.Answer)
	}
	// The command does the same as a message.
	if _, err := client.RunSend(runIdentifier, api.LLMRequestFailedRepeatCommand); err != nil {
		t.Fatal(err)
	}
	if answered := turnLast(runIdentifier); answered.FailureEvent != nil || answered.ExitCode != 0 || answered.Answer != "Answered." {
		t.Fatalf("the second repeat gave %+v, exit %d, %q", answered.FailureEvent, answered.ExitCode, answered.Answer)
	}
	for path, want := range map[string]string{"a.txt": "by the user", "b.txt": "after the repeat"} {
		if content, err := client.FileRead("repeat", path); err != nil || string(content) != want {
			t.Errorf("%s holds %q, %v, want %q", path, content, err, want)
		}
	}
	logRead := func(turnIndex int) []byte {
		t.Helper()
		hostCallLog, err := os.ReadFile(turnHostCallLogPath(s.runDir(runIdentifier), turnIndex))
		if err != nil {
			t.Fatal(err)
		}
		return hostCallLog
	}
	requestLines := func(hostCallLog []byte) (lines [][]byte) {
		for line := range bytes.Lines(hostCallLog) {
			if bytes.HasPrefix(line, []byte("net-request\t")) {
				lines = append(lines, line)
			}
		}
		return lines
	}
	first, second := logRead(1), logRead(2)
	if !bytes.HasPrefix(second, bytes.TrimSuffix(first, []byte("inbound-end\n"))) {
		t.Error("the host call log of the repeat does not begin with the one of the failed turn")
	}
	firstRequests, secondRequests := requestLines(first), requestLines(second)
	if len(secondRequests) != len(firstRequests)+4 {
		t.Fatalf("%d requests, then %d", len(firstRequests), len(secondRequests))
	}
	if !bytes.Equal(secondRequests[len(firstRequests)], firstRequests[len(firstRequests)-1]) {
		t.Error("the repeated request has other bytes than the failed one")
	}

	refused(runIdentifier, "the last turn did not end with a failed LLM request")
	for _, message := range []string{"A wrong key. [[status 401]]", "continue"} {
		if _, err := client.RunSend(runIdentifier, message); err != nil {
			t.Fatal(err)
		}
		turnLast(runIdentifier)
	}
	refused(runIdentifier, "a new user message came after the failed LLM request")

	check, err := client.RunCheck(runIdentifier, api.CheckStart{Executors: []string{api.ExecutorOld, api.ExecutorVM}, Repeats: 1})
	if err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(2 * time.Minute); check.State == api.CheckStateRunning && time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if check, err = client.RunCheckShow(check.Identifier); err != nil {
			t.Fatal(err)
		}
	}
	if check.Verdict != api.VerdictSame {
		t.Errorf("the replays differ: %+v", check.First)
	}
	stored, err := s.runRead(runIdentifier)
	if err != nil {
		t.Fatal(err)
	}
	if event := stored.Turns[0].FailureEvent; event == nil || *event != *failed.FailureEvent {
		t.Errorf("the stored event is %+v, want %+v", event, failed.FailureEvent)
	}

	refused(start("femtoclaw", "Fail. [[status 401]]"), "agent femtoclaw cannot send a failed LLM request again")
}
