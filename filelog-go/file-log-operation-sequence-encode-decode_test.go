package filelog

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestFileLogLogEncodeDecodeRoundTrip(t *testing.T) {
	driver := fileLogTestDriver(t)
	start := driver.FileTreeCopy()
	var reSequence FileLogReOperationSequence
	operations := []FileLogOperation{
		{Kind: FileLogOperationKindFileBytesRemove, FileBytesRemove: FileLogOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 1, RemovedByteCount: 3}},
		{Kind: FileLogOperationKindFileMove, FileMove: FileLogOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt"}},
		{Kind: FileLogOperationKindFileModeSet, FileModeSet: FileLogOperationFileModeSet{PathText: "/empty.txt", PermissionCode: 0o644}},
		{Kind: FileLogOperationKindDirectoryRemove, DirectoryRemove: FileLogOperationDirectoryRemove{PathText: "/src"}},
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

	startDriver, _ := FileLogDriverCreate(start)
	unSequence, err := FileLogUnOperationPairSequenceBuild(decoded, startDriver)
	if err != nil {
		t.Fatal(err)
	}
	unEncoded, err := FileLogUnOperationPairSequenceEncode(unSequence)
	if err != nil {
		t.Fatal(err)
	}
	unDecoded, err := FileLogUnOperationPairSequenceDecode(unEncoded)
	if err != nil {
		t.Fatal(err)
	}
	unAgain, _ := FileLogUnOperationPairSequenceEncode(unDecoded)
	if !bytes.Equal(unEncoded, unAgain) {
		t.Fatal("redo/undo round trip changed the sequence")
	}
	for range operations {
		if err := unDecoded.OperationBackwardPlay(startDriver); err != nil {
			t.Fatal(err)
		}
	}
	if startDriver.FileTreeHashBytes() != fileLogTestDriver(t).FileTreeHashBytes() {
		t.Fatal("the decoded Un sequence did not play back to the start")
	}
}

func TestFileLogLogDecodeInvalid(t *testing.T) {
	if _, err := FileLogReOperationSequenceDecode([]byte(`{"operations":[{"kind":"FileExplode"}]}`)); !errors.Is(err, FileLogOperationInvalidError) {
		t.Errorf("unknown kind: %v", err)
	}
	if _, err := FileLogReOperationSequenceDecode([]byte(`{"file_trees_at_operation_index":[{"operation_index":2,"file_tree":{"entries":{"/":{"directory":true,"permission_code":493}}}}]}`)); !errors.Is(err, FileLogOperationInvalidError) {
		t.Errorf("treeAtIndex past the end: %v", err)
	}
	if _, err := FileLogUnOperationPairSequenceDecode([]byte(`{"applied_pair_count":1}`)); !errors.Is(err, FileLogOperationInvalidError) {
		t.Errorf("applied count past the end: %v", err)
	}
}
