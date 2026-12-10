package filelogre

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"
)

func TestFileLogReOperationSequenceEncodeDecodeRoundTrip(t *testing.T) {
	driver := fileLogTestDriver(t)
	var reSequence FileLogReOperationSequence
	operations := []FileLogReOperation{
		{Kind: FileLogReOperationKindFileBytesRemove, FileBytesRemove: FileLogReOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 1, RemovedByteCount: 3}},
		{Kind: FileLogReOperationKindFileMove, FileMove: FileLogReOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt"}},
		{Kind: FileLogReOperationKindFileModeSet, FileModeSet: FileLogReOperationFileModeSet{PathText: "/empty.txt", PermissionCode: 0o644}},
		{Kind: FileLogReOperationKindDirectoryRemove, DirectoryRemove: FileLogReOperationDirectoryRemove{PathText: "/src"}},
	}
	for _, operation := range operations {
		if err := reSequence.OperationApplyAppend(driver, operation); err != nil {
			t.Fatal(err)
		}
	}
	reSequence.FileTreeAtOperationIndexAppend(driver)
	encoded, err := FileLogReOperationSequenceEncode(reSequence)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"kind":"FileBytesRemove"`) || !strings.Contains(string(encoded), `"removed_byte_count":3`) {
		t.Fatalf("unexpected keys in %s", encoded)
	}
	decoded, err := FileLogReOperationSequenceDecode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := FileLogReOperationSequenceEncode(decoded)
	if !bytes.Equal(encoded, again) {
		t.Fatalf("redo-only round trip changed the sequence:\n%s\n%s", encoded, again)
	}
	rewound, err := decoded.OperationCountRewind(len(operations))
	if err != nil || rewound.FileTreeHashBytes() != driver.FileTreeHashBytes() {
		t.Fatalf("the decoded Re sequence did not rewind to the end: %v", err)
	}
}

func TestFileLogReOperationSequenceDecodeInvalid(t *testing.T) {
	if _, err := FileLogReOperationSequenceDecode([]byte(`{"operations":[{"kind":"FileExplode"}]}`)); !errors.Is(err, filelogdriver.FileLogOperationInvalidError) {
		t.Errorf("unknown kind: %v", err)
	}
	if _, err := FileLogReOperationSequenceDecode([]byte(`{"file_trees_at_operation_index":[{"operation_index":2,"file_tree":{"entries":{"/":{"directory":true,"permission_code":493}}}}]}`)); !errors.Is(err, filelogdriver.FileLogOperationInvalidError) {
		t.Errorf("treeAtIndex past the end: %v", err)
	}
}
