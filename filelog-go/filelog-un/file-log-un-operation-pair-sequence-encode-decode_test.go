package filelogun

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"
	filelogre "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-re"
)

func TestFileLogUnOperationPairSequenceEncodeDecodeRoundTrip(t *testing.T) {
	driver := fileLogTestDriver(t)
	start := driver.FileTreeCopy()
	var reSequence filelogre.FileLogReOperationSequence
	operations := []filelogre.FileLogReOperation{
		{Kind: filelogre.FileLogReOperationKindFileBytesRemove, FileBytesRemove: filelogre.FileLogReOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 1, RemovedByteCount: 3}},
		{Kind: filelogre.FileLogReOperationKindFileMove, FileMove: filelogre.FileLogReOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt"}},
		{Kind: filelogre.FileLogReOperationKindFileModeSet, FileModeSet: filelogre.FileLogReOperationFileModeSet{PathText: "/empty.txt", PermissionCode: 0o644}},
		{Kind: filelogre.FileLogReOperationKindDirectoryRemove, DirectoryRemove: filelogre.FileLogReOperationDirectoryRemove{PathText: "/src"}},
	}
	for _, operation := range operations {
		if err := reSequence.OperationApplyAppend(driver, operation); err != nil {
			t.Fatal(err)
		}
	}
	reSequence.FileTreeAtOperationIndexAppend(driver)
	encoded, err := filelogre.FileLogReOperationSequenceEncode(reSequence)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"kind":"FileBytesRemove"`) || !strings.Contains(string(encoded), `"removed_byte_count":3`) {
		t.Fatalf("unexpected keys in %s", encoded)
	}
	decoded, err := filelogre.FileLogReOperationSequenceDecode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := filelogre.FileLogReOperationSequenceEncode(decoded)
	if !bytes.Equal(encoded, again) {
		t.Fatalf("redo-only round trip changed the sequence:\n%s\n%s", encoded, again)
	}

	startDriver, _ := filelogdriver.FileLogDriverCreate(start)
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

func TestFileLogUnOperationPairSequenceDecodeInvalid(t *testing.T) {
	if _, err := FileLogUnOperationPairSequenceDecode([]byte(`{"pairs":[{"redo":{"kind":"FileExplode"}}]}`)); !errors.Is(err, filelogdriver.FileLogOperationInvalidError) {
		t.Errorf("unknown kind: %v", err)
	}
	if _, err := FileLogUnOperationPairSequenceDecode([]byte(`{"applied_pair_count":1}`)); !errors.Is(err, filelogdriver.FileLogOperationInvalidError) {
		t.Errorf("applied count past the end: %v", err)
	}
}
