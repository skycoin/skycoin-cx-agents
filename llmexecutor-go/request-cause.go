package llmexecutor

import (
	"net/http"
	"strings"

	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
)

// RequestCause is why a request has no answer, as the log and an escalation name it.
type RequestCause string

const (
	// The LLM executor sends a request with one of these causes again.
	RequestCauseConnectionFailed RequestCause = "connection-failed"
	RequestCauseServerFailed     RequestCause = "server-failed"
	RequestCauseRateLimited      RequestCause = "rate-limited"
	RequestCauseAnswerUnusable   RequestCause = "answer-unusable"
	// These require attention, because only a person can repair them.
	RequestCauseKeyRefused      RequestCause = "key-refused"
	RequestCausePaymentRequired RequestCause = "payment-required"
	RequestCauseModelMissing    RequestCause = "model-missing"
	RequestCauseStatusUnknown   RequestCause = "status-unknown"
	// These are errors, and the request can never have an answer.
	RequestCauseContextTooLong RequestCause = "context-too-long"
	RequestCauseRequestInvalid RequestCause = "request-invalid"
)

// requestCauseKind is what the executor does with a cause.
type requestCauseKind uint8

const (
	requestCauseKindRepeat requestCauseKind = iota
	requestCauseKindAttention
	requestCauseKindError
)

func (cause RequestCause) requestCauseKindOf() requestCauseKind {
	switch cause {
	case RequestCauseConnectionFailed, RequestCauseServerFailed, RequestCauseRateLimited, RequestCauseAnswerUnusable:
		return requestCauseKindRepeat
	case RequestCauseContextTooLong, RequestCauseRequestInvalid:
		return requestCauseKindError
	}
	return requestCauseKindAttention
}

// requestCauseOf returns the cause of a reply that is no success.
func requestCauseOf(reply modelbackend.ProviderReply) RequestCause {
	replyText := string(reply.Reply)
	textFound := func(texts ...string) bool {
		for _, text := range texts {
			if strings.Contains(replyText, text) {
				return true
			}
		}
		return false
	}
	switch status := reply.Status; {
	case status == http.StatusRequestEntityTooLarge:
		return RequestCauseContextTooLong
	case status == http.StatusBadRequest && textFound("prompt is too long", "maximum context length", "context_length_exceeded"):
		return RequestCauseContextTooLong
	// Anthropic answers an empty account with status 400.
	case status == http.StatusPaymentRequired, status == http.StatusBadRequest && textFound("credit balance is too low"):
		return RequestCausePaymentRequired
	case status == http.StatusBadRequest, status == http.StatusUnprocessableEntity:
		return RequestCauseRequestInvalid
	case status == http.StatusUnauthorized, status == http.StatusForbidden:
		return RequestCauseKeyRefused
	case status == http.StatusNotFound:
		return RequestCauseModelMissing
	case status == http.StatusTooManyRequests:
		return RequestCauseRateLimited
	case status == http.StatusRequestTimeout, status == http.StatusConflict, status >= http.StatusInternalServerError:
		return RequestCauseServerFailed
	}
	return RequestCauseStatusUnknown
}
