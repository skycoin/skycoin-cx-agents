package cxprogramhost

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	fileopcodes "github.com/skycoin/skycoin-cx/t5-cx-library-fileopcodes"
)

// TestIntegrationOsprocAnswerPostStatusLine gives the agent the Retry-After
// of the server, and tells a passed time limit from a failed connection.
func TestIntegrationOsprocAnswerPostStatusLine(t *testing.T) {
	served := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			<-served
			return
		}
		w.Header().Set("Retry-After", "15")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()
	defer close(served)
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "net-request.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	answerer := hostClientAnswerer{clientWords: []string{"backendstore"}, client: server.Client(), folder: folder}
	post := func(path string, timeLimitMilliseconds int32) (int32, int32, string) {
		runError, exitCode, answer := answerer.osprocAnswer([]byte("backendstore post -url "+server.URL+path+" -body net-request.json"), 0, timeLimitMilliseconds, []byte("."))
		return runError, exitCode, string(answer)
	}
	if runError, exitCode, answer := post("/busy", 5000); runError != 0 || exitCode != 0 || answer != "429\tretry-after=15\n" {
		t.Fatalf("busy: run error %d, exit %d, answer %q", runError, exitCode, answer)
	}
	if runError, _, _ := post("/slow", 50); runError != fileopcodes.OsprocRunTimeout {
		t.Fatalf("slow: run error %d, want %d", runError, fileopcodes.OsprocRunTimeout)
	}
}
