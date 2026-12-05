package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestTaskMessageEndsWithReference checks that every task message carries
// the CX reference, so a task that asks for a new program says what a CX
// program is.
func TestTaskMessageEndsWithReference(t *testing.T) {
	c := config{root: ".."}
	reference, err := os.ReadFile(filepath.Join("..", "codingbench-cx", taskReference))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir("../codingbench-cx")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		name, found := strings.CutSuffix(e.Name(), ".prompt.txt")
		if !found {
			continue
		}
		message, err := taskUserRequestText(&c, name, "femtoclaw")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(message, strings.TrimSpace(string(reference))) {
			t.Errorf("%s: the message does not end with the CX reference", name)
		}
		if !strings.Contains(message, `"package main" with a "func main()"`) {
			t.Errorf("%s: the message does not say a program is package main with func main", name)
		}
	}
}

// TestTapeInboundMessage checks that a replay takes the message, newlines
// and tabs included, from the tape.
func TestTapeInboundMessage(t *testing.T) {
	tape := "clock\t1\ninbound\ttelegram\t1\tCreate a.cx\\n\\nCX reference\\tend\nnet-request\turl\t{}\n"
	message, found := tapeUserRequestText([]byte(tape))
	if !found || message != "Create a.cx\n\nCX reference\tend" {
		t.Fatalf("got %q %v", message, found)
	}
	if _, found := tapeUserRequestText([]byte("clock\t1\n")); found {
		t.Fatal("found a message on a tape without one")
	}
}

// fakeCX writes a shell script that stands in for cx.
func fakeCX(t *testing.T, body string) *config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cx")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return &config{cx: path}
}

// TestCxProgramRunLimits checks that a program an agent wrote runs with
// files only, gets its arguments as ++VALUE, and is stopped when it runs
// too long.
func TestCxProgramRunLimits(t *testing.T) {
	c := fakeCX(t, `echo "$@"`)
	stdout, _, exit, err := cxProgramRun(c, t.TempDir(), []string{"main.cx", "lib.cx"}, []string{"5", "x y"})
	if err != nil || exit != 0 {
		t.Fatalf("exit %d: %v", exit, err)
	}
	if stdout != "--enable=file main.cx lib.cx ++5 ++x y\n" {
		t.Fatalf("cx got %q", stdout)
	}
	c = fakeCX(t, "echo 'error: main.cx:1:1 no package clause' >&2; exit 1")
	_, stderr, exit, err := cxProgramRun(c, t.TempDir(), []string{"main.cx"}, nil)
	if err == nil || exit != 1 || !strings.Contains(stderr, "no package clause") {
		t.Fatalf("exit %d, stderr %q: %v", exit, stderr, err)
	}
	saved := cxProgramTimeout
	defer func() { cxProgramTimeout = saved }()
	cxProgramTimeout = 200 * time.Millisecond
	c = fakeCX(t, "exec sleep 30")
	start := time.Now()
	_, _, _, err = cxProgramRun(c, t.TempDir(), []string{"main.cx"}, nil)
	if err == nil || !strings.Contains(err.Error(), "ran longer") || time.Since(start) > 5*time.Second {
		t.Fatalf("a program that does not stop: %v after %s", err, time.Since(start))
	}
}

