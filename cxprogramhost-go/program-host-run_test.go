package cxprogramhost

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

// TestFunctionalRunReplaysCxAgentTape replays the replay-determinism tape of
// cx-agent with the network off and gets the expected output.
func TestFunctionalRunReplaysCxAgentTape(t *testing.T) {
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
	code := Run([]string{"--enable=file,net,osproc,clock", agentFolder, "++host-calls=replay", "++recording-file=tape.txt"}, RunOptions{RunOptionsStdoutWriter: &stdout, RunOptionsStderrWriter: &stderr, RunOptionsHTTPClient: client})
	if code != 0 {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	if stdout.String() != string(expected) {
		t.Fatalf("output differs from expected-output.txt\ngot:\n%s", stdout.String())
	}
}

// TestIntegrationOsprocAnswerPost answers a run client post with the status line and
// the reply, and refuses a command that is not the run client.
func TestIntegrationOsprocAnswerPost(t *testing.T) {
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

// TestFunctionalRunNamesClientAndSandbox runs a CX program that calls a run client
// the arguments name, with the sandbox they name, and checks that it lists
// the sandbox and that the default client is not the one it called.
func TestFunctionalRunNamesClientAndSandbox(t *testing.T) {
	program := t.TempDir()
	source := "package main\n\nimport \"sys/osproc\"\nimport \"sys/string\"\n\nfunc main() {\n\tvar runError i32\n\tvar exitCode i32\n\tvar printed str\n\trunError, exitCode, printed = osproc.Run(\"'/a b/client' run listdir -root files\", 0, 5000, \".\")\n\tstring.PrintLine(printed)\n\tstring.PrintLine(i32.str(runError))\n\tstring.PrintLine(i32.str(exitCode))\n\trunError, exitCode, printed = osproc.Run(\"backendstore listdir -root files\", 0, 5000, \".\")\n\tstring.PrintLine(i32.str(runError))\n}\n"
	if err := os.WriteFile(filepath.Join(program, "main.cx"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	sandbox := t.TempDir()
	for _, name := range []string{"files/b.txt", "files/a.txt"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(sandbox, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(sandbox, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	client := &http.Client{Transport: roundTripRefused{}}
	code := Run([]string{"--enable=file,osproc", "--sandbox=/not-this", "--sandbox=" + sandbox, program, "++host-client-command='/a b/client' run"}, RunOptions{RunOptionsStdoutWriter: &stdout, RunOptionsStderrWriter: &stderr, RunOptionsHTTPClient: client})
	if code != 0 {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	if want := "a.txt\nb.txt\n\n0\n0\n"; !strings.HasPrefix(stdout.String(), want) {
		t.Fatalf("output %q, want it to start with %q", stdout.String(), want)
	}
	if lines := strings.Split(strings.TrimSpace(stdout.String()), "\n"); lines[len(lines)-1] == "0" {
		t.Fatalf("the default client started although the arguments name another: %q", stdout.String())
	}
}

// TestFunctionalRunReplaysBuiltInAgent replays the same tape with the folder argument
// cx-agent and removes the sources it wrote once the run ends.
func TestFunctionalRunReplaysBuiltInAgent(t *testing.T) {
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
	agentRoot := t.TempDir()
	var stdout, stderr bytes.Buffer
	code := Run([]string{"--enable=file,net,osproc,clock", BuiltInAgentName, "++host-calls=replay", "++recording-file=tape.txt"}, RunOptions{
		RunOptionsStdoutWriter:     &stdout,
		RunOptionsStderrWriter:     &stderr,
		RunOptionsHTTPClient:       &http.Client{Transport: roundTripRefused{}},
		RunOptionsBuiltInAgentRoot: agentRoot,
	})
	if code != 0 {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	if stdout.String() != string(expected) {
		t.Fatalf("output differs from expected-output.txt\ngot:\n%s", stdout.String())
	}
	if left, _ := os.ReadDir(agentRoot); len(left) != 0 {
		t.Fatalf("the built in sources were left behind: %v", left)
	}
}
