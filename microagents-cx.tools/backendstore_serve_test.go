package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

var (
	toolsOnce sync.Once
	toolsDir  string
	toolsErr  error
)

// toolsBinary builds this package once for the test binary and returns the
// path of the program named name, which runs the tool of that name.
func toolsBinary(t *testing.T, name string) string {
	t.Helper()
	toolsOnce.Do(func() {
		toolsDir, toolsErr = os.MkdirTemp("", "microagents-tools-")
		if toolsErr != nil {
			return
		}
		command := exec.Command("go", "build", "-o", filepath.Join(toolsDir, "backendstore"), ".")
		command.Env = append(os.Environ(), "GOWORK=off")
		if output, err := command.CombinedOutput(); err != nil {
			toolsErr = &toolsBuildError{err: err, output: string(output)}
			return
		}
		for _, other := range []string{"codingbench", "testgen", "portlayout"} {
			data, err := os.ReadFile(filepath.Join(toolsDir, "backendstore"))
			if err == nil {
				err = os.WriteFile(filepath.Join(toolsDir, other), data, 0o755)
			}
			if err != nil {
				toolsErr = err
				return
			}
		}
	})
	if toolsErr != nil {
		t.Fatal(toolsErr)
	}
	return filepath.Join(toolsDir, name)
}

type toolsBuildError struct {
	err    error
	output string
}

func (e *toolsBuildError) Error() string { return "go build: " + e.err.Error() + "\n" + e.output }

// TestMain removes the programs toolsBinary built.
func TestMain(m *testing.M) {
	code := m.Run()
	if toolsDir != "" {
		os.RemoveAll(toolsDir)
	}
	os.Exit(code)
}

// serveStart runs serve with the arguments until the test ends and returns
// its URL.
func serveStart(t *testing.T, arguments ...string) string {
	t.Helper()
	addressFile := filepath.Join(t.TempDir(), "address")
	done := make(chan error, 1)
	go func() { done <- runServe(append(arguments, "-address-file", addressFile)) }()
	address := addressWait(t, addressFile, done)
	t.Cleanup(func() {
		if response, err := http.Get(address + stopPath); err == nil {
			io.Copy(io.Discard, response.Body)
			response.Body.Close()
		}
		<-done
	})
	return address
}

// providerFake answers every request with a Messages reply and sends the
// API key and the body it got to keys and bodies.
func providerFake(t *testing.T, reply string, keys, bodies chan string) *httptest.Server {
	t.Helper()
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		keys <- r.Header.Get("x-api-key")
		bodies <- string(body)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, reply)
	}))
	t.Cleanup(provider.Close)
	return provider
}

const messagesReply = `{"id":"i","type":"message","role":"assistant","model":"m","content":[{"type":"text","text":"Hi"},{"type":"tool_use","id":"t","name":"read","input":{"path":"a"}}],"stop_reason":"tool_use","usage":{"input_tokens":5,"output_tokens":2}}`

