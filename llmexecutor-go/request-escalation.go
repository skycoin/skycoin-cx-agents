package llmexecutor

import "time"

// EscalationKind is what an escalation asks of the cx-agent executor.
type EscalationKind string

const (
	// EscalationKindError has ended the run, like a runtime error.
	EscalationKindError EscalationKind = "error"
	// EscalationKindAttentionRequired leaves the run suspended until somebody
	// repairs the cause and has the request sent again.
	EscalationKindAttentionRequired EscalationKind = "attention-required"
)

// Escalation is a failure that the LLM executor does not repair itself.
type Escalation struct {
	EscalationKind       EscalationKind
	EscalationCause      RequestCause
	EscalationRunGid     int64
	EscalationRequestGid int64
	EscalationTime       time.Time
	// EscalationExplanationText is what the server or the connection said.
	EscalationExplanationText string
}
