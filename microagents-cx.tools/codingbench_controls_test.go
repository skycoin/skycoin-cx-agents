package main

import (
	"os"
	"strings"
	"testing"
)

// TestIntegrationTaskReferencesAndNegativeControls judges every task three ways with
// real cx: its starting files and its negative control must fail, and its
// reference solution must pass. A task made for an error type must have a
// negative control. CODINGBENCH_CX=microagents-cx.tools/cx-wasm.sh with
// CX_WASM set runs the same on cx.wasm.
func TestIntegrationTaskReferencesAndNegativeControls(t *testing.T) {
	c := realCX(t)
	entries, err := os.ReadDir("../codingbench-cx")
	if err != nil {
		t.Fatal(err)
	}
	controls := 0
	for _, e := range entries {
		name, found := strings.CutSuffix(e.Name(), ".prompt.txt")
		if !found {
			continue
		}
		meta, err := c.taskMetaRead(name)
		if err != nil {
			t.Fatal(err)
		}
		if problem := startingFilesCheck(c, name); problem != "" {
			t.Errorf("%s: %s", name, problem)
		}
		if solved, note, err := solutionJudge(c, name, "solution.json"); err != nil || solved != "yes" {
			t.Errorf("%s: the reference solution: %s %s %v", name, solved, note, err)
		}
		if _, err := os.Stat(c.taskFile(name, "wrong.json")); err != nil {
			if meta.errorType != "" {
				t.Errorf("%s: made for %s, but has no wrong.json", name, meta.errorType)
			}
			continue
		}
		controls++
		if solved, note, err := solutionJudge(c, name, "wrong.json"); err != nil || solved != "no" {
			t.Errorf("%s: the negative control: %s %s %v", name, solved, note, err)
		} else {
			t.Logf("%s: the negative control fails: %s", name, note)
		}
	}
	if controls == 0 {
		t.Fatal("no task has a negative control")
	}
}
