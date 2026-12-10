package filelogun

import (
	"errors"
	"testing"

	filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"
	filelogre "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-re"
)

// fileLogTestDriver returns a small source tree used by the inverse tests.
func fileLogTestDriver(t testing.TB) *filelogdriver.FileLogDriver {
	t.Helper()
	driver, err := filelogdriver.FileLogDriverCreate(filelogdriver.FileLogFileTree{Entries: map[filelogdriver.FileLogPathText]filelogdriver.FileLogFileTreeEntry{
		"/":              {Directory: true, PermissionCode: 0o755},
		"/empty.txt":     {PermissionCode: 0o600},
		"/log.bin":       {PermissionCode: 0o644, Bytes: []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}},
		"/src":           {Directory: true, PermissionCode: 0o755},
		"/src/lib":       {Directory: true, PermissionCode: 0o700},
		"/src/lib/a.txt": {PermissionCode: 0o644, Bytes: []byte("alpha\nbeta\n")},
		"/src/main.go":   {PermissionCode: 0o644, Bytes: []byte("package main\n\nfunc main() {\n\tprintln(1)\n}\n")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return driver
}

func TestFileLogUnOperationInverseRestores(t *testing.T) {
	mainBefore := []byte("package main\n\nfunc main() {\n\tprintln(1)\n}\n")
	mainAfter := []byte("package main\n\nimport \"os\"\n\nfunc main() {\n\tos.Exit(2)\n}\n")
	cases := []struct {
		testName  string
		operation filelogre.FileLogReOperation
	}{
		{"FileCreate", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileCreate, FileCreate: filelogre.FileLogReOperationFileCreate{PathText: "/src/new.txt", CreatedFile: filelogdriver.FileLogFileSnapshot{Bytes: []byte("new\n"), PermissionCode: 0o640}}}},
		{"FileMove", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileMove, FileMove: filelogre.FileLogReOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/main.go"}}},
		{"FileMoveOverwrite", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileMove, FileMove: filelogre.FileLogReOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt"}}},
		{"FileTextDeltaApply", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileTextDeltaApply, FileTextDeltaApply: filelogre.FileLogReOperationFileTextDeltaApply{PathText: "/src/main.go", Hunks: filelogre.FileLogTextDeltaHunksCompute(mainBefore, mainAfter)}}},
		{"FileTextDeltaApplyEmptyFile", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileTextDeltaApply, FileTextDeltaApply: filelogre.FileLogReOperationFileTextDeltaApply{PathText: "/empty.txt", Hunks: filelogre.FileLogTextDeltaHunksCompute(nil, []byte("one\ntwo"))}}},
		{"FileBytesAppend", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileBytesAppend, FileBytesAppend: filelogre.FileLogReOperationFileBytesAppend{PathText: "/log.bin", Bytes: []byte{0xff, 0xfe}}}},
		{"FileBytesInsert", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileBytesInsert, FileBytesInsert: filelogre.FileLogReOperationFileBytesInsert{PathText: "/log.bin", OffsetIndex: 4, Bytes: []byte{0xaa, 0xbb, 0xcc}}}},
		{"FileBytesInsertEnd", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileBytesInsert, FileBytesInsert: filelogre.FileLogReOperationFileBytesInsert{PathText: "/log.bin", OffsetIndex: 10, Bytes: []byte{0xaa}}}},
		{"FileBytesRemove", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileBytesRemove, FileBytesRemove: filelogre.FileLogReOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 2, RemovedByteCount: 5}}},
		{"FileRemove", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileRemove, FileRemove: filelogre.FileLogReOperationFileRemove{PathText: "/src/main.go"}}},
		{"FileRemoveEmpty", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileRemove, FileRemove: filelogre.FileLogReOperationFileRemove{PathText: "/empty.txt"}}},
		{"DirectoryCreate", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindDirectoryCreate, DirectoryCreate: filelogre.FileLogReOperationDirectoryCreate{PathText: "/docs", CreatedDirectory: filelogdriver.FileLogDirectorySnapshot{PermissionCode: 0o750}}}},
		{"DirectoryCreateTree", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindDirectoryCreate, DirectoryCreate: filelogre.FileLogReOperationDirectoryCreate{PathText: "/src/lib/deep", CreatedDirectory: filelogdriver.FileLogDirectorySnapshot{PermissionCode: 0o755, Entries: []filelogdriver.FileLogDirectoryEntry{
			{RelativePathText: "x", Directory: true, PermissionCode: 0o755},
			{RelativePathText: "x/y.txt", PermissionCode: 0o600, Bytes: []byte("y")},
		}}}}},
		{"DirectoryRemove", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindDirectoryRemove, DirectoryRemove: filelogre.FileLogReOperationDirectoryRemove{PathText: "/src"}}},
		{"FileModeSet", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileModeSet, FileModeSet: filelogre.FileLogReOperationFileModeSet{PathText: "/src/main.go", PermissionCode: 0o755}}},
		{"FileModeSetRoot", filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileModeSet, FileModeSet: filelogre.FileLogReOperationFileModeSet{PathText: "/", PermissionCode: 0o700}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.testName, func(t *testing.T) {
			driver := fileLogTestDriver(t)
			before := driver.FileTreeHashBytes()
			pair, err := FileLogUnOperationPairCapture(driver, testCase.operation)
			if err != nil {
				t.Fatal(err)
			}
			if driver.FileTreeHashBytes() != before {
				t.Fatal("the capture changed the driver")
			}
			if _, err := FileLogUnOperationApply(driver, pair.Redo); err != nil {
				t.Fatal("captured operation:", err)
			}
			after := driver.FileTreeHashBytes()
			if after == before {
				t.Fatal("the operation changed nothing")
			}
			undoPair, err := FileLogUnOperationApply(driver, pair.Undo)
			if err != nil {
				t.Fatal("inverse:", err)
			}
			if driver.FileTreeHashBytes() != before {
				t.Fatal("the inverse did not restore the prior state")
			}
			if testCase.operation.Kind != filelogre.FileLogReOperationKindFileBytesAppend && !fileLogUnOperationsEqual(undoPair.Undo, pair.Redo) {
				t.Fatal("the inverse of the inverse is not the captured operation")
			}
			if _, err := FileLogUnOperationApply(driver, undoPair.Undo); err != nil {
				t.Fatal("inverse of the inverse:", err)
			}
			if driver.FileTreeHashBytes() != after {
				t.Fatal("the inverse of the inverse did not restore the later state")
			}
			if _, err := FileLogUnOperationApply(driver, pair.Undo); err != nil {
				t.Fatal("inverse again:", err)
			}
			if _, err := FileLogUnOperationApply(driver, pair.Redo); err != nil {
				t.Fatal("redo:", err)
			}
			if driver.FileTreeHashBytes() != after {
				t.Fatal("applying the captured operation again did not give the same state")
			}
		})
	}
}

