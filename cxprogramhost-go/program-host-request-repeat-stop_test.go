package cxprogramhost

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

// TestFunctionalRunStopInRequestRepeatWait stops cx-agent while it waits 60
// seconds before a repeated request. The stop must not wait for the end.
func TestFunctionalRunStopInRequestRepeatWait(t *testing.T) {
	agentFolder, err := filepath.Abs("../t0-cx-agent-cx")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusServiceUnavailable)
		time.AfterFunc(500*time.Millisecond, cancel)
	}))
	defer server.Close()
	t.Chdir(t.TempDir())
	var stdout, stderr bytes.Buffer
	start := time.Now()
	code := Run([]string{"--enable=file,net,osproc,clock", agentFolder, "++task=hello", "++model-backend-url=" + server.URL}, RunOptions{RunOptionsStdoutWriter: &stdout, RunOptionsStderrWriter: &stderr, RunOptionsStopContext: ctx})
	if !RunStopped(code) || time.Since(start) > 20*time.Second {
		t.Fatalf("exit %d after %s\nstdout:\n%s", code, time.Since(start), stdout.String())
	}
}
