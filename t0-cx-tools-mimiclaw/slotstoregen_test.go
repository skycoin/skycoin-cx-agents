package main

import "testing"

// TestFunctionalGeneratedFilesCurrent fails when a generated file of t0-mimiclaw-cx was
// edited by hand or the table changed without go run ./t0-cx-tools-mimiclaw.
func TestFunctionalGeneratedFilesCurrent(t *testing.T) {
	stale, err := generatedFilesStale("../t0-mimiclaw-cx")
	if err != nil {
		t.Fatal(err)
	}
	for _, fileName := range stale {
		t.Errorf("%s differs from the table, run go run ./t0-cx-tools-mimiclaw", fileName)
	}
}
