package llmexecutor

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"

	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
	modelstub "github.com/skycoin/skycoin-cx-agents/modelstub-go"
)

// stubServerStart serves the stub model, which refuses every key but "right".
func stubServerStart(t *testing.T) *httptest.Server {
	t.Helper()
	counter := &modelstub.RequestAttemptCounter{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		if r.Header.Get("x-api-key") != "right" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		reply, err := modelstub.ReplyForAttempt(body, counter.AttemptCountNext("", body))
		if err != nil {
			t.Error(err)
			return
		}
		if reply.ConnectionDropped {
			panic(http.ErrAbortHandler)
		}
		if reply.RetryAfterText != "" {
			w.Header().Set("Retry-After", reply.RetryAfterText)
		}
		w.WriteHeader(reply.Status)
		_, _ = w.Write(reply.Body)
	}))
	t.Cleanup(server.Close)
	return server
}

// stubExecutorMake returns an executor for server on a jumping clock.
func stubExecutorMake(t *testing.T, server *httptest.Server, options ExecutorOptions) (*Executor, *clockJumping) {
	t.Helper()
	clock := &clockJumping{time: time.Unix(1_800_000_000, 0)}
	options.ExecutorOptionsModel, options.ExecutorOptionsClock = "stub", clock
	if options.ExecutorOptionsRequestSend == nil {
		options.ExecutorOptionsRequestSend = ProviderRequestSender(server.Client(), modelbackend.ProviderAnthropic, server.URL, "2023-06-01", func() string { return "right" })
	}
	executor := ExecutorMake(options)
	t.Cleanup(executor.CxAbiLlmDecodeExecutorOutputWaitEndFon)
	return executor, clock
}

// answerTextRead waits for the answer of requestGid and returns its text.
func answerTextRead(t *testing.T, executor *Executor, requestGid int64) (string, cxabi.CxAbiCommandStructErrorCode) {
	t.Helper()
	executor.CxAbiLlmDecodeExecutorOutputWaitFof(requestGid)
	answer, answered := executor.CxAbiLlmDecodeExecutorOutputReadFof(requestGid)
	if !answered {
		t.Fatal("a wait without an end of the run ended without an answer")
	}
	text, _ := contextTextOf(answer.CxAbiLlmDecodeOutputTokens)
	return text, answer.CxAbiLlmDecodeOutputErrorCode
}

func TestFunctionalExecutorAnswer(t *testing.T) {
	executor, clock := stubExecutorMake(t, stubServerStart(t), ExecutorOptions{})
	for gid, word := range []string{"one", "two", "\u00e4\u00f6"} {
		executor.CxAbiLlmDecodeExecutorDecodeStartFon(int64(gid), answerTokensOf("[[say "+word+"]]"))
	}
	for gid, word := range []string{"one", "two", "\u00e4\u00f6"} {
		if text, commandError := answerTextRead(t, executor, int64(gid)); text != word || commandError != cxabi.CxAbiCommandStructErrorCodeNone {
			t.Errorf("request %d: %q, error %d", gid, text, commandError)
		}
	}
	if len(clock.waits) != 0 {
		t.Errorf("waited %v", clock.waits)
	}
}

// The waits double up to their maximum. A server that asks for a longer wait gets it.
func TestFunctionalExecutorRepeatWaits(t *testing.T) {
	var log bytes.Buffer
	executor, clock := stubExecutorMake(t, stubServerStart(t), ExecutorOptions{
		ExecutorOptionsRunGid: 9, ExecutorOptionsLogWriter: &log,
		ExecutorOptionsRepeatWaitFirst: 2 * time.Second, ExecutorOptionsRepeatWaitMaximum: 10 * time.Second,
		ExecutorOptionsRepeatCountMaximum: 5, ExecutorOptionsRescheduleWait: time.Hour,
	})
	failures := []string{"[[status 500]]", "[[drop connection]]", "[[status 429 retry-after 7]]", "[[raw 200 {]]", "[[status 529]]", "[[status 503]]", "[[status 429 retry-after 7200]]", "[[status 429 retry-after 90]]", "[[say done]]"}
	executor.CxAbiLlmDecodeExecutorDecodeStartFon(1, answerTokensOf(strings.Join(failures, "[[next attempt]]")))
	if text, commandError := answerTextRead(t, executor, 1); text != "done" || commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		t.Errorf("%q, error %d", text, commandError)
	}
	want := []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 10 * time.Second, 10 * time.Second, time.Hour, 2 * time.Hour, 90 * time.Second}
	if !slices.Equal(clock.waits, want) {
		t.Errorf("waited %v, want %v", clock.waits, want)
	}
	executor.CxAbiLlmDecodeExecutorOutputWaitEndFon()
	for _, wantText := range []string{"\trun=9\trequest=1\tsent\tsent-count=1\t", "\trepeat-wait\tsent-count=2\tcause=connection-failed\twait=4s", "cause=rate-limited\twait=8s", "cause=answer-unusable", "\trescheduled\tsent-count=6\tcause=server-failed\twait=1h0m0s", "\tanswered\tsent-count=9\t"} {
		if !strings.Contains(log.String(), wantText) {
			t.Errorf("the log lacks %q\n%s", wantText, log.String())
		}
	}
}

