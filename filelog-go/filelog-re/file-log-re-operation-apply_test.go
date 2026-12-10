package filelogre

import (
	"errors"
	"testing"

	filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"
)

// fileLogTestDriver returns a small source tree used by the tests.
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

func TestFileLogReOperationApplyConflictChangesNothing(t *testing.T) {
	cases := []struct {
		testName  string
		operation FileLogReOperation
	}{
		{"FileCreateExists", FileLogReOperation{Kind: FileLogReOperationKindFileCreate, FileCreate: FileLogReOperationFileCreate{PathText: "/src/main.go"}}},
		{"FileCreateNoDirectory", FileLogReOperation{Kind: FileLogReOperationKindFileCreate, FileCreate: FileLogReOperationFileCreate{PathText: "/nowhere/a.txt"}}},
		{"FileMoveOntoDirectory", FileLogReOperation{Kind: FileLogReOperationKindFileMove, FileMove: FileLogReOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib"}}},
		{"FileBytesRemovePastEnd", FileLogReOperation{Kind: FileLogReOperationKindFileBytesRemove, FileBytesRemove: FileLogReOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 8, RemovedByteCount: 5}}},
		{"FileRemoveMissing", FileLogReOperation{Kind: FileLogReOperationKindFileRemove, FileRemove: FileLogReOperationFileRemove{PathText: "/missing.txt"}}},
		{"DirectoryRemoveFile", FileLogReOperation{Kind: FileLogReOperationKindDirectoryRemove, DirectoryRemove: FileLogReOperationDirectoryRemove{PathText: "/log.bin"}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.testName, func(t *testing.T) {
			driver := fileLogTestDriver(t)
			before := driver.FileTreeHashBytes()
			if err := FileLogReOperationApply(driver, testCase.operation); !errors.Is(err, filelogdriver.FileLogOperationConflictError) {
				t.Fatalf("want a conflict, got %v", err)
			}
			if driver.FileTreeHashBytes() != before {
				t.Fatal("a conflicting operation changed the driver")
			}
		})
	}
}

func TestFileLogReOperationApplyInvalid(t *testing.T) {
	cases := []FileLogReOperation{
		{},
		{Kind: FileLogReOperationKindFileCreate, FileCreate: FileLogReOperationFileCreate{PathText: "relative.txt"}},
		{Kind: FileLogReOperationKindFileCreate, FileCreate: FileLogReOperationFileCreate{PathText: "/src/../x"}},
		{Kind: FileLogReOperationKindFileModeSet, FileModeSet: FileLogReOperationFileModeSet{PathText: "/log.bin", PermissionCode: 0o10000}},
		{Kind: FileLogReOperationKindDirectoryRemove, DirectoryRemove: FileLogReOperationDirectoryRemove{PathText: "/"}},
		{Kind: FileLogReOperationKindDirectoryCreate, DirectoryCreate: FileLogReOperationDirectoryCreate{PathText: "/d", CreatedDirectory: filelogdriver.FileLogDirectorySnapshot{Entries: []filelogdriver.FileLogDirectoryEntry{{RelativePathText: "a/b"}}}}},
		{Kind: FileLogReOperationKindFileBytesInsert, FileBytesInsert: FileLogReOperationFileBytesInsert{PathText: "/log.bin", OffsetIndex: -1}},
	}
	for caseIndex, operation := range cases {
		driver := fileLogTestDriver(t)
		if err := FileLogReOperationApply(driver, operation); !errors.Is(err, filelogdriver.FileLogOperationInvalidError) {
			t.Errorf("case %d: want invalid, got %v", caseIndex, err)
		}
	}
}
