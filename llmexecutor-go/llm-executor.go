// Package llmexecutor runs the decodes of a CX program on a server of an LLM. It is
// the cxabi.CxAbiLlmDecodeExecutor of cx-host-abi-llm-asynchronous. It repeats a failed
// request, reschedules it or escalates it, and the program sees none of that.
package llmexecutor

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"

	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
)

// Executor sends the requests of one run.
type Executor struct {
	executorOptions ExecutorOptions
	executorMutex   sync.Mutex
	executorRows    map[int64]*requestRow
	// executorQueue holds the rows of state RequestStateQueued, the next one first.
	executorQueue     []*requestRow
	executorSentCount int
	executorEnded     bool
	// executorChanged is closed and made anew when an answer comes or the run ends.
	executorChanged chan struct{}
}

// ExecutorMake returns an executor for one run. CxAbiLlmDecodeExecutorOutputWaitEndFon must follow
// the run.
func ExecutorMake(options ExecutorOptions) *Executor {
	return &Executor{executorOptions: executorOptionsComplete(options), executorRows: map[int64]*requestRow{}, executorChanged: make(chan struct{})}
}

// CxAbiLlmDecodeExecutorDecodeStartFon queues the request of contextTokens.
func (executor *Executor) CxAbiLlmDecodeExecutorDecodeStartFon(decodeGid int64, contextTokens []int32) {
	executor.executorMutex.Lock()
	defer executor.executorMutex.Unlock()
	row := &requestRow{requestRowGid: decodeGid}
	executor.executorRows[decodeGid] = row
	contextText, valid := contextTextOf(contextTokens)
	if !valid {
		executor.requestFail(row, RequestCauseRequestInvalid, "the context holds a token that is no byte, or bytes that are no UTF-8 text")
		return
	}
	body, err := requestBodyMake(executor.executorOptions, contextText)
	if err != nil {
		executor.requestFail(row, RequestCauseRequestInvalid, err.Error())
		return
	}
	row.requestRowBody = body
	executor.requestQueueAdd(row)
}

// CxAbiLlmDecodeExecutorOutputReadFof returns the answer of a request. The program that reads an
// error ends with it, so the first such read escalates it.
func (executor *Executor) CxAbiLlmDecodeExecutorOutputReadFof(decodeGid int64) (cxabi.CxAbiLlmDecodeOutput, bool) {
	executor.executorMutex.Lock()
	row := executor.executorRows[decodeGid]
	if row == nil || !row.requestRowEnded() {
		executor.executorMutex.Unlock()
		return cxabi.CxAbiLlmDecodeOutput{}, false
	}
	errorFirstRead := row.requestRowState == RequestStateFailed && !row.requestRowErrorTaken
	row.requestRowErrorTaken = row.requestRowErrorTaken || errorFirstRead
	answer, escalation := row.requestRowAnswer, row.requestRowEscalation
	executor.executorMutex.Unlock()
	if errorFirstRead && executor.executorOptions.ExecutorOptionsEscalationTake != nil {
		executor.executorOptions.ExecutorOptionsEscalationTake(escalation)
	}
	return answer, true
}

func (row *requestRow) requestRowEnded() bool {
	return row.requestRowState == RequestStateAnswered || row.requestRowState == RequestStateFailed
}

// CxAbiLlmDecodeExecutorOutputWaitFof returns when the request has an answer or is gone, or when
// the run ends.
func (executor *Executor) CxAbiLlmDecodeExecutorOutputWaitFof(decodeGid int64) {
	for {
		executor.executorMutex.Lock()
		row, changed := executor.executorRows[decodeGid], executor.executorChanged
		ended := executor.executorEnded || row == nil || row.requestRowEnded()
		executor.executorMutex.Unlock()
		if ended {
			return
		}
		<-changed
	}
}

// CxAbiLlmDecodeExecutorDecodeRemoveFon drops the request and cancels it when it is under way.
func (executor *Executor) CxAbiLlmDecodeExecutorDecodeRemoveFon(decodeGid int64) {
	executor.executorMutex.Lock()
	defer executor.executorMutex.Unlock()
	row := executor.executorRows[decodeGid]
	if row == nil {
		return
	}
	executor.requestStop(row)
	delete(executor.executorRows, decodeGid)
	executor.executorQueue = slices.DeleteFunc(executor.executorQueue, func(queued *requestRow) bool { return queued == row })
	executor.logWrite(row, "removed", "", 0)
}

// CxAbiLlmDecodeExecutorOutputWaitEndFon ends every wait and every request.
func (executor *Executor) CxAbiLlmDecodeExecutorOutputWaitEndFon() {
	executor.executorMutex.Lock()
	defer executor.executorMutex.Unlock()
	if executor.executorEnded {
		return
	}
	executor.executorEnded = true
	executor.executorQueue = nil
	for _, row := range executor.executorRows {
		executor.requestStop(row)
	}
	executor.changeAnnounce()
}

