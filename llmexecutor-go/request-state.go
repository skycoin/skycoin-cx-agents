package llmexecutor

// RequestState is where a request stands. No CX program can read it.
type RequestState string

const (
	// RequestStateQueued waits for its turn to be sent.
	RequestStateQueued RequestState = "queued"
	RequestStateSent   RequestState = "sent"
	// RequestStateRepeatWait waits for a short time after a failure.
	RequestStateRepeatWait RequestState = "repeat-wait"
	// RequestStateRescheduled waits for a later time, after all repeats failed.
	RequestStateRescheduled RequestState = "rescheduled"
	// RequestStateAttentionRequired waits for ExecutorRequestSendAgain.
	RequestStateAttentionRequired RequestState = "attention-required"
	RequestStateAnswered          RequestState = "answered"
	// RequestStateFailed has an error, with which the run ends when it reads.
	RequestStateFailed RequestState = "failed"
)
