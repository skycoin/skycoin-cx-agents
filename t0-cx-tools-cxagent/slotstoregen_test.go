package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestFunctionalGeneratedFilesCurrent fails when a generated file of t0-cx-agent-cx was
// edited by hand or the table changed without go run ./t0-cx-tools-cxagent.
func TestFunctionalGeneratedFilesCurrent(t *testing.T) {
	stale, err := generatedFilesStale("../t0-cx-agent-cx")
	if err != nil {
		t.Fatal(err)
	}
	for _, fileName := range stale {
		t.Errorf("%s differs from the table, run go run ./t0-cx-tools-cxagent", fileName)
	}
}

// TestFunctionalGeneratedOperationsCalled fails when the table lists an operation of a
// manager that no hand written file of t0-cx-agent-cx or of its TUI build
// calls, so the generator writes only the operations the agent uses.
func TestFunctionalGeneratedOperationsCalled(t *testing.T) {
	var sources strings.Builder
	for _, pattern := range []string{"../t0-cx-agent-cx/*.cx", "../t0-cxtui-cx.cx-agent/*.cx"} {
		paths, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range paths {
			source, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(source), generatedNote) {
				sources.Write(source)
			}
		}
	}
	for _, kind := range slotStoreKinds {
		for _, operation := range kind.Operations {
			if !strings.Contains(sources.String(), "."+kind.TypePrefix+operation+"(") {
				t.Errorf("%s%s is in the table, but nothing calls it", kind.TypePrefix, operation)
			}
		}
	}
}
