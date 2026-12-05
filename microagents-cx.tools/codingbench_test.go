package main

import (
	"os"
	"strings"
	"testing"
)

// TestFunctionalTaskMetaOfEveryTask reads the meta.txt of every committed task and
// checks that each tier and category has a task.
func TestFunctionalTaskMetaOfEveryTask(t *testing.T) {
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
