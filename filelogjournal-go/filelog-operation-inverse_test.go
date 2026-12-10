package filelogjournal

import (
	"errors"
	"testing"
)

// filelogTestDriver returns a small source tree used by the inverse tests.
func filelogTestDriver(t testing.TB) *FilelogDriver {
	t.Helper()
	driver, err := FilelogDriverCreate(FilelogDirectorySnapshot{
		PermissionCode: 0o755,
		Entries: []FilelogDirectoryEntry{
			{RelativePathText: "empty.txt", PermissionCode: 0o600},
			{RelativePathText: "log.bin", PermissionCode: 0o644, Bytes: []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}},
			{RelativePathText: "src", Directory: true, PermissionCode: 0o755},
			{RelativePathText: "src/lib", Directory: true, PermissionCode: 0o700},
			{RelativePathText: "src/lib/a.txt", PermissionCode: 0o644, Bytes: []byte("alpha\nbeta\n")},
			{RelativePathText: "src/main.go", PermissionCode: 0o644, Bytes: []byte("package main\n\nfunc main() {\n\tprintln(1)\n}\n")},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return driver
}

func TestFilelogOperationInverseRestores(t *testing.T) {
	removedTarget := FilelogFileSnapshot{Bytes: []byte("alpha\nbeta\n"), PermissionCode: 0o644}
	mainBefore := []byte("package main\n\nfunc main() {\n\tprintln(1)\n}\n")
	mainAfter := []byte("package main\n\nimport \"os\"\n\nfunc main() {\n\tos.Exit(2)\n}\n")
	cases := []struct {
		testName  string
		operation FilelogOperation
	}{
		{"FileCreate", FilelogOperation{Kind: FilelogOperationKindFileCreate, FileCreate: FilelogOperationFileCreate{PathText: "/src/new.txt", CreatedFile: FilelogFileSnapshot{Bytes: []byte("new\n"), PermissionCode: 0o640}}}},
		{"FileMove", FilelogOperation{Kind: FilelogOperationKindFileMove, FileMove: FilelogOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/main.go"}}},
		{"FileMoveOverwrite", FilelogOperation{Kind: FilelogOperationKindFileMove, FileMove: FilelogOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt"}}},
		{"FileMoveOverwriteCaptured", FilelogOperation{Kind: FilelogOperationKindFileMove, FileMove: FilelogOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt", TargetOverwrittenFile: &removedTarget}}},
		{"FileTextDeltaApply", FilelogOperation{Kind: FilelogOperationKindFileTextDeltaApply, FileTextDeltaApply: FilelogOperationFileTextDeltaApply{PathText: "/src/main.go", Hunks: FilelogTextDeltaHunksCompute(mainBefore, mainAfter)}}},
		{"FileTextDeltaApplyEmptyFile", FilelogOperation{Kind: FilelogOperationKindFileTextDeltaApply, FileTextDeltaApply: FilelogOperationFileTextDeltaApply{PathText: "/empty.txt", Hunks: FilelogTextDeltaHunksCompute(nil, []byte("one\ntwo"))}}},
		{"FileBytesAppend", FilelogOperation{Kind: FilelogOperationKindFileBytesAppend, FileBytesAppend: FilelogOperationFileBytesAppend{PathText: "/log.bin", Bytes: []byte{0xff, 0xfe}}}},
		{"FileBytesInsert", FilelogOperation{Kind: FilelogOperationKindFileBytesInsert, FileBytesInsert: FilelogOperationFileBytesInsert{PathText: "/log.bin", OffsetIndex: 4, Bytes: []byte{0xaa, 0xbb, 0xcc}}}},
		{"FileBytesInsertEnd", FilelogOperation{Kind: FilelogOperationKindFileBytesInsert, FileBytesInsert: FilelogOperationFileBytesInsert{PathText: "/log.bin", OffsetIndex: 10, Bytes: []byte{0xaa}}}},
		{"FileBytesRemove", FilelogOperation{Kind: FilelogOperationKindFileBytesRemove, FileBytesRemove: FilelogOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 2, RemovedByteCount: 5}}},
		{"FileRemove", FilelogOperation{Kind: FilelogOperationKindFileRemove, FileRemove: FilelogOperationFileRemove{PathText: "/src/main.go"}}},
		{"FileRemoveEmpty", FilelogOperation{Kind: FilelogOperationKindFileRemove, FileRemove: FilelogOperationFileRemove{PathText: "/empty.txt"}}},
		{"DirectoryCreate", FilelogOperation{Kind: FilelogOperationKindDirectoryCreate, DirectoryCreate: FilelogOperationDirectoryCreate{PathText: "/docs", CreatedDirectory: FilelogDirectorySnapshot{PermissionCode: 0o750}}}},
		{"DirectoryCreateTree", FilelogOperation{Kind: FilelogOperationKindDirectoryCreate, DirectoryCreate: FilelogOperationDirectoryCreate{PathText: "/src/lib/deep", CreatedDirectory: FilelogDirectorySnapshot{PermissionCode: 0o755, Entries: []FilelogDirectoryEntry{
			{RelativePathText: "x", Directory: true, PermissionCode: 0o755},
			{RelativePathText: "x/y.txt", PermissionCode: 0o600, Bytes: []byte("y")},
		}}}}},
		{"DirectoryRemove", FilelogOperation{Kind: FilelogOperationKindDirectoryRemove, DirectoryRemove: FilelogOperationDirectoryRemove{PathText: "/src"}}},
		{"FileModeSet", FilelogOperation{Kind: FilelogOperationKindFileModeSet, FileModeSet: FilelogOperationFileModeSet{PathText: "/src/main.go", PermissionCode: 0o755}}},
		{"FileModeSetRoot", FilelogOperation{Kind: FilelogOperationKindFileModeSet, FileModeSet: FilelogOperationFileModeSet{PathText: "/", PermissionCode: 0o700}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.testName, func(t *testing.T) {
			driver := filelogTestDriver(t)
			before := driver.StateHashBytes()
			record, err := driver.OperationApply(testCase.operation)
			if err != nil {
				t.Fatal(err)
			}
			after := driver.StateHashBytes()
			if after == before {
				t.Fatal("the operation changed nothing")
			}
			inverseRecord, err := driver.OperationApply(record.Inverse)
			if err != nil {
				t.Fatal("inverse:", err)
			}
			if driver.StateHashBytes() != before {
				t.Fatal("the inverse did not restore the prior state")
			}
			if testCase.operation.Kind != FilelogOperationKindFileBytesAppend && !filelogOperationsEqual(inverseRecord.Inverse, record.Operation) {
				t.Fatal("the inverse of the inverse is not the captured operation")
			}
			if _, err := driver.OperationApply(inverseRecord.Inverse); err != nil {
				t.Fatal("inverse of the inverse:", err)
			}
			if driver.StateHashBytes() != after {
				t.Fatal("the inverse of the inverse did not restore the later state")
			}
			if _, err := driver.OperationApply(record.Inverse); err != nil {
				t.Fatal("inverse again:", err)
			}
			if _, err := driver.OperationApply(record.Operation); err != nil {
				t.Fatal("redo:", err)
			}
			if driver.StateHashBytes() != after {
				t.Fatal("applying the captured operation again did not give the same state")
			}
		})
	}
}

func TestFilelogOperationConflictChangesNothing(t *testing.T) {
	wrongFile := FilelogFileSnapshot{Bytes: []byte("other"), PermissionCode: 0o644}
	wrongMode := FilelogPermissionCode(0o600)
	cases := []struct {
		testName  string
		operation FilelogOperation
	}{
		{"FileCreateExists", FilelogOperation{Kind: FilelogOperationKindFileCreate, FileCreate: FilelogOperationFileCreate{PathText: "/src/main.go"}}},
		{"FileCreateNoDirectory", FilelogOperation{Kind: FilelogOperationKindFileCreate, FileCreate: FilelogOperationFileCreate{PathText: "/nowhere/a.txt"}}},
		{"FileMoveWrongOverwritten", FilelogOperation{Kind: FilelogOperationKindFileMove, FileMove: FilelogOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt", TargetOverwrittenFile: &wrongFile}}},
		{"FileMoveOntoDirectory", FilelogOperation{Kind: FilelogOperationKindFileMove, FileMove: FilelogOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib"}}},
		{"FileBytesRemoveWrongBytes", FilelogOperation{Kind: FilelogOperationKindFileBytesRemove, FileBytesRemove: FilelogOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 0, RemovedByteCount: 2, RemovedBytes: []byte{9, 9}}}},
		{"FileBytesRemovePastEnd", FilelogOperation{Kind: FilelogOperationKindFileBytesRemove, FileBytesRemove: FilelogOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 8, RemovedByteCount: 5}}},
		{"FileRemoveWrongFile", FilelogOperation{Kind: FilelogOperationKindFileRemove, FileRemove: FilelogOperationFileRemove{PathText: "/src/main.go", RemovedFile: &wrongFile}}},
		{"DirectoryRemoveWrongTree", FilelogOperation{Kind: FilelogOperationKindDirectoryRemove, DirectoryRemove: FilelogOperationDirectoryRemove{PathText: "/src/lib", RemovedDirectory: &FilelogDirectorySnapshot{PermissionCode: 0o700}}}},
		{"FileModeSetWrongPrevious", FilelogOperation{Kind: FilelogOperationKindFileModeSet, FileModeSet: FilelogOperationFileModeSet{PathText: "/src/main.go", PermissionCode: 0o700, PreviousPermissionCode: &wrongMode}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.testName, func(t *testing.T) {
			driver := filelogTestDriver(t)
			before := driver.StateHashBytes()
			_, err := driver.OperationApply(testCase.operation)
			if !errors.Is(err, FilelogOperationConflictError) {
				t.Fatalf("want a conflict, got %v", err)
			}
			if driver.StateHashBytes() != before {
				t.Fatal("a conflicting operation changed the driver")
			}
		})
	}
}

func TestFilelogOperationInvalid(t *testing.T) {
	cases := []FilelogOperation{
		{},
		{Kind: FilelogOperationKindFileCreate, FileCreate: FilelogOperationFileCreate{PathText: "relative.txt"}},
		{Kind: FilelogOperationKindFileCreate, FileCreate: FilelogOperationFileCreate{PathText: "/src/../x"}},
		{Kind: FilelogOperationKindFileModeSet, FileModeSet: FilelogOperationFileModeSet{PathText: "/log.bin", PermissionCode: 0o10000}},
		{Kind: FilelogOperationKindDirectoryRemove, DirectoryRemove: FilelogOperationDirectoryRemove{PathText: "/"}},
		{Kind: FilelogOperationKindDirectoryCreate, DirectoryCreate: FilelogOperationDirectoryCreate{PathText: "/d", CreatedDirectory: FilelogDirectorySnapshot{Entries: []FilelogDirectoryEntry{{RelativePathText: "a/b"}}}}},
		{Kind: FilelogOperationKindFileBytesInsert, FileBytesInsert: FilelogOperationFileBytesInsert{PathText: "/log.bin", OffsetIndex: -1}},
	}
	for caseIndex, operation := range cases {
		driver := filelogTestDriver(t)
		if _, err := driver.OperationApply(operation); !errors.Is(err, FilelogOperationInvalidError) {
			t.Errorf("case %d: want invalid, got %v", caseIndex, err)
		}
	}
}
