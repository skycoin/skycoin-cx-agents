package llmexecutor

import (
	"context"
	"time"

	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// requestRow is one request, the decode of a program.
type requestRow struct {
	requestRowGid   int64
	requestRowState RequestState
	requestRowBody  []byte
	// requestRowSentCount counts every time the request was sent.
	requestRowSentCount int
	// requestRowRepeatCount counts the repeats since the last reschedule.
	requestRowRepeatCount     int
	requestRowRescheduleCount int
	requestRowNextTime        time.Time
	requestRowTimerStop       func()
	requestRowSendCancel      context.CancelFunc
	requestRowEscalation      Escalation
	requestRowErrorTaken      bool
	requestRowAnswer          hostabi.LlmDecodeAnswer
}
