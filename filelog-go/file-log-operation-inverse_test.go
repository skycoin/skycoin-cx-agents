package filelog

import (
	"errors"
	"testing"
)

// fileLogTestDriver returns a small source tree used by the inverse tests.
func fileLogTestDriver(t testing.TB) *FileLogDriver {
	t.Helper()
	driver, err := FileLogDriverCreate(FileLogFileTree{Entries: map[FileLogPathText]FileLogFileTreeEntry{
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

func TestFileLogOperationInverseRestores(t *testing.T) {
	removedTarget := FileLogFileSnapshot{Bytes: []byte("alpha\nbeta\n"), PermissionCode: 0o644}
	mainBefore := []byte("package main\n\nfunc main() {\n\tprintln(1)\n}\n")
	mainAfter := []byte("package main\n\nimport \"os\"\n\nfunc main() {\n\tos.Exit(2)\n}\n")
	cases := []struct {
		testName  string
		operation FileLogOperation
	}{
		{"FileCreate", FileLogOperation{Kind: FileLogOperationKindFileCreate, FileCreate: FileLogOperationFileCreate{PathText: "/src/new.txt", CreatedFile: FileLogFileSnapshot{Bytes: []byte("new\n"), PermissionCode: 0o640}}}},
		{"FileMove", FileLogOperation{Kind: FileLogOperationKindFileMove, FileMove: FileLogOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/main.go"}}},
		{"FileMoveOverwrite", FileLogOperation{Kind: FileLogOperationKindFileMove, FileMove: FileLogOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt"}}},
		{"FileMoveOverwriteCaptured", FileLogOperation{Kind: FileLogOperationKindFileMove, FileMove: FileLogOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt", TargetOverwrittenFile: &removedTarget}}},
		{"FileTextDeltaApply", FileLogOperation{Kind: FileLogOperationKindFileTextDeltaApply, FileTextDeltaApply: FileLogOperationFileTextDeltaApply{PathText: "/src/main.go", Hunks: FileLogTextDeltaHunksCompute(mainBefore, mainAfter)}}},
		{"FileTextDeltaApplyEmptyFile", FileLogOperation{Kind: FileLogOperationKindFileTextDeltaApply, FileTextDeltaApply: FileLogOperationFileTextDeltaApply{PathText: "/empty.txt", Hunks: FileLogTextDeltaHunksCompute(nil, []byte("one\ntwo"))}}},
		{"FileBytesAppend", FileLogOperation{Kind: FileLogOperationKindFileBytesAppend, FileBytesAppend: FileLogOperationFileBytesAppend{PathText: "/log.bin", Bytes: []byte{0xff, 0xfe}}}},
		{"FileBytesInsert", FileLogOperation{Kind: FileLogOperationKindFileBytesInsert, FileBytesInsert: FileLogOperationFileBytesInsert{PathText: "/log.bin", OffsetIndex: 4, Bytes: []byte{0xaa, 0xbb, 0xcc}}}},
		{"FileBytesInsertEnd", FileLogOperation{Kind: FileLogOperationKindFileBytesInsert, FileBytesInsert: FileLogOperationFileBytesInsert{PathText: "/log.bin", OffsetIndex: 10, Bytes: []byte{0xaa}}}},
		{"FileBytesRemove", FileLogOperation{Kind: FileLogOperationKindFileBytesRemove, FileBytesRemove: FileLogOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 2, RemovedByteCount: 5}}},
		{"FileRemove", FileLogOperation{Kind: FileLogOperationKindFileRemove, FileRemove: FileLogOperationFileRemove{PathText: "/src/main.go"}}},
		{"FileRemoveEmpty", FileLogOperation{Kind: FileLogOperationKindFileRemove, FileRemove: FileLogOperationFileRemove{PathText: "/empty.txt"}}},
		{"DirectoryCreate", FileLogOperation{Kind: FileLogOperationKindDirectoryCreate, DirectoryCreate: FileLogOperationDirectoryCreate{PathText: "/docs", CreatedDirectory: FileLogDirectorySnapshot{PermissionCode: 0o750}}}},
		{"DirectoryCreateTree", FileLogOperation{Kind: FileLogOperationKindDirectoryCreate, DirectoryCreate: FileLogOperationDirectoryCreate{PathText: "/src/lib/deep", CreatedDirectory: FileLogDirectorySnapshot{PermissionCode: 0o755, Entries: []FileLogDirectoryEntry{
			{RelativePathText: "x", Directory: true, PermissionCode: 0o755},
			{RelativePathText: "x/y.txt", PermissionCode: 0o600, Bytes: []byte("y")},
		}}}}},
		{"DirectoryRemove", FileLogOperation{Kind: FileLogOperationKindDirectoryRemove, DirectoryRemove: FileLogOperationDirectoryRemove{PathText: "/src"}}},
		{"FileModeSet", FileLogOperation{Kind: FileLogOperationKindFileModeSet, FileModeSet: FileLogOperationFileModeSet{PathText: "/src/main.go", PermissionCode: 0o755}}},
		{"FileModeSetRoot", FileLogOperation{Kind: FileLogOperationKindFileModeSet, FileModeSet: FileLogOperationFileModeSet{PathText: "/", PermissionCode: 0o700}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.testName, func(t *testing.T) {
			driver := fileLogTestDriver(t)
			before := driver.FileTreeHashBytes()
			pair, err := driver.OperationApply(testCase.operation)
			if err != nil {
				t.Fatal(err)
			}
			after := driver.FileTreeHashBytes()
			if after == before {
				t.Fatal("the operation changed nothing")
			}
			undoPair, err := driver.OperationApply(pair.Undo)
			if err != nil {
				t.Fatal("inverse:", err)
			}
			if driver.FileTreeHashBytes() != before {
				t.Fatal("the inverse did not restore the prior state")
			}
			if testCase.operation.Kind != FileLogOperationKindFileBytesAppend && !fileLogOperationsEqual(undoPair.Undo, pair.Redo) {
				t.Fatal("the inverse of the inverse is not the captured operation")
			}
			if _, err := driver.OperationApply(undoPair.Undo); err != nil {
				t.Fatal("inverse of the inverse:", err)
			}
			if driver.FileTreeHashBytes() != after {
				t.Fatal("the inverse of the inverse did not restore the later state")
			}
			if _, err := driver.OperationApply(pair.Undo); err != nil {
				t.Fatal("inverse again:", err)
			}
			if _, err := driver.OperationApply(pair.Redo); err != nil {
				t.Fatal("redo:", err)
			}
			if driver.FileTreeHashBytes() != after {
				t.Fatal("applying the captured operation again did not give the same state")
			}
		})
	}
}

func TestFileLogOperationConflictChangesNothing(t *testing.T) {
	wrongFile := FileLogFileSnapshot{Bytes: []byte("other"), PermissionCode: 0o644}
	wrongMode := FileLogPermissionCode(0o600)
	cases := []struct {
		testName  string
		operation FileLogOperation
	}{
		{"FileCreateExists", FileLogOperation{Kind: FileLogOperationKindFileCreate, FileCreate: FileLogOperationFileCreate{PathText: "/src/main.go"}}},
		{"FileCreateNoDirectory", FileLogOperation{Kind: FileLogOperationKindFileCreate, FileCreate: FileLogOperationFileCreate{PathText: "/nowhere/a.txt"}}},
		{"FileMoveWrongOverwritten", FileLogOperation{Kind: FileLogOperationKindFileMove, FileMove: FileLogOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt", TargetOverwrittenFile: &wrongFile}}},
		{"FileMoveOntoDirectory", FileLogOperation{Kind: FileLogOperationKindFileMove, FileMove: FileLogOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib"}}},
		{"FileBytesRemoveWrongBytes", FileLogOperation{Kind: FileLogOperationKindFileBytesRemove, FileBytesRemove: FileLogOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 0, RemovedByteCount: 2, RemovedBytes: []byte{9, 9}}}},
		{"FileBytesRemovePastEnd", FileLogOperation{Kind: FileLogOperationKindFileBytesRemove, FileBytesRemove: FileLogOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 8, RemovedByteCount: 5}}},
		{"FileRemoveWrongFile", FileLogOperation{Kind: FileLogOperationKindFileRemove, FileRemove: FileLogOperationFileRemove{PathText: "/src/main.go", RemovedFile: &wrongFile}}},
		{"DirectoryRemoveWrongTree", FileLogOperation{Kind: FileLogOperationKindDirectoryRemove, DirectoryRemove: FileLogOperationDirectoryRemove{PathText: "/src/lib", RemovedDirectory: &FileLogDirectorySnapshot{PermissionCode: 0o700}}}},
		{"FileModeSetWrongPrevious", FileLogOperation{Kind: FileLogOperationKindFileModeSet, FileModeSet: FileLogOperationFileModeSet{PathText: "/src/main.go", PermissionCode: 0o700, PreviousPermissionCode: &wrongMode}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.testName, func(t *testing.T) {
			driver := fileLogTestDriver(t)
			before := driver.FileTreeHashBytes()
			_, err := driver.OperationApply(testCase.operation)
			if !errors.Is(err, FileLogOperationConflictError) {
				t.Fatalf("want a conflict, got %v", err)
			}
			if driver.FileTreeHashBytes() != before {
				t.Fatal("a conflicting operation changed the driver")
			}
		})
	}
}

func TestFileLogOperationInvalid(t *testing.T) {
	cases := []FileLogOperation{
		{},
		{Kind: FileLogOperationKindFileCreate, FileCreate: FileLogOperationFileCreate{PathText: "relative.txt"}},
		{Kind: FileLogOperationKindFileCreate, FileCreate: FileLogOperationFileCreate{PathText: "/src/../x"}},
		{Kind: FileLogOperationKindFileModeSet, FileModeSet: FileLogOperationFileModeSet{PathText: "/log.bin", PermissionCode: 0o10000}},
		{Kind: FileLogOperationKindDirectoryRemove, DirectoryRemove: FileLogOperationDirectoryRemove{PathText: "/"}},
		{Kind: FileLogOperationKindDirectoryCreate, DirectoryCreate: FileLogOperationDirectoryCreate{PathText: "/d", CreatedDirectory: FileLogDirectorySnapshot{Entries: []FileLogDirectoryEntry{{RelativePathText: "a/b"}}}}},
		{Kind: FileLogOperationKindFileBytesInsert, FileBytesInsert: FileLogOperationFileBytesInsert{PathText: "/log.bin", OffsetIndex: -1}},
	}
	for caseIndex, operation := range cases {
		driver := fileLogTestDriver(t)
		if _, err := driver.OperationApply(operation); !errors.Is(err, FileLogOperationInvalidError) {
			t.Errorf("case %d: want invalid, got %v", caseIndex, err)
		}
	}
}
