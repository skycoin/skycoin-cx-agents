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

// TestIntegrationServeTokenFile runs serve on an address that is not
// loopback. Without -token-file it refuses to start. With one, a request
// needs the token as its key, and the provider still gets only its own key.
func TestIntegrationServeTokenFile(t *testing.T) {
	var providerKeys []string
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		providerKeys = append(providerKeys, r.Header.Get("x-api-key"))
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"m","type":"message","role":"assistant","content":[{"type":"text","text":"hi"}],"stop_reason":"end_turn"}`))
	}))
	defer provider.Close()
	dir := t.TempDir()
	t.Setenv("BACKENDSTORE_TEST_PROVIDER_KEY", "synthetic-provider-key")
	serve := func(extra ...string) (chan error, string) {
		addressFile := filepath.Join(dir, "address")
		os.Remove(addressFile)
		done := make(chan error, 1)
		go func() {
			done <- runServe(append([]string{"-memo=false", "-upstream", provider.URL, "-api-key-env", "BACKENDSTORE_TEST_PROVIDER_KEY",
				"-listen", "0.0.0.0:0", "-address-file", addressFile}, extra...))
		}()
		return done, addressFile
	}

	done, addressFile := serve()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "not a loopback address") {
			t.Errorf("serve on 0.0.0.0 without a token: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("serve on 0.0.0.0 without a token is still running")
		if address, err := os.ReadFile(addressFile); err == nil {
			runStop([]string{"-url", strings.TrimSpace(string(address))})
		}
		<-done
	}

	tokenFile := filepath.Join(dir, "serve.token")
	if err := os.WriteFile(tokenFile, []byte("synthetic-serve-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	done, addressFile = serve("-token-file", tokenFile)
	address := strings.Replace(addressWait(t, addressFile, done), "0.0.0.0", "127.0.0.1", 1)
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 10 * time.Second}
	post := func(header, value string) int {
		request, _ := http.NewRequest(http.MethodPost, address+"/v1/messages", stringsReader(`{"model":"m","max_tokens":10,"messages":[{"role":"user","content":"hi"}]}`))
		request.Header.Set("Content-Type", "application/json")
		if header != "" {
			request.Header.Set(header, value)
		}
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, response.Body)
		response.Body.Close()
		return response.StatusCode
	}
	for _, tc := range []struct {
		header, value string
		status        int
	}{
		{"", "", http.StatusUnauthorized},
		{"x-api-key", "wrong", http.StatusUnauthorized},
		{"Authorization", "Bearer wrong", http.StatusUnauthorized},
		{"Authorization", "Bearer synthetic-serve-token", http.StatusOK},
		{"x-api-key", "synthetic-serve-token", http.StatusOK},
	} {
		if got := post(tc.header, tc.value); got != tc.status {
			t.Errorf("%s %q: status %d, want %d", tc.header, tc.value, got, tc.status)
		}
	}
	if len(providerKeys) != 2 || providerKeys[0] != "synthetic-provider-key" || providerKeys[1] != "synthetic-provider-key" {
		t.Errorf("the provider got keys %q, want its own key twice", providerKeys)
	}
	if err := runStop([]string{"-url", address}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		t.Fatalf("serve stopped on a stop without the token: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	if err := runStop([]string{"-url", address, "-token-file", tokenFile}); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
