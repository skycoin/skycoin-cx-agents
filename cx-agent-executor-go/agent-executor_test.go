package cxagentexecutor

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"

	cxprogramhost "github.com/skycoin/skycoin-cx-agents/cxprogramhost-go"
	llmexecutor "github.com/skycoin/skycoin-cx-agents/llmexecutor-go"
	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
	modelstub "github.com/skycoin/skycoin-cx-agents/modelstub-go"
)

const (
	llmLibrariesArgument = "--enable=cx-host-abi-llm-context,cx-host-abi-llm-asynchronous"
	threeContextsOutput  = "The third answer\nThe first answer\nThe second answer\n"
)

// serverScripted is a server without a network. The first failures of each request
// have statuses of its list, and then the stub answers.
type serverScripted struct {
	mutex        sync.Mutex
	statuses     []int
	replyText    string
	sentCounts   map[string]int
	keyWrong     bool
	requestCount int
}

func (server *serverScripted) requestSend(_ context.Context, body []byte) (modelbackend.ProviderReply, error) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.requestCount++
	if server.keyWrong {
		return modelbackend.ProviderReply{Status: http.StatusUnauthorized}, nil
	}
	if server.sentCounts == nil {
		server.sentCounts = map[string]int{}
	}
	sentCount := server.sentCounts[string(body)]
	server.sentCounts[string(body)]++
	if sentCount < len(server.statuses) {
		return modelbackend.ProviderReply{Status: server.statuses[sentCount], Reply: []byte(server.replyText)}, nil
	}
	status, reply, err := modelstub.ReplyFor(body)
	return modelbackend.ProviderReply{Status: status, Reply: reply}, err
}

func (server *serverScripted) keyWrongSet(keyWrong bool) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.keyWrong = keyWrong
}

// clockInstant ends each wait at once.
type clockInstant struct{}

func (clockInstant) ClockTimeRead() time.Time { return time.Unix(1_800_000_000, 0) }

func (clockInstant) ClockCallAfter(_ time.Duration, call func()) (stop func()) {
	go call()
	return func() {}
}

// programOutput is the output and the record of one run.
type programOutput struct {
	programOutputText   bytes.Buffer
	programOutputRecord string
}