func (executor *Executor) requestStop(row *requestRow) {
	if row.requestRowTimerStop != nil {
		row.requestRowTimerStop()
	}
	if row.requestRowSendCancel != nil {
		row.requestRowSendCancel()
	}
}

// changeAnnounce wakes every waiting read. The caller holds the mutex.
func (executor *Executor) changeAnnounce() {
	close(executor.executorChanged)
	executor.executorChanged = make(chan struct{})
}

func (executor *Executor) requestQueueAdd(row *requestRow) {
	row.requestRowState = RequestStateQueued
	executor.executorQueue = append(executor.executorQueue, row)
	executor.requestQueueSend()
}

// requestQueueSend sends queued requests while there is room for more under way.
func (executor *Executor) requestQueueSend() {
	for !executor.executorEnded && len(executor.executorQueue) > 0 && executor.executorSentCount < executor.executorOptions.ExecutorOptionsSentMaximum {
		row := executor.executorQueue[0]
		executor.executorQueue = executor.executorQueue[1:]
		row.requestRowState = RequestStateSent
		row.requestRowSentCount++
		executor.executorSentCount++
		ctx, cancel := context.WithTimeout(context.Background(), executor.executorOptions.ExecutorOptionsRequestTimeLimit)
		row.requestRowSendCancel = cancel
		executor.logWrite(row, "sent", "", 0)
		go func() {
			defer cancel()
			reply, err := executor.executorOptions.ExecutorOptionsRequestSend(ctx, row.requestRowBody)
			executor.requestReplyTake(row, reply, err)
		}()
	}
}

// requestReplyTake ends one sending of row with what the server said.
func (executor *Executor) requestReplyTake(row *requestRow, reply modelbackend.ProviderReply, err error) {
	executor.executorMutex.Lock()
	defer executor.executorMutex.Unlock()
	executor.executorSentCount--
	defer executor.requestQueueSend()
	if executor.executorEnded || executor.executorRows[row.requestRowGid] != row {
		return
	}
	if err != nil {
		executor.requestFailureTake(row, RequestCauseConnectionFailed, err.Error(), 0)
		return
	}
	if answerText, usable := answerTextOf(reply); usable {
		row.requestRowState = RequestStateAnswered
		row.requestRowAnswer = cxabi.CxAbiLlmDecodeOutput{CxAbiLlmDecodeOutputTokens: answerTokensOf(answerText)}
		executor.logWrite(row, "answered", "", 0)
		executor.changeAnnounce()
		return
	}
	cause := RequestCauseAnswerUnusable
	if reply.Status != statusSuccess {
		cause = requestCauseOf(reply)
	}
	retryAfterSeconds, _ := strconv.Atoi(reply.RetryAfterSecondsText)
	executor.requestFailureTake(row, cause, fmt.Sprintf("status %d: %s", reply.Status, explanationShorten(string(reply.Reply))), time.Duration(retryAfterSeconds)*time.Second)
}

const statusSuccess = 200

// requestFailureTake decides what follows a failure. serverWait is how long the server
// asked to wait, 0 when it did not say.
func (executor *Executor) requestFailureTake(row *requestRow, cause RequestCause, explanationText string, serverWait time.Duration) {
	options := &executor.executorOptions
	switch cause.requestCauseKindOf() {
	case requestCauseKindError:
		executor.requestFail(row, cause, explanationText)
		return
	case requestCauseKindAttention:
		executor.requestAttentionRequire(row, cause, explanationText)
		return
	}
	if row.requestRowRepeatCount < options.ExecutorOptionsRepeatCountMaximum && serverWait <= options.ExecutorOptionsRepeatWaitMaximum {
		wait := options.ExecutorOptionsRepeatWaitFirst
		for range row.requestRowRepeatCount {
			wait = min(2*wait, options.ExecutorOptionsRepeatWaitMaximum)
		}
		row.requestRowRepeatCount++
		executor.requestSendLater(row, RequestStateRepeatWait, cause, max(wait, serverWait))
		return
	}
	if row.requestRowRescheduleCount < options.ExecutorOptionsRescheduleCountMaximum {
		row.requestRowRepeatCount = 0
		row.requestRowRescheduleCount++
		wait := options.ExecutorOptionsRescheduleWait
		if serverWait > options.ExecutorOptionsRepeatWaitMaximum {
			wait = serverWait
		}
		executor.requestSendLater(row, RequestStateRescheduled, cause, wait)
		return
	}
	executor.requestAttentionRequire(row, cause, explanationText)
}

