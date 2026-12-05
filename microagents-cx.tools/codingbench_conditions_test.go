package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestConditionsNeedOneLabelPerRun checks the arguments of -mode conditions.
func TestConditionsNeedOneLabelPerRun(t *testing.T) {
	for _, tc := range []struct {
		runs   []string
		labels string
	}{
		{[]string{"a"}, "one"},
		{[]string{"a", "b"}, "one"},
		{[]string{"a", "b", "c", "d", "e", "f"}, "1|2|3|4|5|6"},
	} {
		c := &config{run: "name", compareRuns: tc.runs, runs: t.TempDir()}
		if err := compareConditions(c, tc.labels); err == nil || !strings.Contains(err.Error(), "-labels one label per run") {
			t.Errorf("%v %q: got %v", tc.runs, tc.labels, err)
		}
	}
	if conditionMean(nil) != 0 || conditionMean([]float64{1, 2, 6}) != 3 {
		t.Error("conditionMean")
	}
}

// TestConditionErrorTypes checks the error type table and the failed runs
// with their notes, a note that holds a newline included.
func TestConditionErrorTypes(t *testing.T) {
	root := t.TempDir()
	filesWrite(t, root, map[string]string{
		"codingbench-cx/fix-bug-x.meta.txt":     "tier\teasy\ncategory\tfix-bug\nnetwork\tno\nerror\tconst-not-supported\n",
		"codingbench-cx/fix-bug-plain.meta.txt": "tier\teasy\ncategory\tfix-bug\nnetwork\tno\n",
		"codingbench-cx.test/small.results.md":  "# Coding benchmark run\n\n| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n| fix-bug-x | easy | fix-bug | no | pi | 2 | no | 3 | 2 | 10 | 20 | 5 | 6 | 0.000 | 0.000 | 1.0 | 2.0 | 3.4 s | not solved: cx a.cx printed 'one\ntwo', want 'one' |\n| fix-bug-x | easy | fix-bug | no | pi | 1 | yes | 3 | 2 | 10 | 20 | 5 | 6 | 0.000 | 0.000 | 1.0 | 2.0 | 3.4 s |  |\n",
		"codingbench-cx.test/large.results.md":  "| fix-bug-x | easy | fix-bug | no | pi | 1 | yes | 3 | 2 | 10 | 20 | 5 | 6 | 0.000 | 0.000 | 1.0 | 2.0 | 3.4 s |  |\n",
	})
	c := &config{root: root, runs: filepath.Join(root, "codingbench-cx.test")}
	x := task{taskName: "fix-bug-x"}
	conditions := []conditionRun{
		{label: "small", run: compareRun{runName: "small"}, runs: map[string]map[string][]agentRun{"pi": {"fix-bug-x": {{task: x, solved: false}, {task: x, solved: true}}}}},
		{label: "large", run: compareRun{runName: "large"}, runs: map[string]map[string][]agentRun{"pi": {"fix-bug-x": {{task: x, solved: true}, {task: x, solved: true}}}}},
	}
	var md strings.Builder
	if err := conditionErrorTypesWrite(c, &md, conditions, []string{"pi"}, []string{"fix-bug-plain", "fix-bug-x"}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"| const-not-supported | fix-bug-x | pi 1 of 2 | none |",
		"| small | pi | fix-bug-x | 2 | not solved: cx a.cx printed 'one / two', want 'one' |",
	} {
		if !strings.Contains(md.String(), want) {
			t.Errorf("lacks %q:\n%s", want, md.String())
		}
	}
	if strings.Contains(md.String(), "fix-bug-plain") || strings.Contains(md.String(), "| large | pi") {
		t.Errorf("a task without an error type or a solved run is listed:\n%s", md.String())
	}
	if got := conditionNoteCut("abcdef", 3); got != "abc ..." {
		t.Errorf("conditionNoteCut: %q", got)
	}
}

// TestConditionPassesText checks the solved rule of runs with equal and
// with different passes.
func TestConditionPassesText(t *testing.T) {
	two := conditionRun{label: "a", run: compareRun{passes: 2}}
	one := conditionRun{label: "b", run: compareRun{passes: 1}}
	if got := conditionPassesText([]conditionRun{two, two}); got != "2 of its runs solved it" {
		t.Errorf("equal passes: %q", got)
	}
	if got := conditionPassesText([]conditionRun{two, one}); !strings.Contains(got, "2 for a, 1 for b") {
		t.Errorf("different passes: %q", got)
	}
}
