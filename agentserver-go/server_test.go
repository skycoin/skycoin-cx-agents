package agentserver

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// cxFake writes a script that answers --version, for tests that start no
// agent.
func cxFake(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cx")
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho cx fake\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// serverTest opens a server on a temp data folder with the repository's
// agent folders and serves it with httptest.
func serverTest(t *testing.T, cx string, options ...func(*serverOptions)) (*server, *httptest.Server) {
	t.Helper()
	o := serverOptions{dataDir: filepath.Join(t.TempDir(), "data"), agentsDir: "..", cxPath: cx, holdSeconds: 100, maxRuns: 4, fileBytesMax: 1 << 20}
	for _, option := range options {
		option(&o)
	}
	s, err := serverOpen(o)
	if err != nil {
		t.Fatal(err)
	}
	h := httptest.NewServer(&gate{server: s, next: s.mux()})
	s.listen = strings.TrimPrefix(h.URL, "http://")
	t.Cleanup(func() {
		h.Close()
		s.shutdown()
		s.close()
	})
	return s, h
}

func TestPathClean(t *testing.T) {
	good := map[string]string{"": ".", "/": ".", "a.txt": "a.txt", "/spiffs/a/b.txt": "a/b.txt", "spiffs": ".", "a//b/./c": "a/b/c"}
	for in, want := range good {
		got, err := pathClean(in)
		if err != nil || got != want {
			t.Errorf("pathClean(%q) = %q, %v, want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"../x", "a/../../x", "a\\b", "a\x00b", "/spiffs/../x"} {
		if _, err := pathClean(bad); err == nil {
			t.Errorf("pathClean(%q) accepted", bad)
		}
	}
}

func TestListenCheck(t *testing.T) {
	for _, listen := range []string{"127.0.0.1:0", "[::1]:18090", "localhost:1"} {
		if _, err := listenCheck(listen, false); err != nil {
			t.Errorf("%s refused: %v", listen, err)
		}
	}
	for _, listen := range []string{"0.0.0.0:18090", ":18090", "192.168.1.2:1"} {
		if _, err := listenCheck(listen, false); err == nil {
			t.Errorf("%s accepted without -listen-public", listen)
		}
		if _, err := listenCheck(listen, true); err != nil {
			t.Errorf("%s refused with -listen-public: %v", listen, err)
		}
	}
}

func TestTokenLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "api.token")
	first, err := tokenLoad(path, false)
	if err != nil || len(first) != 64 {
		t.Fatalf("token %q, %v", first, err)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("token mode %v", info.Mode().Perm())
	}
	if again, _ := tokenLoad(path, false); again != first {
		t.Fatal("token changed without -token-rotate")
	}
	if rotated, _ := tokenLoad(path, true); rotated == first {
		t.Fatal("-token-rotate kept the token")
	}
	os.Chmod(path, 0o644)
	if _, err := tokenLoad(path, false); err == nil {
		t.Fatal("a token file readable by others was accepted")
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.txt")
	if err := settingsWrite(path, settingsMake().set("a", "one two").setInt("n", 42).set("multi", "x\ny")); err != nil {
		t.Fatal(err)
	}
	got, err := settingsRead(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.get("a") != "one two" || got.getInt("n") != 42 || got.get("multi") != "x y" {
		t.Fatalf("read back %q", got.bytes())
	}
}

func requestSend(t *testing.T, method, url, token string, header map[string]string) *http.Response {
	t.Helper()
	request, _ := http.NewRequest(method, url, nil)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range header {
		if k == "Host" {
			request.Host = v
			continue
		}
		request.Header.Set(k, v)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	return response
}

func TestGate(t *testing.T) {
	s, h := serverTest(t, cxFake(t), func(o *serverOptions) { o.allowOrigin = "https://page.example" })
	cases := []struct {
		name   string
		method string
		token  string
		header map[string]string
		want   int
	}{
		{"no token", "GET", "", nil, 401},
		{"wrong token", "GET", "x", nil, 401},
		{"token", "GET", s.token, nil, 200},
		{"rebinding host", "GET", s.token, map[string]string{"Host": "evil.example"}, 403},
		{"foreign origin", "GET", s.token, map[string]string{"Origin": "https://evil.example"}, 403},
		{"allowed origin", "GET", s.token, map[string]string{"Origin": "https://page.example"}, 200},
		{"allowed preflight", "OPTIONS", "", map[string]string{"Origin": "https://page.example"}, 204},
	}
	for _, c := range cases {
		response := requestSend(t, c.method, h.URL+"/v1/server", c.token, c.header)
		if response.StatusCode != c.want {
			t.Errorf("%s: status %d, want %d", c.name, response.StatusCode, c.want)
		}
	}
}

func TestSandboxFiles(t *testing.T) {
	s, h := serverTest(t, cxFake(t))
	client := api.ClientMake(h.URL, s.token)
	if _, err := client.SandboxCreate(api.SandboxCreate{SandboxName: "Bad Name"}); apiCode(err) != api.CodeRequestInvalid {
		t.Fatalf("bad name: %v", err)
	}
	if _, err := client.SandboxCreate(api.SandboxCreate{SandboxName: "m", Backing: "memory"}); apiCode(err) != api.CodeBackingUnsupported {
		t.Fatalf("memory backing: %v", err)
	}
	created, err := client.SandboxCreate(api.SandboxCreate{SandboxName: "one"})
	if err != nil {
		t.Fatal(err)
	}
	if created.History != api.HistoryOperations || created.HistoryBytes != api.HistoryBytesDefault || created.Profile != api.ProfileTest {
		t.Fatalf("defaults: %+v", created)
	}
	if _, err := client.SandboxCreate(api.SandboxCreate{SandboxName: "one"}); apiCode(err) != api.CodeSandboxExists {
		t.Fatalf("second create: %v", err)
	}
	if _, err := client.FileWrite("one", "notes/a.txt", []byte("hello\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := client.FileWrite("one", "../escape.txt", []byte("x")); err == nil {
		t.Fatal("a path leaving the sandbox was written")
	}
	if _, err := os.Stat(filepath.Join(s.sandboxFolder("one"), "escape.txt")); err == nil {
		t.Fatal("escape.txt was written outside spiffs")
	}
	content, err := client.FileRead("one", "/spiffs/notes/a.txt")
	if err != nil || string(content) != "hello\n" {
		t.Fatalf("read %q, %v", content, err)
	}
	entries, err := client.FileList("one", "")
	if err != nil || len(entries) != 2 || entries[1].Path != "notes/a.txt" || entries[1].Hash != hashHex([]byte("hello\n")) {
		t.Fatalf("list %+v, %v", entries, err)
	}
	copied, err := client.SandboxCreate(api.SandboxCreate{SandboxName: "two", From: "one"})
	if err != nil || copied.Files != 1 {
		t.Fatalf("copy %+v, %v", copied, err)
	}
	shown, _ := client.SandboxShow("one")
	if shown.TreeHash != copied.TreeHash {
		t.Fatal("a copied sandbox has another tree hash")
	}
	s.sandboxRuns["one"] = "r-busy"
	if _, err := client.FileWrite("one", "b.txt", nil); apiCode(err) != api.CodeSandboxBusy {
		t.Fatalf("write to busy: %v", err)
	}
	delete(s.sandboxRuns, "one")
	if _, err := client.FileDelete("one", "notes/a.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.FileRead("one", "notes/a.txt"); apiCode(err) != api.CodeFileNotFound {
		t.Fatalf("read deleted: %v", err)
	}
	if _, err := client.SandboxDelete("one", false); err != nil {
		t.Fatal(err)
	}
	if _, err := client.SandboxShow("one"); apiCode(err) != api.CodeSandboxNotFound {
		t.Fatalf("show deleted: %v", err)
	}
	agents, err := client.AgentList()
	if err != nil || len(agents) != 4 || agents[1].AgentName != "femtoclaw" || len(agents[1].CodeTools) != 2 {
		t.Fatalf("agents %+v, %v", agents, err)
	}
}

// TestAgentsLoadCxAgent wants cx-agent listed first, from its tiered
// folder, with its tools and the ++ arguments its settings reader takes.
func TestAgentsLoadCxAgent(t *testing.T) {
	s, h := serverTest(t, cxFake(t))
	agents, err := api.ClientMake(h.URL, s.token).AgentList()
	if err != nil || len(agents) == 0 || agents[0].AgentName != "cx-agent" {
		t.Fatalf("agents %+v, %v", agents, err)
	}
	agent := agents[0]
	if !slices.Equal(agent.CodeTools, []string{"check", "run_cx"}) || !slices.Contains(agent.Tools, "write_file") {
		t.Fatalf("cx-agent tools %v, code tools %v", agent.Tools, agent.CodeTools)
	}
	for _, argument := range []string{"task", "host-calls", "recording-file", "replay-file-writes", "code-tools-enabled"} {
		if !slices.Contains(agent.Arguments, argument) {
			t.Errorf("cx-agent arguments %v lack %s", agent.Arguments, argument)
		}
	}
	if folder := s.agentFolder("cx-agent"); filepath.Base(folder) != "t0-cx-agent-cx" {
		t.Fatalf("cx-agent folder %s", folder)
	}
	if _, err := api.ClientMake(h.URL, s.token).SandboxCreate(api.SandboxCreate{SandboxName: "default"}); err != nil {
		t.Fatal(err)
	}
	if info, err := s.runStartCheck(api.RunStart{Sandbox: "default", UserRequestText: "hi"}); err != nil || info.Agent != api.AgentNameDefault {
		t.Fatalf("a run start with no agent: %+v, %v", info, err)
	}
}

func apiCode(err error) string {
	if apiError, ok := err.(*api.Error); ok {
		return apiError.Code
	}
	if err == nil {
		return ""
	}
	return "not an API error: " + err.Error()
}
