package filelogjournal

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// filelogTestRandomOperation returns a random operation in redo-only form,
// built from what the driver holds. It may conflict, as a real caller's can.
func filelogTestRandomOperation(random *rand.Rand, driver *FilelogDriver) FilelogOperation {
	var files, directories []FilelogPathText
	for entryPath, entry := range driver.entries {
		if entry.Directory {
			directories = append(directories, entryPath)
		} else {
			files = append(files, entryPath)
		}
	}
	slices.Sort(files)
	slices.Sort(directories)
	childPath := func() FilelogPathText {
		parent := directories[random.IntN(len(directories))]
		return FilelogPathText(fmt.Sprintf("%s%c", filelogDirectoryPrefix(parent), 'a'+random.IntN(5)))
	}
	randomBytes := func(limit int) []byte {
		generated := make([]byte, random.IntN(limit))
		for byteIndex := range generated {
			generated[byteIndex] = byte(random.IntN(256))
		}
		return generated
	}
	randomText := func() []byte {
		var text bytes.Buffer
		for range random.IntN(8) {
			fmt.Fprintf(&text, "line %d\n", random.IntN(4))
		}
		if random.IntN(3) == 0 {
			text.WriteString("tail")
		}
		return text.Bytes()
	}
	permission := FilelogPermissionCode(random.IntN(0o1000))
	if len(files) == 0 || random.IntN(6) == 0 {
		if random.IntN(3) == 0 {
			created := FilelogDirectorySnapshot{PermissionCode: permission}
			if random.IntN(2) == 0 {
				created.Entries = []FilelogDirectoryEntry{
					{RelativePathText: "inner", Directory: true, PermissionCode: 0o755},
					{RelativePathText: "inner/file", PermissionCode: 0o644, Bytes: randomText()},
				}
			}
			return FilelogOperation{Kind: FilelogOperationKindDirectoryCreate, DirectoryCreate: FilelogOperationDirectoryCreate{PathText: childPath(), CreatedDirectory: created}}
		}
		return FilelogOperation{Kind: FilelogOperationKindFileCreate, FileCreate: FilelogOperationFileCreate{PathText: childPath(), CreatedFile: FilelogFileSnapshot{Bytes: randomText(), PermissionCode: permission}}}
	}
	file := files[random.IntN(len(files))]
	content := driver.entries[file].Bytes
	switch random.IntN(9) {
	case 0:
		return FilelogOperation{Kind: FilelogOperationKindFileMove, FileMove: FilelogOperationFileMove{SourcePathText: file, TargetPathText: childPath()}}
	case 1:
		return FilelogOperation{Kind: FilelogOperationKindFileTextDeltaApply, FileTextDeltaApply: FilelogOperationFileTextDeltaApply{PathText: file, Hunks: FilelogTextDeltaHunksCompute(content, randomText())}}
	case 2:
		return FilelogOperation{Kind: FilelogOperationKindFileBytesAppend, FileBytesAppend: FilelogOperationFileBytesAppend{PathText: file, Bytes: randomBytes(16)}}
	case 3:
		return FilelogOperation{Kind: FilelogOperationKindFileBytesInsert, FileBytesInsert: FilelogOperationFileBytesInsert{PathText: file, OffsetIndex: random.IntN(len(content) + 1), Bytes: randomBytes(16)}}
	case 4:
		offset := random.IntN(len(content) + 1)
		return FilelogOperation{Kind: FilelogOperationKindFileBytesRemove, FileBytesRemove: FilelogOperationFileBytesRemove{PathText: file, OffsetIndex: offset, RemovedByteCount: random.IntN(len(content) - offset + 1)}}
	case 5:
		return FilelogOperation{Kind: FilelogOperationKindFileRemove, FileRemove: FilelogOperationFileRemove{PathText: file}}
	case 6:
		return FilelogOperation{Kind: FilelogOperationKindDirectoryRemove, DirectoryRemove: FilelogOperationDirectoryRemove{PathText: directories[random.IntN(len(directories))]}}
	case 7:
		every := append(files, directories...)
		return FilelogOperation{Kind: FilelogOperationKindFileModeSet, FileModeSet: FilelogOperationFileModeSet{PathText: every[random.IntN(len(every))], PermissionCode: permission}}
	}
	return FilelogOperation{Kind: FilelogOperationKindFileMove, FileMove: FilelogOperationFileMove{SourcePathText: file, TargetPathText: files[random.IntN(len(files))]}}
}

