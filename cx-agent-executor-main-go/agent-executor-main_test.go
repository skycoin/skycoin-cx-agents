package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	modelstub "github.com/skycoin/skycoin-cx-agents/modelstub-go"
)

// keyRepairReader writes the right key and gives a line at each read, as a person does.
type keyRepairReader string

func (keyPath keyRepairReader) Read(line []byte) (int, error) {
	if err := os.WriteFile(string(keyPath), []byte("right\n"), 0o600); err != nil {
		return 0, err
	}
	line[0] = '\n'
	return 1, nil
}

// The command asks for a repair of the key and the program then ends as with the stub.
func TestIntegrationAgentExecutorMainRepair(t *testing.T) {
	program, err := filepath.Abs("../cx-agent-executor-go/three-contexts-decode.cx")
	if err != nil {
		t.Fatal(err)
	}
	const want = "The third answer\nThe first answer\nThe second answer\n"
	var stdout, stderr bytes.Buffer
	if exitCode := programArgumentsRun([]string{"-stub", program}, strings.NewReader(""), &stdout, &stderr); exitCode != 0 || stdout.String() != want {
		t.Errorf("exit %d\n%s%s", exitCode, stdout.String(), stderr.String())
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Header.Get("x-api-key") != "right" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		status, reply, err := modelstub.ReplyFor(body)
		if err != nil {
			t.Error(err)
		}
		w.WriteHeader(status)
		_, _ = w.Write(reply)
	}))
	defer server.Close()
	stdout.Reset()
	folder := t.TempDir()
	keyPath, logPath := filepath.Join(folder, "key"), filepath.Join(folder, "log")
	exitCode := programArgumentsRun([]string{"-upstream-url", server.URL, "-api-key-file", keyPath, "-log-file", logPath, program}, keyRepairReader(keyPath), &stdout, &stderr)
	if exitCode != 0 || stdout.String() != want {
		t.Errorf("exit %d\n%s", exitCode, stdout.String())
	}
	log, err := os.ReadFile(logPath)
	if err != nil || !strings.Contains(string(log), "attention-required\tsent-count=1\tcause=key-refused") || strings.Contains(string(log), "right") {
		t.Errorf("%v\n%s", err, log)
	}
}