func (executor *Executor) requestSendLater(row *requestRow, state RequestState, cause RequestCause, wait time.Duration) {
	row.requestRowState = state
	row.requestRowNextTime = executor.executorOptions.ExecutorOptionsClock.ClockTimeRead().Add(wait)
	executor.logWrite(row, string(state), cause, wait)
	row.requestRowTimerStop = executor.executorOptions.ExecutorOptionsClock.ClockCallAfter(wait, func() {
		executor.executorMutex.Lock()
		defer executor.executorMutex.Unlock()
		if !executor.executorEnded && executor.executorRows[row.requestRowGid] == row && row.requestRowState == state {
			executor.requestQueueAdd(row)
		}
	})
}

// requestFail ends row with an error, which its program gets at the read.
func (executor *Executor) requestFail(row *requestRow, cause RequestCause, explanationText string) {
	row.requestRowState = RequestStateFailed
	row.requestRowAnswer = cxabi.CxAbiLlmDecodeOutput{CxAbiLlmDecodeOutputErrorCode: cxabi.CxAbiCommandStructErrorCodeLlmDecodeRequestInvalid}
	if cause == RequestCauseContextTooLong {
		row.requestRowAnswer.CxAbiLlmDecodeOutputErrorCode = cxabi.CxAbiCommandStructErrorCodeLlmDecodeContextTooLong
	}
	row.requestRowEscalation = executor.escalationMake(row, EscalationKindError, cause, explanationText)
	executor.logWrite(row, string(RequestStateFailed), cause, 0)
	executor.changeAnnounce()
}

func (executor *Executor) requestAttentionRequire(row *requestRow, cause RequestCause, explanationText string) {
	row.requestRowState = RequestStateAttentionRequired
	row.requestRowEscalation = executor.escalationMake(row, EscalationKindAttentionRequired, cause, explanationText)
	executor.logWrite(row, string(RequestStateAttentionRequired), cause, 0)
	if executor.executorOptions.ExecutorOptionsEscalationTake != nil {
		go executor.executorOptions.ExecutorOptionsEscalationTake(row.requestRowEscalation)
	}
}

func (executor *Executor) escalationMake(row *requestRow, kind EscalationKind, cause RequestCause, explanationText string) Escalation {
	return Escalation{kind, cause, executor.executorOptions.ExecutorOptionsRunGid, row.requestRowGid, executor.executorOptions.ExecutorOptionsClock.ClockTimeRead(), explanationText}
}

// ExecutorAttentionList returns the requests that require attention, the oldest first.
func (executor *Executor) ExecutorAttentionList() []Escalation {
	executor.executorMutex.Lock()
	defer executor.executorMutex.Unlock()
	var escalations []Escalation
	if executor.executorEnded {
		return nil
	}
	for _, row := range executor.executorRows {
		if row.requestRowState == RequestStateAttentionRequired {
			escalations = append(escalations, row.requestRowEscalation)
		}
	}
	slices.SortFunc(escalations, func(first Escalation, second Escalation) int {
		if order := first.EscalationTime.Compare(second.EscalationTime); order != 0 {
			return order
		}
		return int(int32(first.EscalationRequestGid) - int32(second.EscalationRequestGid))
	})
	return escalations
}

// ExecutorRequestSendAgain sends a request that requires attention again, after its
// cause was repaired. It returns false for any other request.
func (executor *Executor) ExecutorRequestSendAgain(requestGid int64) bool {
	executor.executorMutex.Lock()
	defer executor.executorMutex.Unlock()
	row := executor.executorRows[requestGid]
	if executor.executorEnded || row == nil || row.requestRowState != RequestStateAttentionRequired {
		return false
	}
	row.requestRowRepeatCount, row.requestRowRescheduleCount = 0, 0
	executor.logWrite(row, "repaired", row.requestRowEscalation.EscalationCause, 0)
	executor.requestQueueAdd(row)
	return true
}

// logWrite adds a line of fields between tabs: the time, the gids of the run and the
// request, what happened, how often the request was sent, the cause and the wait.
func (executor *Executor) logWrite(row *requestRow, event string, cause RequestCause, wait time.Duration) {
	// The log is an aid for a person, so a failed write does not stop the run.
	_, _ = fmt.Fprintf(executor.executorOptions.ExecutorOptionsLogWriter, "%s\trun=%d\trequest=%d\t%s\tsent-count=%d\tcause=%s\twait=%s\n",
		executor.executorOptions.ExecutorOptionsClock.ClockTimeRead().UTC().Format(time.RFC3339Nano), executor.executorOptions.ExecutorOptionsRunGid, row.requestRowGid, event, row.requestRowSentCount, cause, wait)
}

// explanationShorten keeps the first bytes of a long reply.
func explanationShorten(explanationText string) string {
	const explanationBytesMaximum = 500
	if len(explanationText) <= explanationBytesMaximum {
		return explanationText
	}
	return explanationText[:explanationBytesMaximum] + "..."
}
