package modelbackend

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// TestIntegrationForwardRedirectRefused points each provider at an upstream
// that redirects to another host. No request may reach that host, so its
// key goes nowhere but the upstream, with the default client and with one
// the caller gives, such as a proxy client.
func TestIntegrationForwardRedirectRefused(t *testing.T) {
	const syntheticKey = "synthetic-test-key-0000"
	var mu sync.Mutex
	var reached []string
	elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		reached = append(reached, r.Header.Get("x-api-key")+r.Header.Get("Authorization"))
		mu.Unlock()
		w.Write([]byte(`{"type":"message","content":[]}`))
	}))
	defer elsewhere.Close()
	target := strings.Replace(elsewhere.URL, "127.0.0.1", "localhost", 1) + "/v1/messages"
	for _, status := range []int{http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target, status)
		}))
		for _, provider := range []string{ProviderAnthropic, ProviderOpenAI} {
			if _, err := Forward(provider, upstream.URL, syntheticKey, "2023-06-01", []byte(providerTestRequest)); err == nil || !strings.Contains(err.Error(), "follows no redirect") {
				t.Errorf("%s %d: error %v, want the redirect refused", provider, status, err)
			}
			client := &http.Client{Transport: &http.Transport{}}
			if _, err := ForwardThrough(client, provider, upstream.URL, syntheticKey, "2023-06-01", []byte(providerTestRequest)); err == nil || !strings.Contains(err.Error(), "follows no redirect") {
				t.Errorf("%s %d through a client: error %v, want the redirect refused", provider, status, err)
			}
			if client.CheckRedirect != nil {
				t.Error("ForwardThrough changed the caller's client")
			}
		}
		upstream.Close()
	}
	mu.Lock()
	defer mu.Unlock()
	if len(reached) != 0 {
		t.Errorf("the redirect target got %d requests, with keys %q", len(reached), reached)
	}
}