// A server that never works requires attention after the last reschedule.
func TestFunctionalExecutorRescheduleEnd(t *testing.T) {
	var sentCount atomic.Int32
	attention := make(chan struct{})
	executor, clock := stubExecutorMake(t, nil, ExecutorOptions{
		ExecutorOptionsRepeatCountMaximum: 2, ExecutorOptionsRescheduleCountMaximum: 3,
		ExecutorOptionsRequestSend: func(context.Context, []byte) (modelbackend.ProviderReply, error) {
			if sentCount.Add(1) == 12 {
				close(attention)
			}
			return modelbackend.ProviderReply{Status: http.StatusBadGateway}, nil
		},
	})
	executor.CxAbiLlmDecodeExecutorDecodeStartFon(1, answerTokensOf("hello"))
	<-attention
	attentionListWait(t, executor, 1)
	if len(clock.waits) != 11 || sentCount.Load() != 12 {
		t.Errorf("%d waits, sent %d times", len(clock.waits), sentCount.Load())
	}
	if escalation := executor.ExecutorAttentionList()[0]; escalation.EscalationCause != RequestCauseServerFailed || escalation.EscalationKind != EscalationKindAttentionRequired {
		t.Errorf("%+v", escalation)
	}
}

// attentionListWait returns once count requests require attention.
func attentionListWait(t *testing.T, executor *Executor, count int) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for len(executor.ExecutorAttentionList()) != count {
		if time.Now().After(deadline) {
			t.Fatalf("%d requests require attention, want %d", len(executor.ExecutorAttentionList()), count)
		}
		time.Sleep(100 * time.Microsecond)
	}
}

// A refused key requires attention, and the same request works with the right key.
func TestFunctionalExecutorKeyRepair(t *testing.T) {
	server := stubServerStart(t)
	var apiKey atomic.Value
	apiKey.Store("wrong")
	executor, clock := stubExecutorMake(t, server, ExecutorOptions{ExecutorOptionsRunGid: 4, ExecutorOptionsRequestSend: ProviderRequestSender(server.Client(), modelbackend.ProviderAnthropic, server.URL, "2023-06-01", func() string { return apiKey.Load().(string) })})
	executor.CxAbiLlmDecodeExecutorDecodeStartFon(1, answerTokensOf("[[say one]]"))
	executor.CxAbiLlmDecodeExecutorDecodeStartFon(2, answerTokensOf("[[say two]]"))
	attentionListWait(t, executor, 2)
	for _, escalation := range executor.ExecutorAttentionList() {
		if escalation.EscalationCause != RequestCauseKeyRefused || escalation.EscalationRunGid != 4 {
			t.Errorf("%+v", escalation)
		}
	}
	if executor.ExecutorRequestSendAgain(3) {
		t.Error("an unknown request was sent again")
	}
	executor.CxAbiLlmDecodeExecutorDecodeRemoveFon(2)
	apiKey.Store("right")
	if !executor.ExecutorRequestSendAgain(1) || executor.ExecutorRequestSendAgain(2) {
		t.Error("request 1 was not sent again, or the removed request 2 was")
	}
	if text, _ := answerTextRead(t, executor, 1); text != "one" || len(clock.waits) != 0 || len(executor.ExecutorAttentionList()) != 0 {
		t.Errorf("%q, waits %v", text, clock.waits)
	}
}

