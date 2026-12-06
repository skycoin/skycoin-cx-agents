package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// fileOr reads a sandbox file, or "absent".
func (e *e2e) fileOr(sandbox, path string) string {
	e.t.Helper()
	out, err := e.runErr("file", "get", sandbox, path)
	if err != nil {
		if strings.Contains(out, api.CodeFileNotFound) {
			return "absent"
		}
		e.t.Fatalf("file get %s %s: %v %s", sandbox, path, err, out)
	}
	return out
}

func (e *e2e) revert(id, before string, extra ...string) api.RevertResult {
	e.t.Helper()
	var result api.RevertResult
	e.json(&result, append([]string{"revert", id, "-before", before}, extra...)...)
	return result
}

func filesCount(t *testing.T, dir string) int {
	t.Helper()
	count := 0
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			count++
		}
		return nil
	})
	return count
}

// TestIntegrationFileHistory is the T58f acceptance.
func TestIntegrationFileHistory(t *testing.T) {
	cx := cxPath(t)
	e := e2eStart(t, cx)
	e.run("sandbox", "create", "hist")
	turn1 := toolDirective("write_file", map[string]any{"path": "/spiffs/a.txt", "content": "one\ntwo\n"}) +
		"[[then]]" + toolDirective("edit_file", map[string]any{"path": "/spiffs/a.txt", "old_string": "two", "new_string": "2"}) +
		"[[then]]" + toolDirective("write_file", map[string]any{"path": "/spiffs/b.txt", "content": "bee"})
	r := e.runStartWait("-sandbox", "hist", "-agent", "femtoclaw", "-message", turn1, "-clock", "1796225984")
	e.run("file", "rm", "hist", "a.txt")
	turn2 := toolDirective("edit_file", map[string]any{"path": "/spiffs/b.txt", "old_string": "bee", "new_string": "BEE"})
	r = e.sendWait(r.Identifier, turn2)
	if r.State != api.RunStateIdle || r.Turns[1].StartSnapshot == "" || r.Turns[1].EndSnapshot == "" {
		t.Fatalf("run %s %+v", r.State, r.Turns)
	}
	endTree := e.sandboxTree("hist")
	if endTree != r.Turns[1].EndSnapshot {
		t.Fatal("the folder is not the end snapshot")
	}

	// Each write of a.txt and b.txt, in order, and the state before it.
	var rows []api.Operation
	e.json(&rows, "ops", r.Identifier, "-kind", "file")
	type opWant struct {
		seq  int
		a, b string
	}
	var writes []opWant
	wantBefore := []struct{ a, b string }{{"absent", "absent"}, {"one\ntwo\n", "absent"}, {"one\n2\n", "absent"}, {"absent", "bee"}}
	for _, op := range rows {
		if op.FileOp == "write" && (op.Path == "spiffs/a.txt" || op.Path == "spiffs/b.txt") {
			if !op.Revertible || !op.DiffPresent {
				t.Fatalf("op %+v is not revertible", op)
			}
			if len(writes) < len(wantBefore) {
				writes = append(writes, opWant{op.Sequence, wantBefore[len(writes)].a, wantBefore[len(writes)].b})
			}
		}
	}
	if len(writes) != 4 {
		t.Fatalf("writes of a.txt and b.txt: %+v", rows)
	}
	for _, w := range writes {
		result := e.revert(r.Identifier, "op:"+strconv.Itoa(w.seq))
		if got := e.fileOr("hist", "a.txt"); got != w.a {
			t.Errorf("before op %d: a.txt %q, want %q", w.seq, got, w.a)
		}
		if got := e.fileOr("hist", "b.txt"); got != w.b {
			t.Errorf("before op %d: b.txt %q, want %q", w.seq, got, w.b)
		}
		if result.TreeHash != e.sandboxTree("hist") {
			t.Errorf("before op %d: the answer's tree is not the folder's", w.seq)
		}
	}
	// Every op of a turn applied to its start is its end: revert before the
	// first op of turn 2 is turn 2's start, and of every op of turn 1 after
	// the last write gives the files of turn 1's end.
	for _, op := range rows {
		if op.Turn == 2 {
			e.revert(r.Identifier, "op:"+strconv.Itoa(op.Sequence))
			if e.sandboxTree("hist") != r.Turns[1].StartSnapshot {
				t.Fatal("revert before the first op of turn 2 is not turn 2's start")
			}
			break
		}
	}

	e.revert(r.Identifier, "run")
	if e.sandboxTree("hist") != r.Turns[0].StartSnapshot {
		t.Fatal("revert before the run is not the run's start")
	}
	result := e.revert(r.Identifier, "turn:2")
	if e.sandboxTree("hist") != r.Turns[1].StartSnapshot || result.TreeHash != r.Turns[1].StartSnapshot {
		t.Fatal("revert before turn 2 is not turn 2's start")
	}
	before := e.sandboxTree("hist")
	dry := e.revert(r.Identifier, "run", "-dry-run")
	if !dry.DryRun || len(dry.Changes) == 0 || e.sandboxTree("hist") != before {
		t.Fatalf("dry run %+v changed the folder", dry)
	}
	undo := e.revert(r.Identifier, "snapshot:"+endTree)
	if e.sandboxTree("hist") != endTree {
		t.Fatal("revert to a snapshot did not give it back")
	}
	e.revert(r.Identifier, "snapshot:"+undo.HistoryEntry)
	if e.sandboxTree("hist") != before {
		t.Fatal("a revert was not undone by reverting to its history entry")
	}
	e.revert(r.Identifier, "snapshot:"+endTree)

	diff := e.run("diff", r.Identifier)
	if !strings.Contains(diff, "+++ b/b.txt") || !strings.Contains(diff, "+BEE") {
		t.Fatalf("run diff:\n%s", diff)
	}
	if opDiff := e.run("diff", r.Identifier, "-op", strconv.Itoa(writes[1].seq)); !strings.Contains(opDiff, "-two") || !strings.Contains(opDiff, "+2") {
		t.Fatalf("op diff:\n%s", opDiff)
	}
	if turnDiff := e.run("diff", r.Identifier, "-turn", "2", "-path", "b.txt"); !strings.Contains(turnDiff, "-bee") || strings.Contains(turnDiff, "a.txt") {
		t.Fatalf("turn 2 diff:\n%s", turnDiff)
	}

	// A later run that changes b.txt makes revert of the first a conflict.
	later := e.runStartWait("-sandbox", "hist", "-agent", "femtoclaw", "-message", toolDirective("write_file", map[string]any{"path": "/spiffs/b.txt", "content": "later"}))
	if out, err := e.runErr("revert", r.Identifier, "-before", "run"); err == nil || !strings.Contains(out, api.CodeRevertConflict) || !strings.Contains(out, later.Identifier) {
		t.Fatalf("revert over a later run: %v %s", err, out)
	}
	e.revert(r.Identifier, "run", "-force", "-path", "b.txt")
	if e.fileOr("hist", "b.txt") != "absent" {
		t.Fatal("forced revert of b.txt")
	}

	var copied api.Sandbox
	e.json(&copied, "sandbox", "create", "copy", "-from-run", r.Identifier, "-turn", "1")
	if copied.TreeHash != r.Turns[0].EndSnapshot {
		t.Fatal("a sandbox from a run's turn 1 is not its end")
	}

	// History off keeps no object and no snapshot.
	e.run("sandbox", "create", "off", "-history", "off")
	objects := filesCount(t, filepath.Join(e.data, "objects"))
	snapshots := filesCount(t, filepath.Join(e.data, "snapshots"))
	offRun := e.runStartWait("-sandbox", "off", "-agent", "femtoclaw", "-message", turn1)
	e.run("file", "put", "off", "user.txt", filepath.Join(e.data, "api.token"))
	if filesCount(t, filepath.Join(e.data, "objects")) != objects || filesCount(t, filepath.Join(e.data, "snapshots")) != snapshots {
		t.Fatal("a sandbox with history off wrote objects or snapshots")
	}
	if out, err := e.runErr("revert", offRun.Identifier, "-before", "run"); err == nil || !strings.Contains(out, api.CodeHistoryOff) {
		t.Fatalf("revert with history off: %v %s", err, out)
	}

	// A cap prunes the oldest run's op versions first.
	e.run("sandbox", "create", "capped", "-history-bytes", "1")
	first := e.runStartWait("-sandbox", "capped", "-agent", "femtoclaw", "-message", turn1)
	e.runStartWait("-sandbox", "capped", "-agent", "femtoclaw", "-message", turn2)
	var pruned api.Run
	e.json(&pruned, "run", "show", first.Identifier)
	if pruned.HistoryPruned == "" {
		t.Fatal("a sandbox over its cap pruned nothing")
	}
	if out, err := e.runErr("revert", first.Identifier, "-before", "op:"+strconv.Itoa(writes[0].seq)); err == nil || !strings.Contains(out, api.CodeHistoryOff) {
		t.Fatalf("revert before an op of a pruned run: %v %s", err, out)
	}
}