// TestTapeFileWritesApply checks that the files of a port's run are
// rebuilt from the writes on its tape that succeeded.
func TestTapeFileWritesApply(t *testing.T) {
	spiffs := filepath.Join(t.TempDir(), "spiffs")
	tape := strings.Join([]string{
		"file-write\t/spiffs/a.cx\tfirst\tok",
		"file-write\t/spiffs/sub/b.cx\tline\\none\\n\tok",
		"file-write\t/spiffs/a.cx\tsecond\tok",
		"file-write\t/spiffs/c.cx\tnever\tfailed",
		"file-write\t/spiffs/sessions/tg_1.jsonl\t{}\tok",
		"file-read\t/spiffs/a.cx\tfound\tsecond",
	}, "\n")
	if err := tapeFileWritesApply([]byte(tape), spiffs); err != nil {
		t.Fatal(err)
	}
	have, err := filesBelow(spiffs)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(have, ",") != "a.cx,sub/b.cx" {
		t.Fatalf("files %v", have)
	}
	for name, want := range map[string]string{"a.cx": "second", "sub/b.cx": "line\none\n"} {
		if data, _ := os.ReadFile(filepath.Join(spiffs, name)); string(data) != want {
			t.Errorf("%s holds %q, want %q", name, data, want)
		}
	}
	if err := tapeFileWritesApply([]byte("file-write\t/spiffs/../x\tx\tok"), spiffs); err == nil {
		t.Error("a write outside /spiffs was applied")
	}
}

// TestRejudgeRowKeepsOtherCells checks that a new verdict replaces only the
// solved and note cells of a results row, also when the old note holds a |.
func TestRejudgeRowKeepsOtherCells(t *testing.T) {
	row := "| write-program-a | easy | write-program | no | pi | 2 | no | 3 | 2 | 10 | 20 | 5 | 6 | 0.000 | 0.000 | 1.0 | 2.0 | 3.4 s | not solved: cx a.cx printed ' 1 |   1', want '1' |"
	m := rejudgeRow.FindStringSubmatch(row)
	if m == nil {
		t.Fatal("the row does not match")
	}
	if m[2] != "write-program-a" || m[3] != "pi" || m[4] != "2" || m[5] != "no" {
		t.Fatalf("cells %q", m[2:6])
	}
	got := m[1] + "yes" + m[6] + "" + " |"
	want := "| write-program-a | easy | write-program | no | pi | 2 | yes | 3 | 2 | 10 | 20 | 5 | 6 | 0.000 | 0.000 | 1.0 | 2.0 | 3.4 s |  |"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

// TestCxProgramOutputIsCapped checks that a program that prints without
// end is stopped at cxProgramOutputLimit, long before cxProgramTimeout,
// and fails its check, instead of the judge holding gigabytes.
func TestCxProgramOutputIsCapped(t *testing.T) {
	c := fakeCX(t, "exec yes printed")
	start := time.Now()
	stdout, _, _, err := cxProgramRun(c, t.TempDir(), []string{"main.cx"}, nil)
	if err == nil || !strings.Contains(err.Error(), "printed more than") {
		t.Fatalf("a program that prints without end: %v", err)
	}
	if len(stdout) != cxProgramOutputLimit || time.Since(start) > 10*time.Second {
		t.Fatalf("kept %d bytes after %s", len(stdout), time.Since(start))
	}
	c = fakeCX(t, "exec yes printed >&2")
	if _, stderr, _, err := cxProgramRun(c, t.TempDir(), []string{"main.cx"}, nil); err == nil || len(stderr) != cxProgramOutputLimit {
		t.Fatalf("standard error: %d bytes, %v", len(stderr), err)
	}
	c = realCX(t)
	spiffs := t.TempDir()
	filesWrite(t, spiffs, map[string]string{"loop.cx": "package main\n\nimport \"sys/string\"\n\nfunc main() {\n\tfor true {\n\t\tstring.PrintLine(\"printed\")\n\t}\n}\n"})
	if err := outputCheck(c, spiffs, []string{"loop.cx"}, "printed"); err == nil || !strings.Contains(err.Error(), "printed more than") {
		t.Fatalf("the judge on a CX program that prints without end: %v", err)
	}
	if got := codeToolRunCxOutput(c, spiffs, []byte(`{"files":["/spiffs/loop.cx"]}`)); !strings.Contains(got, "printed more than") || len(got) > codeToolOutputLimit+100 {
		t.Fatalf("run_cx on a CX program that prints without end: %d bytes", len(got))
	}
}
