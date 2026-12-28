package modelbackend

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestUnitRetryAfterSecondsTextRead(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 500, time.UTC)
	for header, want := range map[string]string{
		"": "", "soon": "", "-1": "", "1.5": "", "0": "0", " 15 ": "15", "007": "7",
		"Mon, 28 Dec 2026 10:00:30 GMT": "30", "Mon, 28 Dec 2026 09:00:00 GMT": "0",
		"99999999999999": "999999999",
	} {
		if got := RetryAfterSecondsTextRead(header, now); got != want {
			t.Errorf("Retry-After %q: %q, want %q", header, got, want)
		}
	}
}

func TestUnitProviderReplyUsable(t *testing.T) {
	call := `{"type":"tool_use","id":"a","name":"check","input":{}}`
	for reply, want := range map[string]bool{
		`{"content":[{"type":"text","text":"done"}]}`:               true,
		`{"content":[` + call + `]}`:                                true,
		`{"content":[` + strings.Repeat(call+",", 16) + call + `]}`: false,
		`{"content":[{"type":"text","text":""}]}`:                   false,
		`{"content":[{"type":"text","text":"cu`:                     false,
	} {
		if got := ProviderReplyUsable(http.StatusOK, []byte(reply)); got != want {
			t.Errorf("%s: usable %v, want %v", reply, got, want)
		}
	}
	if ProviderReplyUsable(529, nil) || ProviderReplyUsable(429, nil) || !ProviderReplyUsable(400, nil) || !ProviderReplyUsable(401, nil) {
		t.Error("only a temporary status makes an error reply unusable")
	}
}

// TestIntegrationForwardRetryAfter wants the Retry-After of the provider and
// the stop reason of a reply that was cut inside a tool call.
func TestIntegrationForwardRetryAfter(t *testing.T) {
	status, reply := http.StatusTooManyRequests, `{"error":{"message":"slow down","type":"rate_limit"}}`
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "7")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	defer upstream.Close()
	for _, provider := range []string{ProviderAnthropic, ProviderOpenAI} {
		forwarded, err := Forward(provider, upstream.URL, "", "2023-06-01", []byte(providerTestRequest))
		if err != nil || forwarded.Status != status || forwarded.RetryAfterSecondsText != "7" {
			t.Fatalf("%s: %+v %v", provider, forwarded, err)
		}
	}
	status, reply = http.StatusOK, `{"choices":[{"finish_reason":"length","message":{"content":"","tool_calls":[{"id":"a","function":{"name":"write_file","arguments":"{\"path\":\"/spi"}}]}}]}`
	forwarded, err := Forward(ProviderOpenAI, upstream.URL, "", "", []byte(providerTestRequest))
	if err != nil || !strings.Contains(string(forwarded.Reply), `"stop_reason":"max_tokens"`) {
		t.Fatalf("cut tool call: %s %v", forwarded.Reply, err)
	}
}
