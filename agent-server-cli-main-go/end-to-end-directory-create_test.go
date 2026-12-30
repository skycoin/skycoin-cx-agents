package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// TestIntegrationDirectoryCreate has write_file refuse a directory that is not
// there, makes directories with mkdir, replays both turns and takes them back.
func TestIntegrationDirectoryCreate(t *testing.T) {
	cx := cxPath(t)
	e := e2eStart(t, cx)
	for _, agent := range []string{"cx-agent", "femtoclaw"} {
		t.Run(agent, func(t *testing.T) {
			sandbox := "directory-" + agent
			e.run("sandbox", "create", sandbox)
			write := func(path string) string {
				return toolDirective("write_file", map[string]any{"path": path, "content": "two\n"})
			}
			mkdir := func(path string) string {
				return toolDirective("mkdir", map[string]any{"path": path})
			}
			spiffs := filepath.Join(e.data, "sandboxes", sandbox, "folder", "spiffs")
			outside := t.TempDir()
			if err := os.MkdirAll(filepath.Join(spiffs, "kept"), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, filepath.Join(spiffs, "link")); err != nil {
				t.Fatal(err)
			}
			r := e.runStartWait("-sandbox", sandbox, "-agent", agent, "-clock", "1796225984", "-message", strings.Join([]string{
				write("/spiffs/plain.txt") + write("/spiffs/new/a.txt") + write("/spiffs/plain.txt/c.txt"),
				write("/spiffs/up/../../d.txt") + write("/spiffs/link/x/e.txt") + write("/spiffs/bad/"),
				mkdir("/spiffs/deep/er") + mkdir("/spiffs/new") + mkdir("/spiffs/new"),
				mkdir("/spiffs/plain.txt") + mkdir("/spiffs/plain.txt/x") + mkdir("/spiffs/link/y") + mkdir("/spiffs/up/../../z"),
				mkdir("/spiffs/new/it's here") + write("/spiffs/new/it's here/a.txt") + write("/spiffs/kept/b.txt") + mkdir("/spiffs/empty"),
			}, "[[then]]"))
			if r.State != api.RunStateIdle {
				t.Fatalf("run %+v", r)
			}
			found := func(path string) bool {
				_, err := os.Lstat(filepath.Join(spiffs, filepath.FromSlash(path)))
				return err == nil
			}
			for path, want := range map[string]bool{"plain.txt": true, "new/it's here/a.txt": true, "kept/b.txt": true, "empty": true, "new/a.txt": false, "deep": false, "up": false, "bad": false, "../d.txt": false, "../z": false, "../directory-path.txt": false} {
				if found(path) != want {
					t.Errorf("%s exists %v, want %v", path, !want, want)
				}
			}
			if entries, err := os.ReadDir(outside); err != nil || len(entries) > 0 {
				t.Errorf("the directory outside holds %v, %v", entries, err)
			}
			log := e.run("log", r.Identifier)
			for _, answer := range []string{
				"Error: cannot open file for writing: /spiffs/new/a.txt: No such file or directory",
				"Error: cannot open file for writing: /spiffs/plain.txt/c.txt: Not a directory",
				"Error: cannot open file for writing: /spiffs/link/x/e.txt: Permission denied",
				"Error: cannot open file for writing: /spiffs/bad/: Is a directory",
				"Error: cannot create directory: /spiffs/deep/er: No such file or directory",
				"OK: created directory /spiffs/new",
				"Error: cannot create directory: /spiffs/new: File exists",
				"Error: cannot create directory: /spiffs/plain.txt: File exists",
				"Error: cannot create directory: /spiffs/plain.txt/x: Not a directory",
				"Error: cannot create directory: /spiffs/link/y: Permission denied",
				"OK: created directory /spiffs/new/it's here",
			} {
				if !strings.Contains(log, answer) {
					t.Errorf("the log does not hold %q:\n%s", answer, log)
				}
			}
			if diff := e.run("diff", r.Identifier); !strings.Contains(diff, "+++ b/new/it's here/a.txt") {
				t.Errorf("run diff:\n%s", diff)
			}
			// The second turn writes into a directory that held no file when the
			// first one ended, so its replay needs the list of directories.
			second := e.sendWait(r.Identifier, write("/spiffs/empty/later.txt")+"[[then]]"+mkdir("/spiffs/second"))
			if len(second.Turns) != 2 || !found("empty/later.txt") || !found("second") {
				t.Fatalf("second turn %+v", second)
			}
			for _, executor := range []string{"old", "vm"} {
				var started api.Run
				e.json(&started, "replay", r.Identifier, "-executor", executor)
				if replayed := e.runWaitState(started.Identifier, api.RunStateFinished); replayed.Replay == nil || !replayed.Replay.Same {
					t.Errorf("replay on %s: %+v", executor, replayed.Replay)
				}
			}
			var started api.Check
			e.json(&started, "check", r.Identifier, "-executors", "old,vm", "-repeats", "1")
			if check := e.checkWait(started.Identifier); check.Verdict != api.VerdictSame {
				t.Errorf("check %+v", check)
			}

			e.revert(r.Identifier, "turn:2")
			if found("second") || found("empty/later.txt") || !found("empty") {
				t.Errorf("after the revert of turn 2: second %v, later.txt %v, empty %v", found("second"), found("empty/later.txt"), found("empty"))
			}
			e.revert(r.Identifier, "run", "-dry-run")
			if !found("new/it's here/a.txt") {
				t.Error("a dry run removed the new directory")
			}
			undo := e.revert(r.Identifier, "run")
			for path, want := range map[string]bool{"new": false, "empty": false, "kept": true, "kept/b.txt": false} {
				if found(path) != want {
					t.Errorf("after the revert %s exists %v, want %v", path, !want, want)
				}
			}
			e.revert(r.Identifier, "snapshot:"+undo.HistoryEntry)
			if !found("new/it's here/a.txt") {
				t.Error("the undone revert did not give the new directory back")
			}
			if err := os.WriteFile(filepath.Join(spiffs, "new", "mine.txt"), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			e.revert(r.Identifier, "run", "-path", "new/it's here")
			if found("new/it's here") || !found("new/mine.txt") {
				t.Error("the revert of one directory took another file, or left the directory")
			}
		})
	}
}
