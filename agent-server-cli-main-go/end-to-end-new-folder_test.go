package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// TestIntegrationWriteFileNewFolder writes into folders that do not exist, on
// paths that must make none, and takes the run back.
func TestIntegrationWriteFileNewFolder(t *testing.T) {
	cx := cxPath(t)
	e := e2eStart(t, cx)
	for _, agent := range []string{"cx-agent", "femtoclaw"} {
		t.Run(agent, func(t *testing.T) {
			sandbox := "folder-" + agent
			e.run("sandbox", "create", sandbox)
			write := func(path string) string {
				return toolDirective("write_file", map[string]any{"path": path, "content": "two\n"})
			}
			spiffs := filepath.Join(e.data, "sandboxes", sandbox, "folder", "spiffs")
			outside := t.TempDir()
			if err := os.MkdirAll(filepath.Join(spiffs, "kept"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, filepath.Join(spiffs, "link")); err != nil {
				t.Fatal(err)
			}
			r := e.runStartWait("-sandbox", sandbox, "-agent", agent, "-clock", "1796225984", "-message",
				write("/spiffs/plain.txt")+"[[then]]"+write("/spiffs/new folder/it's/a.txt")+"[[then]]"+write("/spiffs/kept/b.txt")+
					"[[then]]"+write("/spiffs/plain.txt/x/c.txt")+"[[then]]"+write("/spiffs/up/../../d.txt")+"[[then]]"+write("/spiffs/link/x/e.txt")+"[[then]]"+write("/spiffs/bad-dir/"))
			if r.State != api.RunStateIdle {
				t.Fatalf("run %+v", r)
			}
			found := func(path string) bool {
				_, err := os.Lstat(filepath.Join(spiffs, filepath.FromSlash(path)))
				return err == nil
			}
			for path, want := range map[string]bool{"plain.txt": true, "new folder/it's/a.txt": true, "kept/b.txt": true, "up": false, "bad-dir": false, "../d.txt": false, "../folder-path.txt": false} {
				if found(path) != want {
					t.Errorf("%s exists %v, want %v", path, !want, want)
				}
			}
			if entries, err := os.ReadDir(outside); err != nil || len(entries) > 0 {
				t.Errorf("the folder outside holds %v, %v", entries, err)
			}
			log := e.run("log", r.Identifier)
			for _, path := range []string{"/spiffs/plain.txt/x/c.txt", "/spiffs/link/x/e.txt", "/spiffs/bad-dir/"} {
				if !strings.Contains(log, "Error: cannot open file for writing: "+path) {
					t.Errorf("no error for %s in the log:\n%s", path, log)
				}
			}
			if diff := e.run("diff", r.Identifier); !strings.Contains(diff, "+++ b/new folder/it's/a.txt") {
				t.Errorf("run diff:\n%s", diff)
			}
			e.run("replay", r.Identifier)
			e.run("check", r.Identifier)

			e.revert(r.Identifier, "run", "-dry-run")
			if !found("new folder/it's/a.txt") {
				t.Error("a dry run removed the new folder")
			}
			undo := e.revert(r.Identifier, "run")
			if found("new folder") || !found("kept") || found("kept/b.txt") {
				t.Errorf("after the revert: new folder %v, kept %v, b.txt %v", found("new folder"), found("kept"), found("kept/b.txt"))
			}
			e.revert(r.Identifier, "snapshot:"+undo.HistoryEntry)
			if !found("new folder/it's/a.txt") {
				t.Error("the undone revert did not give the new folder back")
			}
			if err := os.WriteFile(filepath.Join(spiffs, "new folder", "mine.txt"), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			e.revert(r.Identifier, "run", "-path", "new folder/it's")
			if found("new folder/it's") || !found("new folder/mine.txt") {
				t.Error("the revert of one folder took another file, or left the folder")
			}
		})
	}
}
