package filelogjournal

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestFilelogLogEncodeDecodeRoundTrip(t *testing.T) {
	driver := filelogTestDriver(t)
	start, _ := driver.DirectorySnapshotCapture(FilelogPathRootText)
	var redoOnlyLog FilelogRedoOnlyLog
	operations := []FilelogOperation{
		{Kind: FilelogOperationKindFileBytesRemove, FileBytesRemove: FilelogOperationFileBytesRemove{PathText: "/log.bin", OffsetIndex: 1, RemovedByteCount: 3}},
		{Kind: FilelogOperationKindFileMove, FileMove: FilelogOperationFileMove{SourcePathText: "/src/main.go", TargetPathText: "/src/lib/a.txt"}},
		{Kind: FilelogOperationKindFileModeSet, FileModeSet: FilelogOperationFileModeSet{PathText: "/empty.txt", PermissionCode: 0o644}},
		{Kind: FilelogOperationKindDirectoryRemove, DirectoryRemove: FilelogOperationDirectoryRemove{PathText: "/src"}},
	}
	for _, operation := range operations {
		if err := redoOnlyLog.OperationRecord(driver, operation); err != nil {
			t.Fatal(err)
		}
	}
	if err := redoOnlyLog.CheckpointRecord(driver); err != nil {
		t.Fatal(err)
	}
	encoded, err := FilelogRedoOnlyLogEncode(redoOnlyLog)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"kind":"FileBytesRemove"`) || !strings.Contains(string(encoded), `"removed_byte_count":3`) {
		t.Fatalf("unexpected keys in %s", encoded)
	}
	decoded, err := FilelogRedoOnlyLogDecode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := FilelogRedoOnlyLogEncode(decoded)
	if !bytes.Equal(encoded, again) {
		t.Fatalf("redo-only round trip changed the log:\n%s\n%s", encoded, again)
	}

	startDriver, _ := FilelogDriverCreate(start)
	redoUndoLog, err := FilelogRedoUndoLogBuild(decoded, startDriver)
	if err != nil {
		t.Fatal(err)
	}
	redoUndoEncoded, err := FilelogRedoUndoLogEncode(redoUndoLog)
	if err != nil {
		t.Fatal(err)
	}
	redoUndoDecoded, err := FilelogRedoUndoLogDecode(redoUndoEncoded)
	if err != nil {
		t.Fatal(err)
	}
	redoUndoAgain, _ := FilelogRedoUndoLogEncode(redoUndoDecoded)
	if !bytes.Equal(redoUndoEncoded, redoUndoAgain) {
		t.Fatal("redo/undo round trip changed the log")
	}
	for range operations {
		if err := redoUndoDecoded.OperationBackwardPlay(startDriver); err != nil {
			t.Fatal(err)
		}
	}
	if startDriver.StateHashBytes() != filelogTestDriver(t).StateHashBytes() {
		t.Fatal("the decoded redo/undo log did not play back to the start")
	}
}

func TestFilelogLogDecodeInvalid(t *testing.T) {
	if _, err := FilelogRedoOnlyLogDecode([]byte(`{"records":[{"operation":{"kind":"FileExplode"}}]}`)); !errors.Is(err, FilelogOperationInvalidError) {
		t.Errorf("unknown kind: %v", err)
	}
	if _, err := FilelogRedoOnlyLogDecode([]byte(`{"checkpoints":[{"record_count":2,"root_directory":{"permission_code":493}}]}`)); !errors.Is(err, FilelogOperationInvalidError) {
		t.Errorf("checkpoint past the end: %v", err)
	}
	if _, err := FilelogRedoUndoLogDecode([]byte(`{"applied_record_count":1}`)); !errors.Is(err, FilelogOperationInvalidError) {
		t.Errorf("applied count past the end: %v", err)
	}
}
