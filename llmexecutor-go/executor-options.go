package llmexecutor

import (
	"context"
	"io"
	"time"

	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
)

// ExecutorOptions is how an executor sends the requests of one run. A field that is
// 0 takes the value of executorOptionsDefault.
type ExecutorOptions struct {
	// ExecutorOptionsRunGid names the run in the log and in escalations.
	ExecutorOptionsRunGid int64
	ExecutorOptionsModel  string
	// ExecutorOptionsAnswerTokensMaximum is max_tokens of a request, in tokens of the
	// server and not of CX.
	ExecutorOptionsAnswerTokensMaximum int
	// ExecutorOptionsRequestSend sends an Anthropic request body. It reads the key at
	// each call, so a new key counts for the next one.
	ExecutorOptionsRequestSend func(ctx context.Context, body []byte) (modelbackend.ProviderReply, error)
	// ExecutorOptionsEscalationTake takes each escalation: attention required when it
	// comes, on a goroutine of its own, and an error when the program reads it and
	// ends. It may be nil.
	ExecutorOptionsEscalationTake func(Escalation)
	// ExecutorOptionsLogWriter takes one line for each event, with its time. The
	// program cannot see it. Nil writes nothing.
	ExecutorOptionsLogWriter io.Writer
	// ExecutorOptionsClock is the clock of the waits and the log, nil for the real one.
	ExecutorOptionsClock Clock

	// ExecutorOptionsSentMaximum is how many requests are under way at once.
	ExecutorOptionsSentMaximum int
	// ExecutorOptionsRequestTimeLimit ends a request without an answer.
	ExecutorOptionsRequestTimeLimit time.Duration
	// ExecutorOptionsRepeatWaitFirst is the wait after the first failure. Each later
	// wait is twice as long, up to ExecutorOptionsRepeatWaitMaximum.
	ExecutorOptionsRepeatWaitFirst   time.Duration
	ExecutorOptionsRepeatWaitMaximum time.Duration
	// ExecutorOptionsRepeatCountMaximum is how often a request is sent again before it
	// is rescheduled for ExecutorOptionsRescheduleWait later.
	ExecutorOptionsRepeatCountMaximum int
	ExecutorOptionsRescheduleWait     time.Duration
	// ExecutorOptionsRescheduleCountMaximum is how often a request is rescheduled
	// before it requires attention.
	ExecutorOptionsRescheduleCountMaximum int
}

// executorOptionsDefault sends a request for about two minutes, then once an hour for a
// day. Read only.
var executorOptionsDefault = ExecutorOptions{
	ExecutorOptionsAnswerTokensMaximum:    4096,
	ExecutorOptionsSentMaximum:            4,
	ExecutorOptionsRequestTimeLimit:       10 * time.Minute,
	ExecutorOptionsRepeatWaitFirst:        2 * time.Second,
	ExecutorOptionsRepeatWaitMaximum:      time.Minute,
	ExecutorOptionsRepeatCountMaximum:     6,
	ExecutorOptionsRescheduleWait:         time.Hour,
	ExecutorOptionsRescheduleCountMaximum: 24,
}

// executorOptionsComplete returns options with a value in each field that needs one.
func executorOptionsComplete(options ExecutorOptions) ExecutorOptions {
	integerComplete(&options.ExecutorOptionsAnswerTokensMaximum, executorOptionsDefault.ExecutorOptionsAnswerTokensMaximum)
	integerComplete(&options.ExecutorOptionsSentMaximum, executorOptionsDefault.ExecutorOptionsSentMaximum)
	integerComplete(&options.ExecutorOptionsRequestTimeLimit, executorOptionsDefault.ExecutorOptionsRequestTimeLimit)
	integerComplete(&options.ExecutorOptionsRepeatWaitFirst, executorOptionsDefault.ExecutorOptionsRepeatWaitFirst)
	integerComplete(&options.ExecutorOptionsRepeatWaitMaximum, executorOptionsDefault.ExecutorOptionsRepeatWaitMaximum)
	integerComplete(&options.ExecutorOptionsRepeatCountMaximum, executorOptionsDefault.ExecutorOptionsRepeatCountMaximum)
	integerComplete(&options.ExecutorOptionsRescheduleWait, executorOptionsDefault.ExecutorOptionsRescheduleWait)
	integerComplete(&options.ExecutorOptionsRescheduleCountMaximum, executorOptionsDefault.ExecutorOptionsRescheduleCountMaximum)
	if options.ExecutorOptionsClock == nil {
		options.ExecutorOptionsClock = clockSystem{}
	}
	if options.ExecutorOptionsLogWriter == nil {
		options.ExecutorOptionsLogWriter = io.Discard
	}
	return options
}

func integerComplete[Integer int | time.Duration](field *Integer, integerDefault Integer) {
	if *field <= 0 {
		*field = integerDefault
	}
}
