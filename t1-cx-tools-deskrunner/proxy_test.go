//go:build !js

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestIntegrationHTTPClientProxy sends requests through the client of the
// posts with the proxy variables a desk sets, to a proxy that answers every
// request, and checks which request reaches it.
func TestIntegrationHTTPClientProxy(t *testing.T) {
	seen := make(chan string, 4)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen <- r.Method + " " + r.Host + r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}))
	defer proxy.Close()
	for _, tc := range []struct {
		name        string
		environment map[string]string
		url         string
		want        string
	}{
		{"http through ALL_PROXY", map[string]string{"ALL_PROXY": proxy.URL}, "http://model.invalid/v1/messages", "GET model.invalid/v1/messages"},
		{"http prefers HTTP_PROXY", map[string]string{"ALL_PROXY": "http://127.0.0.1:1", "HTTP_PROXY": proxy.URL}, "http://model.invalid/a", "GET model.invalid/a"},
	} {
		getenv := func(name string) string { return tc.environment[name] }
		response, err := httpClientMake(getenv).Get(tc.url)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		response.Body.Close()
		if got := <-seen; got != tc.want {
			t.Errorf("%s: the proxy got %q, want %q", tc.name, got, tc.want)
		}
	}
	// An https request goes to HTTPS_PROXY as a CONNECT to the host.
	getenv := func(name string) string {
		return map[string]string{"HTTPS_PROXY": proxy.URL, "ALL_PROXY": "http://127.0.0.1:1"}[name]
	}
	if response, err := httpClientMake(getenv).Get("https://model.invalid/b"); err == nil {
		response.Body.Close()
	}
	if got := <-seen; got != "CONNECT model.invalid:443" {
		t.Errorf("the proxy got %q for an https request, want CONNECT model.invalid:443", got)
	}
}