// TestIntegrationServeAPIKeySources runs serve with the key in a file, in
// the environment variable and in neither, and wants the provider to get the
// key of the file first, and serve to refuse an empty or missing file.
func TestIntegrationServeAPIKeySources(t *testing.T) {
	keys, bodies := make(chan string, 8), make(chan string, 8)
	provider := providerFake(t, messagesReply, keys, bodies)
	dir := t.TempDir()
	keyFile := filepath.Join(dir, "provider.key")
	if err := os.WriteFile(keyFile, []byte("  file-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BACKENDSTORE_TEST_KEY", "env-key")
	for _, tc := range []struct {
		name      string
		arguments []string
		want      string
	}{
		{"file before environment", []string{"-api-key-file", keyFile}, "file-key"},
		{"environment", nil, "env-key"},
		{"no key", []string{"-api-key-env", "BACKENDSTORE_UNSET_KEY"}, ""},
	} {
		address := serveStart(t, append([]string{"-memo=false", "-upstream", provider.URL, "-api-key-env", "BACKENDSTORE_TEST_KEY"}, tc.arguments...)...)
		response, err := http.Post(address+"/v1/messages", "application/json", strings.NewReader(`{"model":"m","max_tokens":1,"messages":[]}`))
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, response.Body)
		response.Body.Close()
		if got := <-keys; got != tc.want {
			t.Errorf("%s: the provider got key %q, want %q", tc.name, got, tc.want)
		}
		<-bodies
	}
	empty := filepath.Join(dir, "empty.key")
	if err := os.WriteFile(empty, []byte("\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{empty, filepath.Join(dir, "missing.key")} {
		if err := runServe([]string{"-memo=false", "-upstream", provider.URL, "-api-key-file", file}); err == nil {
			t.Errorf("serve started with the key file %s", file)
		}
	}
}

// TestIntegrationServeAllowOriginList runs serve with a list of origins and
// with origins that are not one, and sends a preflight from each page.
func TestIntegrationServeAllowOriginList(t *testing.T) {
	for _, bad := range []string{"skycoin.github.io", "https://skycoin.github.io/"} {
		if err := runServe([]string{"-memo=false", "-allow-origin", bad}); err == nil {
			t.Errorf("serve started with -allow-origin %q", bad)
		}
	}
	address := serveStart(t, "-memo=false", "-upstream", "http://127.0.0.1:1", "-allow-origin", " https://a.example , http://127.0.0.1:8080,")
	for origin, want := range map[string]int{"https://a.example": 204, "http://127.0.0.1:8080": 204, "https://evil.example": 403} {
		request, _ := http.NewRequest(http.MethodOptions, address+"/v1/messages", nil)
		request.Header.Set("Origin", origin)
		request.Header.Set("Access-Control-Request-Method", "POST")
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != want {
			t.Errorf("preflight from %q: status %d, want %d", origin, response.StatusCode, want)
		}
	}
}

// TestIntegrationServeStreamsReply posts a request that asks for a stream,
// and wants the provider to get it without the stream and the client to get
// server-sent events, and a request that only mentions stream to get the
// plain reply.
func TestIntegrationServeStreamsReply(t *testing.T) {
	keys, bodies := make(chan string, 8), make(chan string, 8)
	provider := providerFake(t, messagesReply, keys, bodies)
	address := serveStart(t, "-memo=false", "-upstream", provider.URL, "-api-key-env", "BACKENDSTORE_UNSET_KEY")
	post := func(body string) (string, string) {
		response, err := http.Post(address+"/v1/messages", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		data, _ := io.ReadAll(response.Body)
		<-keys
		return string(data), <-bodies
	}
	events, sent := post(`{"model":"m","stream":true,"messages":[]}`)
	if strings.Contains(sent, "stream") {
		t.Errorf("the provider got the stream flag: %s", sent)
	}
	for _, want := range []string{"event: message_start\n", `"text":"Hi","type":"text_delta"`, `"partial_json":"{\"path\":\"a\"}"`, `"stop_reason":"tool_use"`, "event: message_stop\n"} {
		if !strings.Contains(events, want) {
			t.Errorf("the events lack %q:\n%s", want, events)
		}
	}
	plain := `{"model":"m","messages":[],"note":"stream"}`
	reply, sent := post(plain)
	if sent != plain || !bytes.Equal([]byte(reply), []byte(messagesReply)) {
		t.Errorf("a request that only mentions stream changed: sent %q, reply %q", sent, reply)
	}
}

// TestIntegrationBackendstoreListdir runs backendstore listdir on a folder
// with names in several folders and wants the files only, as paths below
// the root in byte order.
func TestIntegrationBackendstoreListdir(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"b.md", "memory/a.md", "a.md", "skills/z/x.md"} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	command := exec.Command(toolsBinary(t, "backendstore"), "listdir", "-root", root)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	out, err := command.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, stderr.String())
	}
	if want := "a.md\nb.md\nmemory/a.md\nskills/z/x.md\n"; string(out) != want {
		t.Fatalf("listdir printed %q, want %q", out, want)
	}
}
