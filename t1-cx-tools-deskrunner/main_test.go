package main

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// roundTripRefused fails every request, so a test that uses it shows the
// run made none.
type roundTripRefused struct{}

func (roundTripRefused) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("the network is off in this test")
}

// TestProgramRunReplaysCxAgentTape replays the replay-determinism tape of
// cx-agent with the network off and gets the expected output.
func TestProgramRunReplaysCxAgentTape(t *testing.T) {
	agentFolder, err := filepath.Abs("../t0-cx-agent-cx")
	if err != nil {
		t.Fatal(err)
	}
	tape, err := os.ReadFile("../t0-cx-agent-cx.test/replay-determinism.tape.txt")
	if err != nil {
		t.Fatal(err)
	}
	expected, err := os.ReadFile("../t0-cx-agent-cx.test/replay-determinism.expected-output.txt")
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "tape.txt"), tape, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(folder)
	var stdout, stderr bytes.Buffer
	client := &http.Client{Transport: roundTripRefused{}}
	code := programRun([]string{"--enable=file,net,osproc", agentFolder, "++host-calls=replay", "++recording-file=tape.txt"}, &stdout, &stderr, client)
	if code != 0 {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	if stdout.String() != string(expected) {
		t.Fatalf("output differs from expected-output.txt\ngot:\n%s", stdout.String())
	}
}

// TestOsprocAnswerPost answers a run client post with the status line and
// the reply, and refuses a command that is not the run client.
func TestOsprocAnswerPost(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/v1/messages" || string(body) != `{"model":"m"}` {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"content":[]}`)
	}))
	defer server.Close()
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "net-request.json"), []byte(`{"model":"m"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	answerer := hostClientAnswerer{clientWords: []string{"backendstore"}, client: server.Client(), folder: folder}
	runError, exitCode, answer := answerer.osprocAnswer([]byte("backendstore post -url "+server.URL+"/v1/messages -body net-request.json"), 0, 5000, []byte("."))
	if runError != 0 || exitCode != 0 || string(answer) != "200\n{\"content\":[]}" {
		t.Fatalf("post: run error %d, exit %d, answer %q", runError, exitCode, answer)
	}
	runError, _, _ = answerer.osprocAnswer([]byte("sh -c true"), 0, 5000, []byte(folder))
	if runError == 0 {
		t.Fatal("a command that is not the run client started")
	}
	_, exitCode, answer = answerer.osprocAnswer([]byte("backendstore tool -name check"), 0, 5000, []byte(folder))
	if exitCode == 0 || !strings.Contains(string(answer), "not post, head or listdir") {
		t.Fatalf("tool: exit %d, answer %q", exitCode, answer)
	}
}

func TestHostClientCommandOf(t *testing.T) {
	if command := hostClientCommandOf([]string{"."}); command != hostClientCommandDefault {
		t.Fatalf("default %q", command)
	}
	if command := hostClientCommandOf([]string{".", "++host-client-command='/a b/client' run"}); command != "'/a b/client' run" {
		t.Fatalf("named %q", command)
	}
}

func TestSandboxOf(t *testing.T) {
	if folder := sandboxOf([]string{"--enable=file", "."}); folder != "" {
		t.Fatalf("default %q", folder)
	}
	if folder := sandboxOf([]string{"-sandbox=/a", "--sandbox=/b", ".", "++sandbox=/c"}); folder != "/b" {
		t.Fatalf("named %q", folder)
	}
}

func TestProxyOf(t *testing.T) {
	environment := map[string]string{"ALL_PROXY": "socks5h://127.0.0.1:4445", "HTTPS_PROXY": "http://p:1"}
	getenv := func(name string) string { return environment[name] }
	if proxy := proxyOf(getenv, "http"); proxy != "socks5h://127.0.0.1:4445" {
		t.Fatalf("http %q", proxy)
	}
	if proxy := proxyOf(getenv, "https"); proxy != "http://p:1" {
		t.Fatalf("https %q", proxy)
	}
}

// TestProgramRunReplaysBuiltInAgent replays the same tape with the folder
// argument cx-agent, which runs the sources built into deskrunner.
func TestProgramRunReplaysBuiltInAgent(t *testing.T) {
	tape, err := os.ReadFile("../t0-cx-agent-cx.test/replay-determinism.tape.txt")
	if err != nil {
		t.Fatal(err)
	}
	expected, err := os.ReadFile("../t0-cx-agent-cx.test/replay-determinism.expected-output.txt")
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "tape.txt"), tape, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(folder)
	t.Setenv("TMPDIR", t.TempDir())
	var stdout, stderr bytes.Buffer
	client := &http.Client{Transport: roundTripRefused{}}
	code := programRun([]string{"--enable=file,net,osproc", "cx-agent", "++host-calls=replay", "++recording-file=tape.txt"}, &stdout, &stderr, client)
	if code != 0 {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	if stdout.String() != string(expected) {
		t.Fatalf("output differs from expected-output.txt\ngot:\n%s", stdout.String())
	}
}
