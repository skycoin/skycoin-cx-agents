package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTaskMetaOfEveryTask reads the meta.txt of every committed task and
// checks that each tier and category has a task.
func TestTaskMetaOfEveryTask(t *testing.T) {
	c := config{root: ".."}
	entries, err := os.ReadDir("../codingbench-cx")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, e := range entries {
		name, found := strings.CutSuffix(e.Name(), ".prompt.txt")
		if !found {
			continue
		}
		meta, err := c.taskMetaRead(name)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(name, meta.category+"-") {
			t.Errorf("%s: the name does not start with its category %s", name, meta.category)
		}
		seen[meta.tier]++
		seen[meta.category]++
		seen[meta.category+"/"+meta.tier]++
	}
	for _, category := range taskCategories {
		for _, tier := range taskTiers {
			if seen[category+"/"+tier] == 0 {
				t.Errorf("no %s task in %s", tier, category)
			}
		}
	}
}

// TestChecksOnFiles runs the checks that need no cx on a tree made here.
func TestChecksOnFiles(t *testing.T) {
	root := t.TempDir()
	tasks := filepath.Join(root, "codingbench-cx")
	tree := filepath.Join(root, "tree")
	for path, text := range map[string]string{
		filepath.Join(tasks, "demo.spiffs+keep.txt"): "start\n",
		filepath.Join(tree, "keep.txt"):              "start\n",
		filepath.Join(tree, "lib", "a.cx"):           "func a\n",
		filepath.Join(tree, "lib", "b.cx"):           "func b\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c := config{root: root}
	for _, tc := range []struct {
		checks string
		passes bool
	}{
		{"contains\tlib/a.cx\tfunc a", true},
		{"contains\tlib/a.cx\tfunc b", false},
		{"lacks\tlib/a.cx\tfunc b", true},
		{"lacks\tmissing.cx\tanything", true},
		{"equals\tkeep.txt\tstart\\n", true},
		{"equals\tkeep.txt\tstar", false},
		{"unchanged\tkeep.txt\t", true},
		{"unchanged\tlib/a.cx\t", false},
		{"files\tlib\ta.cx\\nb.cx", true},
		{"files\tlib\ta.cx", false},
		{"files\t.\tkeep.txt\\nlib/a.cx\\nlib/b.cx", true},
	} {
		if err := os.WriteFile(filepath.Join(tasks, "demo.check.txt"), []byte(tc.checks+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		err := checksRun(&c, "demo", tree, "", false)
		if (err == nil) != tc.passes {
			t.Errorf("%q: passes %v, want %v (%v)", tc.checks, err == nil, tc.passes, err)
		}
	}
}

// TestSummaryCountsPassesOfRepeats checks that a task counts as solved when
// at least passes of its runs solved it, and that skipped tasks are left out.
func TestSummaryCountsPassesOfRepeats(t *testing.T) {
	easy := task{taskName: "write-program-a", tier: "easy", category: "write-program"}
	hard := task{taskName: "fix-bug-b", tier: "hard", category: "fix-bug"}
	skipped := task{taskName: "fix-bug-c", tier: "easy", category: "fix-bug", skip: "needs a shell"}
	var results []taskRunResult
	for repeat, solved := range []string{"yes", "no", "yes"} {
		results = append(results, taskRunResult{task: easy, agent: "femtoclaw", repeat: repeat + 1, solved: solved})
	}
	for repeat, solved := range []string{"yes", "no", "no"} {
		results = append(results, taskRunResult{task: hard, agent: "femtoclaw", repeat: repeat + 1, solved: solved})
	}
	results = append(results, taskRunResult{task: skipped, agent: "femtoclaw", repeat: 1, solved: "skip"})
	for _, tc := range []struct {
		passes int
		want   string
	}{
		{1, "summary femtoclaw: solved 2 of 2 tasks; easy 1 of 1, medium 0 of 0, hard 1 of 1;"},
		{2, "summary femtoclaw: solved 1 of 2 tasks; easy 1 of 1, medium 0 of 0, hard 0 of 1;"},
		{3, "summary femtoclaw: solved 0 of 2 tasks; easy 0 of 1, medium 0 of 0, hard 0 of 1;"},
	} {
		text := renderSummary(results, tc.passes, 3)
		if !strings.Contains(text, tc.want) {
			t.Errorf("passes %d: summary lacks %q:\n%s", tc.passes, tc.want, text)
		}
		if !strings.Contains(text, "1 task(s) skipped") {
			t.Errorf("passes %d: summary does not count the skipped task:\n%s", tc.passes, text)
		}
	}
}

// TestRunsFolderDefault checks that a run is read from codingbench-cx.test
// when its files are there and from -results otherwise, and that record
// writes scripted runs to the first and live runs to the second.
func TestRunsFolderDefault(t *testing.T) {
	root := t.TempDir()
	stubs := filepath.Join(root, "codingbench-cx.test")
	if err := os.MkdirAll(stubs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stubs, "scripted-stub.results.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	results := filepath.Join(root, "codingbench-cx.results")
	c := config{root: root}
	for _, tc := range []struct {
		record   bool
		scripted bool
		names    []string
		want     string
	}{
		{false, false, []string{"scripted-stub"}, stubs},
		{false, false, []string{"haiku-5-5"}, results},
		{false, false, []string{"new-compare", "scripted-stub"}, stubs},
		{true, true, nil, stubs},
		{true, false, nil, results},
	} {
		c.scripted = tc.scripted
		if got := c.runsFolderDefault(tc.record, tc.names...); got != tc.want {
			t.Errorf("record=%v scripted=%v %v: got %s, want %s", tc.record, tc.scripted, tc.names, got, tc.want)
		}
	}
	c.results = filepath.Join(root, "elsewhere")
	if got := c.runsFolderDefault(true); got != c.results {
		t.Errorf("-results: got %s, want %s", got, c.results)
	}
}
