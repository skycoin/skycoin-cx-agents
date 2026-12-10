package filelogjournal

import (
	"errors"
	"strings"
	"testing"
)

func filelogTestLinesJoin(lines []FilelogTextLineText) string {
	var joined strings.Builder
	for _, line := range lines {
		joined.WriteString(string(line))
	}
	return joined.String()
}

func TestFilelogTextDeltaHunksRoundTrip(t *testing.T) {
	cases := [][2]string{
		{"", ""},
		{"", "a\nb\n"},
		{"a\nb\n", ""},
		{"a\nb\nc\n", "a\nB\nc\n"},
		{"a", "a\n"},
		{"a\nb", "a\nb\nc"},
		{"1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n", "0\n1\n2\n3\nfour\n5\n6\n7\n9\n10\n11\n"},
		{"x\nx\nx\n", "x\ny\nx\nx\ny\n"},
	}
	for _, texts := range cases {
		before, after := texts[0], texts[1]
		hunks := FilelogTextDeltaHunksCompute([]byte(before), []byte(after))
		forward, err := FilelogTextDeltaHunksApply(FilelogTextLinesSplit([]byte(before)), hunks)
		if err != nil || filelogTestLinesJoin(forward) != after {
			t.Fatalf("%q -> %q: forward gave %q, %v", before, after, filelogTestLinesJoin(forward), err)
		}
		backward, err := FilelogTextDeltaHunksApply(forward, FilelogTextDeltaHunksInvert(hunks))
		if err != nil || filelogTestLinesJoin(backward) != before {
			t.Fatalf("%q -> %q: backward gave %q, %v", before, after, filelogTestLinesJoin(backward), err)
		}
	}
}

func TestFilelogTextDeltaConflict(t *testing.T) {
	driver := filelogTestDriver(t)
	hunks := FilelogTextDeltaHunksCompute([]byte("alpha\nbeta\n"), []byte("alpha\nBETA\n"))
	operation := FilelogOperation{Kind: FilelogOperationKindFileTextDeltaApply, FileTextDeltaApply: FilelogOperationFileTextDeltaApply{PathText: "/src/lib/a.txt", Hunks: hunks}}
	edited := FilelogOperation{Kind: FilelogOperationKindFileBytesInsert, FileBytesInsert: FilelogOperationFileBytesInsert{PathText: "/src/lib/a.txt", OffsetIndex: 6, Bytes: []byte("changed ")}}
	if _, err := driver.OperationApply(edited); err != nil {
		t.Fatal(err)
	}
	before := driver.StateHashBytes()
	if _, err := driver.OperationApply(operation); !errors.Is(err, FilelogOperationConflictError) {
		t.Fatalf("want a conflict on a changed removed line, got %v", err)
	}
	if driver.StateHashBytes() != before {
		t.Fatal("the conflicting delta changed the file")
	}
	moved := operation
	moved.FileTextDeltaApply.Hunks = []FilelogTextDeltaHunk{{OldLineIndex: 0, NewLineIndex: 0, RemovedLines: []FilelogTextLineText{"beta\n"}, AddedLines: []FilelogTextLineText{"BETA\n"}}}
	if _, err := filelogTestDriver(t).OperationApply(moved); !errors.Is(err, FilelogOperationConflictError) {
		t.Fatalf("want a conflict on a hunk at the wrong line, got %v", err)
	}
}