// Each error is sent once at most and escalated once, at the first read.
func TestFunctionalExecutorErrors(t *testing.T) {
	for _, failed := range []struct {
		contextTokens []int32
		commandError  cxabi.CxAbiCommandStructErrorCode
		cause         RequestCause
	}{
		{answerTokensOf(`[[raw 400 {"error":{"message":"prompt is too long: 9 tokens > 8 maximum"}}]]`), cxabi.CxAbiCommandStructErrorCodeLlmDecodeContextTooLong, RequestCauseContextTooLong},
		{answerTokensOf("[[status 413]]"), cxabi.CxAbiCommandStructErrorCodeLlmDecodeContextTooLong, RequestCauseContextTooLong},
		{answerTokensOf("[[status 422]]"), cxabi.CxAbiCommandStructErrorCodeLlmDecodeRequestInvalid, RequestCauseRequestInvalid},
		{[]int32{256}, cxabi.CxAbiCommandStructErrorCodeLlmDecodeRequestInvalid, RequestCauseRequestInvalid},
		{[]int32{-1}, cxabi.CxAbiCommandStructErrorCodeLlmDecodeRequestInvalid, RequestCauseRequestInvalid},
		{[]int32{0xff}, cxabi.CxAbiCommandStructErrorCodeLlmDecodeRequestInvalid, RequestCauseRequestInvalid},
	} {
		var escalations []Escalation
		executor, clock := stubExecutorMake(t, stubServerStart(t), ExecutorOptions{ExecutorOptionsEscalationTake: func(escalation Escalation) { escalations = append(escalations, escalation) }})
		executor.CxAbiLlmDecodeExecutorDecodeStartFon(1, failed.contextTokens)
		for range 2 {
			if _, commandError := answerTextRead(t, executor, 1); commandError != failed.commandError {
				t.Errorf("%v: error %d", failed.contextTokens, commandError)
			}
		}
		if len(escalations) != 1 || escalations[0].EscalationCause != failed.cause || escalations[0].EscalationKind != EscalationKindError || len(clock.waits) != 0 {
			t.Errorf("%v: %+v, waits %v", failed.contextTokens, escalations, clock.waits)
		}
	}
}

func TestFunctionalRequestCause(t *testing.T) {
	for _, reply := range []struct {
		status int
		text   string
		cause  RequestCause
	}{
		{400, "Your credit balance is too low", RequestCausePaymentRequired},
		{400, "This model's maximum context length is 8192 tokens", RequestCauseContextTooLong},
		{400, "other", RequestCauseRequestInvalid},
		{402, "", RequestCausePaymentRequired}, {403, "", RequestCauseKeyRefused}, {404, "", RequestCauseModelMissing},
		{408, "", RequestCauseServerFailed}, {409, "", RequestCauseServerFailed}, {418, "", RequestCauseStatusUnknown},
	} {
		if cause := requestCauseOf(modelbackend.ProviderReply{Status: reply.status, Reply: []byte(reply.text)}); cause != reply.cause {
			t.Errorf("%d %q: %s", reply.status, reply.text, cause)
		}
	}
}

// The end of a run and the removal of a request cancel what is under way, and only
// ExecutorOptionsSentMaximum requests are under way at once.
func TestFunctionalExecutorRequestCancel(t *testing.T) {
	canceled, started := make(chan struct{}, 4), make(chan struct{}, 4)
	executor, _ := stubExecutorMake(t, nil, ExecutorOptions{
		ExecutorOptionsSentMaximum: 1,
		ExecutorOptionsRequestSend: func(ctx context.Context, _ []byte) (modelbackend.ProviderReply, error) {
			started <- struct{}{}
			<-ctx.Done()
			canceled <- struct{}{}
			return modelbackend.ProviderReply{}, ctx.Err()
		},
	})
	for gid := range int64(3) {
		executor.CxAbiLlmDecodeExecutorDecodeStartFon(gid, answerTokensOf("hello"))
	}
	<-started
	if len(started) != 0 {
		t.Error("two requests are under way")
	}
	executor.CxAbiLlmDecodeExecutorDecodeRemoveFon(0)
	<-canceled
	<-started
	waited := make(chan struct{})
	go func() {
		executor.CxAbiLlmDecodeExecutorOutputWaitFof(2)
		close(waited)
	}()
	executor.CxAbiLlmDecodeExecutorOutputWaitEndFon()
	<-canceled
	<-waited
	if _, answered := executor.CxAbiLlmDecodeExecutorOutputReadFof(2); answered || len(started) != 0 {
		t.Error("a request was answered or sent after the end")
	}
}
