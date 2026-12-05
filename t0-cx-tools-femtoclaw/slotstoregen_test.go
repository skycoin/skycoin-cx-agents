package main

import "testing"

// TestFunctionalGeneratedFilesCurrent fails when a generated file of t0-femtoclaw-cx was
// edited by hand or the table changed without go run ./t0-cx-tools-femtoclaw.
func TestFunctionalGeneratedFilesCurrent(t *testing.T) {
	stale, err := generatedFilesStale("../t0-femtoclaw-cx")
	if err != nil {
		t.Fatal(err)
	}
	for _, fileName := range stale {
		t.Errorf("%s differs from the table, run go run ./t0-cx-tools-femtoclaw", fileName)
	}
}