func TestFileLogUnOperationApplyMoveOverwriteGiven(t *testing.T) {
	driver := fileLogTestDriver(t)
	overwritten := filelogdriver.FileLogFileSnapshot{Bytes: []byte("alpha\nbeta\n"), PermissionCode: 0o644}
	move := FileLogUnOperation{Kind: FileLogUnOperationKindFileMove, FileMove: FileLogUnOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt", TargetOverwrittenFile: &overwritten}}
	before := driver.FileTreeHashBytes()
	pair, err := FileLogUnOperationApply(driver, move)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := FileLogUnOperationApply(driver, pair.Undo); err != nil || driver.FileTreeHashBytes() != before {
		t.Fatalf("the undo of a move with its overwritten file given: %v", err)
	}
}

func TestFileLogUnOperationApplyConflictChangesNothing(t *testing.T) {
	wrongFile := filelogdriver.FileLogFileSnapshot{Bytes: []byte("other"), PermissionCode: 0o644}
	cases := []struct {
		testName  string
		operation FileLogUnOperation
	}{
		{"FileCreateExists", FileLogUnOperation{Kind: FileLogUnOperationKindFileCreate, FileCreate: FileLogUnOperationFileCreate{PathText: "/src/main.go"}}},
		{"FileMoveWrongOverwritten", FileLogUnOperation{Kind: FileLogUnOperationKindFileMove, FileMove: FileLogUnOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt", TargetOverwrittenFile: &wrongFile}}},
		{"FileMoveOverwrittenMissing", FileLogUnOperation{Kind: FileLogUnOperationKindFileMove, FileMove: FileLogUnOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/b.txt", TargetOverwrittenFile: &wrongFile}}},
		{"FileMoveOntoDirectory", FileLogUnOperation{Kind: FileLogUnOperationKindFileMove, FileMove: FileLogUnOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib"}}},
		{"FileBytesRemoveWrongBytes", FileLogUnOperation{Kind: FileLogUnOperationKindFileBytesRemove, FileBytesRemove: FileLogUnOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 0, RemovedBytes: []byte{9, 9}}}},
		{"FileBytesRemovePastEnd", FileLogUnOperation{Kind: FileLogUnOperationKindFileBytesRemove, FileBytesRemove: FileLogUnOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 8, RemovedBytes: []byte{8, 9, 0, 0, 0}}}},
		{"FileRemoveWrongFile", FileLogUnOperation{Kind: FileLogUnOperationKindFileRemove, FileRemove: FileLogUnOperationFileRemove{PathText: "/src/main.go", RemovedFile: wrongFile}}},
		{"DirectoryRemoveWrongTree", FileLogUnOperation{Kind: FileLogUnOperationKindDirectoryRemove, DirectoryRemove: FileLogUnOperationDirectoryRemove{PathText: "/src/lib", RemovedDirectory: filelogdriver.FileLogDirectorySnapshot{PermissionCode: 0o700}}}},
		{"FileModeSetWrongPrevious", FileLogUnOperation{Kind: FileLogUnOperationKindFileModeSet, FileModeSet: FileLogUnOperationFileModeSet{PathText: "/src/main.go", PermissionCode: 0o700, PreviousPermissionCode: 0o600}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.testName, func(t *testing.T) {
			driver := fileLogTestDriver(t)
			before := driver.FileTreeHashBytes()
			if _, err := FileLogUnOperationApply(driver, testCase.operation); !errors.Is(err, filelogdriver.FileLogOperationConflictError) {
				t.Fatalf("want a conflict, got %v", err)
			}
			if driver.FileTreeHashBytes() != before {
				t.Fatal("a conflicting operation changed the driver")
			}
		})
	}
}

func TestFileLogUnOperationPairSequenceAppendInvalid(t *testing.T) {
	cases := []filelogre.FileLogReOperation{
		{},
		{Kind: filelogre.FileLogReOperationKindFileCreate, FileCreate: filelogre.FileLogReOperationFileCreate{PathText: "relative.txt"}},
		{Kind: filelogre.FileLogReOperationKindFileCreate, FileCreate: filelogre.FileLogReOperationFileCreate{PathText: "/src/../x"}},
		{Kind: filelogre.FileLogReOperationKindFileModeSet, FileModeSet: filelogre.FileLogReOperationFileModeSet{PathText: "/log.bin", PermissionCode: 0o10000}},
		{Kind: filelogre.FileLogReOperationKindDirectoryRemove, DirectoryRemove: filelogre.FileLogReOperationDirectoryRemove{PathText: "/"}},
		{Kind: filelogre.FileLogReOperationKindDirectoryCreate, DirectoryCreate: filelogre.FileLogReOperationDirectoryCreate{PathText: "/d", CreatedDirectory: filelogdriver.FileLogDirectorySnapshot{Entries: []filelogdriver.FileLogDirectoryEntry{{RelativePathText: "a/b"}}}}},
		{Kind: filelogre.FileLogReOperationKindFileBytesInsert, FileBytesInsert: filelogre.FileLogReOperationFileBytesInsert{PathText: "/log.bin", OffsetIndex: -1}},
	}
	for caseIndex, operation := range cases {
		driver := fileLogTestDriver(t)
		var unSequence FileLogUnOperationPairSequence
		if err := unSequence.OperationApplyAppend(driver, operation); !errors.Is(err, filelogdriver.FileLogOperationInvalidError) || len(unSequence.Pairs) != 0 {
			t.Errorf("case %d: want invalid, got %v", caseIndex, err)
		}
	}
}
