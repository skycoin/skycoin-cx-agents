package agentserver

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
)

// turnFailureEventRead reads the failure event of the last turn in a host call
// log, nil when that turn did not fail or the agent logs no such event.
func turnFailureEventRead(hostCallLog []byte) *api.TurnFailureEvent {
	var event *api.TurnFailureEvent
	for line := range bytes.Lines(hostCallLog) {
		if bytes.HasPrefix(line, []byte("inbound\t")) {
			event = nil
		}
		eventText, found := bytes.CutPrefix(line, []byte("chat-turn-failure-event\t"))
		if !found {
			continue
		}
		event = &api.TurnFailureEvent{}
		for field := range strings.SplitSeq(strings.TrimSuffix(string(eventText), "\n"), "\t") {
			fieldName, fieldText, _ := strings.Cut(field, "=")
			integer, _ := strconv.ParseInt(fieldText, 10, 64)
			switch fieldName {
			case "outcome-code":
				event.OutcomeCode = int(integer)
			case "llm-request-failed":
				event.LLMRequestFailed = integer == 1
			case "http-status":
				event.HTTPStatusCode = int(integer)
			case "llm-requests-sent":
				event.LLMRequestSentCount = int(integer)
			case "unix-seconds":
				event.FailedAt = time.Unix(integer, 0).UTC()
			}
		}
	}
	return event
}

func turnHostCallLogPath(runDir string, turnIndex int) string {
	return filepath.Join(runDir, fmt.Sprintf("turn-%d.tape", turnIndex))
}

// turnFailedLogPath is where the agent of turn n reads the host call log of the
// turn whose LLM request failed.
func turnFailedLogPath(liveDir string, turnIndex int) string {
	return filepath.Join(liveDir, fmt.Sprintf("turn-%d.llm-request-failed.tape", turnIndex))
}

// llmRequestFailedRepeatKnown tells whether the agent takes the host call log
// of a failed turn.
func (s *server) llmRequestFailedRepeatKnown(agentName string) bool {
	return containsString(s.agents[agentName].Arguments, "llm-request-failed-log-file")
}

// turnLLMRequestFailedRepeat tells whether turn n sends the failed LLM request
// of the turn before it again.
func (s *server) turnLLMRequestFailedRepeat(runRecord api.Run, n int) bool {
	return n > 1 && strings.TrimSpace(runRecord.Turns[n-1].UserRequestText) == api.LLMRequestFailedRepeatCommand && s.llmRequestFailedRepeatKnown(runRecord.Agent)
}

// llmRequestFailedRepeatCheck refuses to send a failed LLM request again when
// the last turn has none, and returns the images of that turn, which the
// request names.
func (s *server) llmRequestFailedRepeatCheck(runRecord api.Run) ([]string, error) {
	refuse := func(format string, values ...any) ([]string, error) {
		return nil, api.ErrorMake(api.CodeRunStateInvalid, format, values...)
	}
	if !s.llmRequestFailedRepeatKnown(runRecord.Agent) {
		return refuse("agent %s cannot send a failed LLM request again, send a new user message", runRecord.Agent)
	}
	if runRecord.Mode != api.ModeRecord {
		return refuse("run %s is in %s mode and has no host call log to send the failed LLM request from, send a new user message", runRecord.Identifier, runRecord.Mode)
	}
	userRequestAfter := false
	for i := len(runRecord.Turns) - 1; i >= 0; i-- {
		t := runRecord.Turns[i]
		if t.FailureEvent != nil && t.FailureEvent.LLMRequestFailed {
			if userRequestAfter {
				return refuse("no LLM request was sent, because a new user message came after the failed LLM request")
			}
			if i < len(runRecord.Turns)-1 {
				break
			}
			hostCallLog, err := os.ReadFile(turnHostCallLogPath(s.runDir(runRecord.Identifier), t.TurnIndex))
			if err != nil {
				return refuse("the host call log of turn %d of run %s is gone, send a new user message", t.TurnIndex, runRecord.Identifier)
			}
			if err := modelbackend.ImageTapeCheck(hostCallLog, s.sandboxFolder(runRecord.Sandbox)); err != nil {
				return refuse("the images of the failed LLM request changed, send a new user message: %v", err)
			}
			return t.Images, nil
		}
		userRequestAfter = userRequestAfter || !s.turnLLMRequestFailedRepeat(runRecord, i+1)
	}
	return refuse("no LLM request was sent, because the last turn did not end with a failed LLM request")
}

func (s *server) runLLMRequestFailedRepeat(w http.ResponseWriter, r *http.Request) error {
	found, err := s.runFind(r.PathValue("run"))
	if err != nil {
		return err
	}
	s.mu.Lock()
	runRecord := runCopy(found)
	s.mu.Unlock()
	if !s.llmRequestFailedRepeatKnown(runRecord.Agent) {
		_, err := s.llmRequestFailedRepeatCheck(runRecord)
		return err
	}
	return s.runTurnStart(w, runRecord.Identifier, api.LLMRequestFailedRepeatCommand, nil)
}
