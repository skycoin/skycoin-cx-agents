package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestIntegrationOriginGate(t *testing.T) {
	reached := 0
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached++
		w.WriteHeader(http.StatusOK)
	})
	const page = "https://skycoin.github.io"
	for _, tc := range []struct {
		name      string
		allow     string
		method    string
		headers   map[string]string
		status    int
		reached   bool
		wantAllow map[string]string
	}{
		{name: "no origin, no flag", method: "POST", status: 200, reached: true,
			wantAllow: map[string]string{"Access-Control-Allow-Origin": ""}},
		{name: "origin, no flag", method: "POST", headers: map[string]string{"Origin": page}, status: 403},
		{name: "other origin", allow: page, method: "POST", headers: map[string]string{"Origin": "https://evil.example"}, status: 403},
		{name: "other origin preflight", allow: page, method: "OPTIONS",
			headers: map[string]string{"Origin": "https://evil.example", "Access-Control-Request-Method": "POST"}, status: 403},
		{name: "allowed post", allow: page, method: "POST", headers: map[string]string{"Origin": page}, status: 200, reached: true,
			wantAllow: map[string]string{"Access-Control-Allow-Origin": page, "Vary": "Origin"}},
		{name: "allowed preflight", allow: page, method: "OPTIONS",
			headers: map[string]string{"Origin": page, "Access-Control-Request-Method": "POST",
				"Access-Control-Request-Headers": "content-type,anthropic-version"},
			status: 204,
			wantAllow: map[string]string{"Access-Control-Allow-Origin": page, "Access-Control-Allow-Methods": "POST, GET, OPTIONS",
				"Access-Control-Allow-Headers": "content-type,anthropic-version", "Access-Control-Allow-Private-Network": ""}},
		{name: "private network preflight", allow: page, method: "OPTIONS",
			headers:   map[string]string{"Origin": page, "Access-Control-Request-Method": "POST", "Access-Control-Request-Private-Network": "true"},
			status:    204,
			wantAllow: map[string]string{"Access-Control-Allow-Origin": page, "Access-Control-Allow-Private-Network": "true"}},
		{name: "any origin", allow: "*", method: "POST", headers: map[string]string{"Origin": "http://localhost:3000"}, status: 200, reached: true,
			wantAllow: map[string]string{"Access-Control-Allow-Origin": "http://localhost:3000"}},
	} {
		gate, err := originGateParse(tc.allow, next)
		if err != nil {
			t.Fatal(err)
		}
		reached = 0
		r := httptest.NewRequest(tc.method, "http://127.0.0.1:18080/v1/messages", nil)
		for k, v := range tc.headers {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		gate.ServeHTTP(w, r)
		if w.Code != tc.status || (reached == 1) != tc.reached {
			t.Errorf("%s: status %d reached %d, want %d %v", tc.name, w.Code, reached, tc.status, tc.reached)
		}
		for k, v := range tc.wantAllow {
			if got := w.Header().Get(k); got != v {
				t.Errorf("%s: %s = %q, want %q", tc.name, k, got, v)
			}
		}
	}
}

// TestIntegrationServeAllowOriginEndToEnd runs serve with -allow-origin and
// -api-key-file against a fake provider, sends a preflight and a request as
// a browser page would, and checks that the key reached only the provider.
func TestIntegrationServeAllowOriginEndToEnd(t *testing.T) {
	var seenKey string
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenKey = r.Header.Get("x-api-key")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"m","type":"message","role":"assistant","content":[{"type":"text","text":"hi"}],"stop_reason":"end_turn"}`))
	}))
	defer provider.Close()
	dir := t.TempDir()
	keyFile := filepath.Join(dir, "provider.key")
	if err := os.WriteFile(keyFile, []byte("test-key-2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	addressFile := filepath.Join(dir, "address")
	done := make(chan error, 1)
	go func() {
		done <- runServe([]string{"-memo=false", "-upstream", provider.URL, "-api-key-env", "BACKENDSTORE_UNSET_KEY",
			"-api-key-file", keyFile, "-allow-origin", "https://skycoin.github.io", "-address-file", addressFile})
	}()
	address := addressWait(t, addressFile, done)
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 10 * time.Second}
	preflight, _ := http.NewRequest(http.MethodOptions, address+"/v1/messages", nil)
	preflight.Header.Set("Origin", "https://skycoin.github.io")
	preflight.Header.Set("Access-Control-Request-Method", "POST")
	preflight.Header.Set("Access-Control-Request-Private-Network", "true")
	response, err := client.Do(preflight)
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, response.Body)
	response.Body.Close()
	if response.StatusCode != http.StatusNoContent || response.Header.Get("Access-Control-Allow-Private-Network") != "true" {
		t.Errorf("preflight: %d %v", response.StatusCode, response.Header)
	}
	post, _ := http.NewRequest(http.MethodPost, address+"/v1/messages",
		stringsReader(`{"model":"m","max_tokens":10,"messages":[{"role":"user","content":"hi"}]}`))
	post.Header.Set("Origin", "https://skycoin.github.io")
	post.Header.Set("Content-Type", "application/json")
	response, err = client.Do(post)
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, response.Body)
	response.Body.Close()
	if response.StatusCode != http.StatusOK || response.Header.Get("Access-Control-Allow-Origin") != "https://skycoin.github.io" {
		t.Errorf("post: %d %v", response.StatusCode, response.Header)
	}
	if seenKey != "test-key-2" {
		t.Errorf("the provider got key %q, want the one of -api-key-file", seenKey)
	}
	if response, err := client.Get(address + stopPath); err == nil {
		io.Copy(io.Discard, response.Body)
		response.Body.Close()
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// addressWait waits for serve to write its URL to addressFile.
func addressWait(t *testing.T, addressFile string, done chan error) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-done:
			t.Fatalf("serve stopped: %v", err)
		default:
		}
		if data, err := os.ReadFile(addressFile); err == nil && len(data) > 0 {
			return strings.TrimSpace(string(data))
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("serve wrote no address")
	return ""
}

func stringsReader(s string) *strings.Reader {
	return strings.NewReader(s)
}
