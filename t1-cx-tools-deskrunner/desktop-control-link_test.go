package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestIntegrationDesktopControlLink runs cx-agent against the stand-in model
// with a desktop that answers the requests in the desktop folder. The agent
// has no file tools then, so write_file fails.
func TestIntegrationDesktopControlLink(t *testing.T) {
	folder := t.TempDir()
	work := t.TempDir()
	t.Chdir(work)
	t.Setenv("TMPDIR", t.TempDir())
	if err := os.WriteFile(filepath.Join(folder, desktopAnswerFileName), []byte(`{"number":1,"text":"of an earlier run"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	task := `[[tool desktop {"operation":"window_open","application":"terminal"}]] [[tool write_file {"path":"/spiffs/a.txt","content":"a"}]]` +
		`[[then]][[tool desktop {"operation":"window_close","window":"{{result 1}}"}]]`
	finished := make(chan struct{})
	inputs := make(chan []string, 1)
	go func() {
		var received []string
		for {
			select {
			case <-finished:
				inputs <- received
				return
			case <-time.After(5 * time.Millisecond):
			}
			var request desktopRequest
			requestJSON, err := os.ReadFile(filepath.Join(folder, desktopRequestFileName))
			if err != nil || json.Unmarshal(requestJSON, &request) != nil || request.RequestIndex != len(received)+1 {
				continue
			}
			received = append(received, string(request.RequestInput))
			answer, _ := json.Marshal(desktopAnswer{AnswerIndex: request.RequestIndex, AnswerText: "window 7"})
			_ = os.WriteFile(filepath.Join(folder, desktopAnswerFileName), answer, 0o644)
		}
	}()
	var stdout, stderr bytes.Buffer
	code := programRun([]string{"--desktop-folder=" + folder, "--model-stand-in", "--enable=file,net,osproc,clock", "cx-agent", "++task=" + task, "++transcript-file=transcript.txt"}, nil, &stdout, &stderr, nil)
	close(finished)
	received := <-inputs
	if code != 0 {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	expected := []string{`{"operation":"window_open","application":"terminal"}`, `{"operation":"window_close","window":"window 7"}`}
	if strings.Join(received, "\n") != strings.Join(expected, "\n") {
		t.Errorf("the desktop received %q, want %q", received, expected)
	}
	if _, err := os.Stat(filepath.Join(work, "spiffs")); err == nil {
		t.Error("the agent wrote a file without the desktop")
	}
	transcript, err := os.ReadFile("transcript.txt")
	if err != nil || !strings.Contains(string(transcript), "window 7") {
		t.Errorf("transcript %q, %v, want the last answer", transcript, err)
	}
}
