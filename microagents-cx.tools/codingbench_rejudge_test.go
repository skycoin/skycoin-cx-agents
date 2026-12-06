package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeCX writes a shell script that stands in for cx.
func fakeCX(t *testing.T, body string) *config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cx")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return &config{cx: path}
}

// TestIntegrationCxProgramRunLimits checks that a program an agent wrote runs with
// files only, gets its arguments as ++VALUE, and is stopped when it runs
// too long.
func TestIntegrationCxProgramRunLimits(t *testing.T) {
	c := fakeCX(t, `echo "$@"`)
	stdout, _, exit, err := cxProgramRun(c, t.TempDir(), []string{"main.cx", "lib.cx"}, []string{"5", "x y"})
	if err != nil || exit != 0 {
		t.Fatalf("exit %d: %v", exit, err)
	}
	if stdout != "--enable=file ./main.cx ./lib.cx ++5 ++x y\n" {
		t.Fatalf("cx got %q", stdout)
	}
	c = fakeCX(t, "echo 'error: main.cx:1:1 no package clause' >&2; exit 1")
	_, stderr, exit, err := cxProgramRun(c, t.TempDir(), []string{"main.cx"}, nil)
	if err == nil || exit != 1 || !strings.Contains(stderr, "no package clause") {
		t.Fatalf("exit %d, stderr %q: %v", exit, stderr, err)
	}
	saved := cxProgramTimeoutMilliseconds
	defer func() { cxProgramTimeoutMilliseconds = saved }()
	cxProgramTimeoutMilliseconds = 200
	c = fakeCX(t, "exec sleep 30")
	start := time.Now()
	_, _, _, err = cxProgramRun(c, t.TempDir(), []string{"main.cx"}, nil)
	if err == nil || !strings.Contains(err.Error(), "ran longer") || time.Since(start) > 5*time.Second {
		t.Fatalf("a program that does not stop: %v after %s", err, time.Since(start))
	}
}

// TestIntegrationCxProgramOutputIsCapped checks that a program that prints without
// end is stopped at cxProgramOutputLimit, long before cxProgramTimeoutMilliseconds,
// and fails its check, instead of the judge holding gigabytes.
func TestIntegrationCxProgramOutputIsCapped(t *testing.T) {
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
