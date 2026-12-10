package filelog

import (
	"errors"
	"strings"
	"testing"
)

func fileLogTestLinesJoin(lines []FileLogTextLineText) string {
	var joined strings.Builder
	for _, line := range lines {
		joined.WriteString(string(line))
	}
	return joined.String()
}

func TestFileLogTextDeltaHunksRoundTrip(t *testing.T) {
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
		hunks := FileLogTextDeltaHunksCompute([]byte(before), []byte(after))
		forward, err := FileLogTextDeltaHunksApply(FileLogTextLinesSplit([]byte(before)), hunks)
		if err != nil || fileLogTestLinesJoin(forward) != after {
			t.Fatalf("%q -> %q: forward gave %q, %v", before, after, fileLogTestLinesJoin(forward), err)
		}
		backward, err := FileLogTextDeltaHunksApply(forward, FileLogTextDeltaHunksInvert(hunks))
		if err != nil || fileLogTestLinesJoin(backward) != before {
			t.Fatalf("%q -> %q: backward gave %q, %v", before, after, fileLogTestLinesJoin(backward), err)
		}
	}
}

func TestFileLogTextDeltaConflict(t *testing.T) {
	driver := fileLogTestDriver(t)
	hunks := FileLogTextDeltaHunksCompute([]byte("alpha\nbeta\n"), []byte("alpha\nBETA\n"))
	operation := FileLogOperation{Kind: FileLogOperationKindFileTextDeltaApply, FileTextDeltaApply: FileLogOperationFileTextDeltaApply{PathText: "/src/lib/a.txt", Hunks: hunks}}
	edited := FileLogOperation{Kind: FileLogOperationKindFileBytesInsert, FileBytesInsert: FileLogOperationFileBytesInsert{PathText: "/src/lib/a.txt", OffsetIndex: 6, Bytes: []byte("changed ")}}
	if _, err := driver.OperationApply(edited); err != nil {
		t.Fatal(err)
	}
	before := driver.FileTreeHashBytes()
	if _, err := driver.OperationApply(operation); !errors.Is(err, FileLogOperationConflictError) {
		t.Fatalf("want a conflict on a changed removed line, got %v", err)
	}
	if driver.FileTreeHashBytes() != before {
		t.Fatal("the conflicting delta changed the file")
	}
	moved := operation
	moved.FileTextDeltaApply.Hunks = []FileLogTextDeltaHunk{{OldLineIndex: 0, NewLineIndex: 0, RemovedLines: []FileLogTextLineText{"beta\n"}, AddedLines: []FileLogTextLineText{"BETA\n"}}}
	if _, err := fileLogTestDriver(t).OperationApply(moved); !errors.Is(err, FileLogOperationConflictError) {
		t.Fatalf("want a conflict on a hunk at the wrong line, got %v", err)
	}
}