func programPath(t *testing.T, fileName string) string {
	t.Helper()
	path, err := filepath.Abs(fileName)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// programStart starts the program at path with a record.
func programStart(t *testing.T, executor *AgentExecutor, path string, loop string) (int64, *programOutput) {
	t.Helper()
	output := &programOutput{programOutputRecord: filepath.Join(t.TempDir(), "run.hostabi")}
	runGid := executor.AgentExecutorRunStart([]string{"--executor=" + loop, llmLibrariesArgument, "--sandbox=" + t.TempDir(), "--host-abi-record=" + output.programOutputRecord, path},
		cxprogramhost.RunOptions{RunOptionsStdoutWriter: &output.programOutputText, RunOptionsStderrWriter: &output.programOutputText})
	return runGid, output
}

func agentExecutorStubMake(server *serverScripted) *AgentExecutor {
	return AgentExecutorMake(llmexecutor.ExecutorOptions{ExecutorOptionsModel: "stub", ExecutorOptionsRequestSend: server.requestSend, ExecutorOptionsClock: clockInstant{}, ExecutorOptionsRepeatCountMaximum: 2})
}

func recordRead(t *testing.T, output *programOutput) string {
	t.Helper()
	record, err := os.ReadFile(output.programOutputRecord)
	if err != nil {
		t.Fatal(err)
	}
	return string(record)
}

// replayRun runs path from the record of output without an LLM executor.
func replayRun(t *testing.T, output *programOutput, path string, loop string) (string, int) {
	t.Helper()
	var replayed bytes.Buffer
	exitCode := cxprogramhost.Run([]string{"--executor=" + loop, llmLibrariesArgument, "--sandbox=" + t.TempDir(), "--host-abi-replay=" + output.programOutputRecord, path},
		cxprogramhost.RunOptions{RunOptionsStdoutWriter: &replayed, RunOptionsStderrWriter: &replayed})
	return replayed.String(), exitCode
}

// A server that fails first gives the program the same as one that answers at once,
// and a replay needs neither.
func TestIntegrationAgentExecutorFailuresUnseen(t *testing.T) {
	path := programPath(t, "three-contexts-decode.cx")
	for _, loop := range []string{"old", "vm"} {
		records := map[string]bool{}
		for _, statuses := range [][]int{nil, {500}, {503, 429, 529, 502, 408}} {
			server := &serverScripted{statuses: statuses}
			executor := agentExecutorStubMake(server)
			runGid, output := programStart(t, executor, path, loop)
			programRun, _ := executor.AgentExecutorRunWait(runGid)
			if programRun.ProgramRunState != ProgramRunStateEnded || programRun.ProgramRunExitCode != 0 || output.programOutputText.String() != threeContextsOutput {
				t.Errorf("%s, %v: %+v\n%s", loop, statuses, programRun, output.programOutputText.String())
			}
			if want := 3 * (len(statuses) + 1); server.requestCount != want {
				t.Errorf("%s, %v: %d requests, want %d", loop, statuses, server.requestCount, want)
			}
			records[recordRead(t, output)] = true
			if replayed, exitCode := replayRun(t, output, path, loop); exitCode != 0 || replayed != threeContextsOutput {
				t.Errorf("%s, %v: replay exit %d\n%s", loop, statuses, exitCode, replayed)
			}
		}
		if len(records) != 1 {
			t.Errorf("%s: %d different records", loop, len(records))
		}
	}
}

// Two runs wait for a repair of the key. One is stopped, the other goes on.
func TestIntegrationAgentExecutorAttention(t *testing.T) {
	path := programPath(t, "three-contexts-decode.cx")
	server := &serverScripted{keyWrong: true}
	executor := agentExecutorStubMake(server)
	firstGid, firstOutput := programStart(t, executor, path, "vm")
	secondGid, _ := programStart(t, executor, path, "old")
	deadline := time.Now().Add(30 * time.Second)
	for len(executor.AgentExecutorAttentionList()) != 6 {
		if time.Now().After(deadline) {
			t.Fatalf("%+v", executor.AgentExecutorAttentionList())
		}
		time.Sleep(time.Millisecond)
	}
	for _, programRun := range executor.AgentExecutorRunList() {
		if programRun.ProgramRunState != ProgramRunStateSuspended {
			t.Errorf("%+v", programRun)
		}
	}
	executor.AgentExecutorRunStop(secondGid)
	if programRun, _ := executor.AgentExecutorRunWait(secondGid); !cxprogramhost.RunStopped(programRun.ProgramRunExitCode) {
		t.Errorf("%+v", programRun)
	}
	server.keyWrongSet(false)
	escalations := executor.AgentExecutorAttentionList()
	if len(escalations) != 3 {
		t.Errorf("%d requests require attention after the stop", len(escalations))
	}
	for _, escalation := range escalations {
		if escalation.EscalationCause != llmexecutor.RequestCauseKeyRefused || !executor.AgentExecutorRequestSendAgain(escalation.EscalationRunGid, escalation.EscalationRequestGid) {
			t.Errorf("%+v was not sent again", escalation)
		}
	}
	programRun, _ := executor.AgentExecutorRunWait(firstGid)
	if programRun.ProgramRunExitCode != 0 || programRun.ProgramRunError != nil || firstOutput.programOutputText.String() != threeContextsOutput {
		t.Errorf("%+v\n%s", programRun, firstOutput.programOutputText.String())
	}
	if replayed, _ := replayRun(t, firstOutput, path, "vm"); replayed != threeContextsOutput {
		t.Errorf("replayed\n%s", replayed)
	}
}

// A context that is too long is sent once and ends the run, and its replay too.
func TestIntegrationAgentExecutorContextTooLong(t *testing.T) {
	path := programPath(t, "three-contexts-decode.cx")
	for _, loop := range []string{"old", "vm"} {
		server := &serverScripted{statuses: []int{400, 400, 400}, replyText: "prompt is too long: 9 tokens > 8 maximum"}
		executor := agentExecutorStubMake(server)
		runGid, output := programStart(t, executor, path, loop)
		programRun, _ := executor.AgentExecutorRunWait(runGid)
		text := output.programOutputText.String()
		if programRun.ProgramRunExitCode != int(valuetypes.CXRuntimeError) || programRun.ProgramRunError == nil || programRun.ProgramRunError.EscalationCause != llmexecutor.RequestCauseContextTooLong || server.requestCount > 3 {
			t.Errorf("%s: %+v, %d requests", loop, programRun, server.requestCount)
		}
		if !strings.Contains(text, "the context of a decode is too long for the LLM") || strings.Contains(text, "answer\n") {
			t.Errorf("%s:\n%s", loop, text)
		}
		if replayed, exitCode := replayRun(t, output, path, loop); replayed != text || exitCode != programRun.ProgramRunExitCode {
			t.Errorf("%s: replay exit %d\n%s", loop, exitCode, replayed)
		}
	}
}

func TestFunctionalAgentExecutorRunMissing(t *testing.T) {
	executor := agentExecutorStubMake(&serverScripted{})
	if _, found := executor.AgentExecutorRunWait(1); found || executor.AgentExecutorRunStop(0) || executor.AgentExecutorRequestSendAgain(1, 1) || len(executor.AgentExecutorRunList()) != 0 {
		t.Error("a run that was not started was found")
	}
}
