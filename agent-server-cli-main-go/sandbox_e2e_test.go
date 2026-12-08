package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// TestIntegrationSandboxRoundTrip is the T58a acceptance: sandbox create, file put,
// file ls, show and delete through the CLI, a request with no token gets
// 401, and a public listen address without -listen-public is refused.
func TestIntegrationSandboxRoundTrip(t *testing.T) {
	e := e2eStart(t, cxFake(t))

	var server api.Server
	e.json(&server, "server")
	if server.CXVersion != "cx fake" || server.StateFolder != e.data {
		t.Fatalf("server %+v", server)
	}
	if !strings.Contains(e.run("backend", "list"), "stub") {
		t.Fatal("backend list has no stub")
	}

	var created api.Sandbox
	e.json(&created, "sandbox", "create", "work", "-history", "snapshots")
	if created.SandboxName != "work" || created.History != api.HistorySnapshots || created.State != api.SandboxStateIdle {
		t.Fatalf("created %+v", created)
	}
	notes := filepath.Join(t.TempDir(), "notes.md")
	os.WriteFile(notes, []byte("# notes\nline\n"), 0o600)
	e.run("file", "put", "work", "/spiffs/memory/notes.md", notes)
	if _, err := e.runInput([]byte("from stdin"), "file", "put", "work", "in.txt", "-"); err != nil {
		t.Fatal(err)
	}
	listing := e.run("file", "ls", "work")
	for _, want := range []string{"memory/", "memory/notes.md", "in.txt"} {
		if !strings.Contains(listing, want) {
			t.Fatalf("file ls has no %s:\n%s", want, listing)
		}
	}
	if got := e.run("file", "get", "work", "memory/notes.md"); got != "# notes\nline\n" {
		t.Fatalf("file get %q", got)
	}
	var shown api.Sandbox
	e.json(&shown, "sandbox", "show", "work")
	if shown.Files != 2 || shown.TreeHash == "" || shown.Folder == "" {
		t.Fatalf("show %+v", shown)
	}
	var list []api.Sandbox
	e.json(&list, "sandbox", "list")
	if len(list) != 2 || list[0].SandboxName != api.SandboxNameDefault || list[1].SandboxName != "work" {
		t.Fatalf("list %+v", list)
	}
	e.run("file", "rm", "work", "in.txt")
	if out, err := e.runErr("file", "get", "work", "in.txt"); err == nil || !strings.Contains(out, api.CodeFileNotFound) {
		t.Fatalf("get removed file: %v %s", err, out)
	}
	if out, err := e.runErr("sandbox", "create", "work"); err == nil || !strings.Contains(out, api.CodeSandboxExists) {
		t.Fatalf("second create: %v %s", err, out)
	}

	var agents []api.Agent
	e.json(&agents, "agent", "list")
	if len(agents) != 3 {
		t.Fatalf("agents %+v", agents)
	}
	if !strings.Contains(e.run("agent", "show", "zclaw"), "memory_set") {
		t.Fatal("agent show zclaw has no memory_set tool")
	}

	var deleted api.SandboxDeleted
	e.json(&deleted, "sandbox", "delete", "work")
	if !deleted.Deleted {
		t.Fatal("not deleted")
	}
	if out, err := e.runErr("sandbox", "show", "work"); err == nil || !strings.Contains(out, api.CodeSandboxNotFound) {
		t.Fatalf("show deleted: %v %s", err, out)
	}

	empty := filepath.Join(t.TempDir(), "empty.token")
	os.WriteFile(empty, []byte("wrong\n"), 0o600)
	command := exec.Command(e.cli, "-server", e.address, "-token-file", empty, "server")
	if out, err := command.CombinedOutput(); err == nil || !strings.Contains(string(out), api.CodeTokenMissing) {
		t.Fatalf("wrong token: %v %s", err, out)
	}
}

func TestIntegrationListenPublicRefused(t *testing.T) {
	serverBinary, _ := binariesBuild(t)
	command := exec.Command(serverBinary, "-data", filepath.Join(t.TempDir(), "data"), "-listen", "0.0.0.0:0", "-agents", "..", "-cx", cxFake(t))
	out, err := command.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "-listen-public") {
		t.Fatalf("0.0.0.0 without -listen-public: %v %s", err, out)
	}
}
