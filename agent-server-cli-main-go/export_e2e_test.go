package main

import (
	"archive/tar"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// tarRewrite copies an archive, changing the members change names and
// adding extra ones.
func tarRewrite(t *testing.T, archive []byte, change func(name string, body []byte) []byte, extra map[string]string) []byte {
	t.Helper()
	var out bytes.Buffer
	reader := tar.NewReader(bytes.NewReader(archive))
	writer := tar.NewWriter(&out)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(reader)
		body = change(header.Name, body)
		header.Size = int64(len(body))
		writer.WriteHeader(header)
		writer.Write(body)
	}
	for name, body := range extra {
		writer.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(body)), Typeflag: tar.TypeReg})
		writer.Write([]byte(body))
	}
	writer.Close()
	return out.Bytes()
}

// TestIntegrationExportImport is the T58h acceptance: a run exported from one data
// folder and imported into an empty one replays and passes its check with
// no backend configured; a changed or extra member is refused.
func TestIntegrationExportImport(t *testing.T) {
	cx := cxPath(t)
	from := e2eStart(t, cx)
	from.run("sandbox", "create", "src")
	message := toolDirective("write_file", map[string]any{"path": "/spiffs/a.txt", "content": "one\ntwo\n"}) +
		"[[then]]" + toolDirective("edit_file", map[string]any{"path": "/spiffs/a.txt", "old_string": "two", "new_string": "2"})
	r := from.runStartWait("-sandbox", "src", "-agent", "femtoclaw", "-message", message, "-clock", "1796225984")
	r = from.sendWait(r.Identifier, toolDirective("read_file", map[string]any{"path": "/spiffs/a.txt"}))
	archive := filepath.Join(t.TempDir(), "run.tar")
	if out, err := from.runErr("export", r.Identifier, "-o", archive); err != nil {
		t.Fatalf("export: %v %s", err, out)
	}
	content, err := os.ReadFile(archive)
	if err != nil || len(content) == 0 {
		t.Fatal("no archive")
	}
	if bytes.Contains(content, []byte(from.token)) {
		t.Fatal("the export holds the API token")
	}

	to := e2eStart(t, cx)
	var imported api.Run
	to.json(&imported, "import", archive)
	if imported.State != api.RunStateImported || imported.ReplayOf != r.Identifier || len(imported.Turns) != 2 || imported.Identifier == r.Identifier {
		t.Fatalf("imported %+v", imported)
	}
	var replay api.Run
	to.json(&replay, "replay", imported.Identifier, "-executor", "vm")
	done := to.runWaitState(replay.Identifier, api.RunStateFinished)
	if done.Replay == nil || !done.Replay.Same {
		t.Fatalf("replay of the import: %+v", done.Replay)
	}
	var check api.Check
	to.json(&check, "check", imported.Identifier, "-executors", "old,vm", "-repeats", "1")
	if result := to.checkWait(check.Identifier); result.Verdict != api.VerdictSame {
		t.Fatalf("check of the import: %s %+v", result.Verdict, result.First)
	}
	if diff := to.run("diff", imported.Identifier); !strings.Contains(diff, "+one") {
		t.Fatalf("diff of the import:\n%s", diff)
	}
	again := filepath.Join(t.TempDir(), "again.tar")
	to.run("export", imported.Identifier, "-o", again)

	changed := tarRewrite(t, content, func(name string, body []byte) []byte {
		if name == "run/turn-1.answer.txt" {
			return append(body, '!')
		}
		return body
	}, nil)
	os.WriteFile(archive, changed, 0o600)
	if out, err := to.runErr("import", archive); err == nil || !strings.Contains(out, api.CodeImportInvalid) {
		t.Fatalf("import of a changed member: %v %s", err, out)
	}
	extra := tarRewrite(t, content, func(name string, body []byte) []byte { return body }, map[string]string{"run/extra.txt": "x"})
	os.WriteFile(archive, extra, 0o600)
	if out, err := to.runErr("import", archive); err == nil || !strings.Contains(out, "not in the manifest") {
		t.Fatalf("import of an extra member: %v %s", err, out)
	}
	escape := tarRewrite(t, content, func(name string, body []byte) []byte { return body }, map[string]string{"../escape.txt": "x"})
	os.WriteFile(archive, escape, 0o600)
	if out, err := to.runErr("import", archive); err == nil || !strings.Contains(out, api.CodeImportInvalid) {
		t.Fatalf("import of a member outside the archive: %v %s", err, out)
	}
}