// TestFilelogRandomOperations records random operations in both logs, then
// checks backward and forward play, replay, rewind and the rebuild.
func TestFilelogRandomOperations(t *testing.T) {
	for seed := range uint64(40) {
		t.Run(fmt.Sprint("seed", seed), func(t *testing.T) {
			random := rand.New(rand.NewPCG(seed, 1))
			empty := FilelogDirectorySnapshot{PermissionCode: FilelogPermissionCodeRootDefault}
			redoUndoDriver, _ := FilelogDriverCreate(empty)
			redoOnlyDriver, _ := FilelogDriverCreate(empty)
			var redoUndoLog FilelogRedoUndoLog
			var redoOnlyLog FilelogRedoOnlyLog
			hashes := [][sha256.Size]byte{redoUndoDriver.StateHashBytes()}
			kinds := map[FilelogOperationKind]bool{}
			for range 300 {
				operation := filelogTestRandomOperation(random, redoUndoDriver)
				if err := redoUndoLog.OperationRecord(redoUndoDriver, operation); err != nil {
					continue
				}
				if err := redoOnlyLog.OperationRecord(redoOnlyDriver, operation); err != nil {
					t.Fatal("redo-only log refused what the redo/undo log took:", err)
				}
				kinds[operation.Kind] = true
				hashes = append(hashes, redoUndoDriver.StateHashBytes())
				if random.IntN(25) == 0 {
					if err := redoOnlyLog.CheckpointRecord(redoOnlyDriver); err != nil {
						t.Fatal(err)
					}
				}
			}
			if len(kinds) != 10 {
				t.Fatalf("only %d of the 10 kinds were applied", len(kinds))
			}
			last := len(hashes) - 1
			t.Logf("%d operations applied, %d checkpoints", last, len(redoOnlyLog.Checkpoints))
			if redoOnlyDriver.StateHashBytes() != hashes[last] {
				t.Fatal("the two logs' drivers differ")
			}
			for step := last; step > 0; step-- {
				if err := redoUndoLog.OperationBackwardPlay(redoUndoDriver); err != nil {
					t.Fatalf("backward from %d: %v", step, err)
				}
				if redoUndoDriver.StateHashBytes() != hashes[step-1] {
					t.Fatalf("backward to %d gave another state", step-1)
				}
			}
			for step := 1; step <= last; step++ {
				if err := redoUndoLog.OperationForwardPlay(redoUndoDriver); err != nil {
					t.Fatalf("forward to %d: %v", step, err)
				}
				if redoUndoDriver.StateHashBytes() != hashes[step] {
					t.Fatalf("forward to %d gave another state", step)
				}
			}
			for _, recordCount := range []int{0, last / 3, last / 2, last} {
				fromEmpty, err := redoOnlyLog.EmptyReplay(recordCount)
				if err != nil || fromEmpty.StateHashBytes() != hashes[recordCount] {
					t.Fatalf("replay from empty to %d: %v", recordCount, err)
				}
				rewound, err := redoOnlyLog.RecordCountRewind(recordCount)
				if err != nil || rewound.StateHashBytes() != hashes[recordCount] {
					t.Fatalf("rewind to %d: %v", recordCount, err)
				}
			}
			for checkpointIndex, checkpoint := range redoOnlyLog.Checkpoints {
				fromCheckpoint, err := redoOnlyLog.CheckpointReplay(checkpointIndex, last)
				if err != nil || fromCheckpoint.StateHashBytes() != hashes[last] {
					t.Fatalf("replay from checkpoint %d at %d: %v", checkpointIndex, checkpoint.RecordCount, err)
				}
			}
			buildDriver, _ := FilelogDriverCreate(empty)
			built, err := FilelogRedoUndoLogBuild(redoOnlyLog, buildDriver)
			if err != nil {
				t.Fatal(err)
			}
			builtEncoded, _ := FilelogRedoUndoLogEncode(built)
			recordedEncoded, _ := FilelogRedoUndoLogEncode(redoUndoLog)
			if !bytes.Equal(builtEncoded, recordedEncoded) || buildDriver.StateHashBytes() != hashes[last] {
				t.Fatal("the redo/undo log built from the redo-only log differs from the recorded one")
			}
		})
	}
}

func TestFilelogRedoUndoLogPlayConflict(t *testing.T) {
	driver := filelogTestDriver(t)
	var log FilelogRedoUndoLog
	if err := log.OperationRecord(driver, FilelogOperation{Kind: FilelogOperationKindFileBytesAppend, FileBytesAppend: FilelogOperationFileBytesAppend{PathText: "/log.bin", Bytes: []byte{1}}}); err != nil {
		t.Fatal(err)
	}
	if err := log.OperationBackwardPlay(driver); err != nil {
		t.Fatal(err)
	}
	// Another writer changes the file, so the recorded append no longer fits.
	if _, err := driver.OperationApply(FilelogOperation{Kind: FilelogOperationKindFileBytesAppend, FileBytesAppend: FilelogOperationFileBytesAppend{PathText: "/log.bin", Bytes: []byte{2}}}); err != nil {
		t.Fatal(err)
	}
	before := driver.StateHashBytes()
	if err := log.OperationForwardPlay(driver); err == nil || driver.StateHashBytes() != before || log.AppliedRecordCount != 0 {
		t.Fatalf("forward play on a changed file: %v", err)
	}
}
