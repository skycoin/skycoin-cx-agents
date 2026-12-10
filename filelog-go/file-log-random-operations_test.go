package filelog

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// fileLogTestRandomOperation returns a random operation in redo-only form,
// built from what the driver holds. It may conflict, as a real caller's can.
func fileLogTestRandomOperation(random *rand.Rand, driver *FileLogDriver) FileLogOperation {
	var files, directories []FileLogPathText
	for entryPath, entry := range driver.fileTree.Entries {
		if entry.Directory {
			directories = append(directories, entryPath)
		} else {
			files = append(files, entryPath)
		}
	}
	slices.Sort(files)
	slices.Sort(directories)
	childPath := func() FileLogPathText {
		parent := directories[random.IntN(len(directories))]
		return FileLogPathText(fmt.Sprintf("%s%c", fileLogDirectoryPrefix(parent), 'a'+random.IntN(5)))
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
	permission := FileLogPermissionCode(random.IntN(0o1000))
	if len(files) == 0 || random.IntN(6) == 0 {
		if random.IntN(3) == 0 {
			created := FileLogDirectorySnapshot{PermissionCode: permission}
			if random.IntN(2) == 0 {
				created.Entries = []FileLogDirectoryEntry{
					{RelativePathText: "inner", Directory: true, PermissionCode: 0o755},
					{RelativePathText: "inner/file", PermissionCode: 0o644, Bytes: randomText()},
				}
			}
			return FileLogOperation{Kind: FileLogOperationKindDirectoryCreate, DirectoryCreate: FileLogOperationDirectoryCreate{PathText: childPath(), CreatedDirectory: created}}
		}
		return FileLogOperation{Kind: FileLogOperationKindFileCreate, FileCreate: FileLogOperationFileCreate{PathText: childPath(), CreatedFile: FileLogFileSnapshot{Bytes: randomText(), PermissionCode: permission}}}
	}
	file := files[random.IntN(len(files))]
	content := driver.fileTree.Entries[file].Bytes
	switch random.IntN(9) {
	case 0:
		return FileLogOperation{Kind: FileLogOperationKindFileMove, FileMove: FileLogOperationFileMove{SourcePathText: file, TargetPathText: childPath()}}
	case 1:
		return FileLogOperation{Kind: FileLogOperationKindFileTextDeltaApply, FileTextDeltaApply: FileLogOperationFileTextDeltaApply{PathText: file, Hunks: FileLogTextDeltaHunksCompute(content, randomText())}}
	case 2:
		return FileLogOperation{Kind: FileLogOperationKindFileBytesAppend, FileBytesAppend: FileLogOperationFileBytesAppend{PathText: file, Bytes: randomBytes(16)}}
	case 3:
		return FileLogOperation{Kind: FileLogOperationKindFileBytesInsert, FileBytesInsert: FileLogOperationFileBytesInsert{PathText: file, OffsetIndex: random.IntN(len(content) + 1), Bytes: randomBytes(16)}}
	case 4:
		offset := random.IntN(len(content) + 1)
		return FileLogOperation{Kind: FileLogOperationKindFileBytesRemove, FileBytesRemove: FileLogOperationFileBytesRemove{PathText: file, OffsetIndex: offset, RemovedByteCount: random.IntN(len(content) - offset + 1)}}
	case 5:
		return FileLogOperation{Kind: FileLogOperationKindFileRemove, FileRemove: FileLogOperationFileRemove{PathText: file}}
	case 6:
		return FileLogOperation{Kind: FileLogOperationKindDirectoryRemove, DirectoryRemove: FileLogOperationDirectoryRemove{PathText: directories[random.IntN(len(directories))]}}
	case 7:
		every := append(files, directories...)
		return FileLogOperation{Kind: FileLogOperationKindFileModeSet, FileModeSet: FileLogOperationFileModeSet{PathText: every[random.IntN(len(every))], PermissionCode: permission}}
	}
	return FileLogOperation{Kind: FileLogOperationKindFileMove, FileMove: FileLogOperationFileMove{SourcePathText: file, TargetPathText: files[random.IntN(len(files))]}}
}

// TestFileLogRandomOperations applies random operations in both sequences, then
// checks backward and forward play, replay, rewind and the rebuild.
func TestFileLogRandomOperations(t *testing.T) {
	for seed := range uint64(40) {
		t.Run(fmt.Sprint("seed", seed), func(t *testing.T) {
			random := rand.New(rand.NewPCG(seed, 1))
			empty := FileLogFileTreeEmptyCreate()
			unDriver, _ := FileLogDriverCreate(empty)
			reDriver, _ := FileLogDriverCreate(empty)
			var unSequence FileLogUnOperationPairSequence
			var reSequence FileLogReOperationSequence
			hashes := [][sha256.Size]byte{unDriver.FileTreeHashBytes()}
			kinds := map[FileLogOperationKind]bool{}
			for range 300 {
				operation := fileLogTestRandomOperation(random, unDriver)
				if err := unSequence.OperationApplyAppend(unDriver, operation); err != nil {
					continue
				}
				if err := reSequence.OperationApplyAppend(reDriver, operation); err != nil {
					t.Fatal("Re sequence refused what the Un sequence took:", err)
				}
				kinds[operation.Kind] = true
				hashes = append(hashes, unDriver.FileTreeHashBytes())
				if random.IntN(25) == 0 {
					reSequence.FileTreeAtOperationIndexAppend(reDriver)
				}
			}
			if len(kinds) != 10 {
				t.Fatalf("only %d of the 10 kinds were applied", len(kinds))
			}
			last := len(hashes) - 1
			t.Logf("%d operations applied, %d file trees", last, len(reSequence.FileTreesAtOperationIndex))
			if reDriver.FileTreeHashBytes() != hashes[last] {
				t.Fatal("the two logs' drivers differ")
			}
			for step := last; step > 0; step-- {
				if err := unSequence.OperationBackwardPlay(unDriver); err != nil {
					t.Fatalf("backward from %d: %v", step, err)
				}
				if unDriver.FileTreeHashBytes() != hashes[step-1] {
					t.Fatalf("backward to %d gave another state", step-1)
				}
			}
			for step := 1; step <= last; step++ {
				if err := unSequence.OperationForwardPlay(unDriver); err != nil {
					t.Fatalf("forward to %d: %v", step, err)
				}
				if unDriver.FileTreeHashBytes() != hashes[step] {
					t.Fatalf("forward to %d gave another state", step)
				}
			}
			for _, operationCount := range []int{0, last / 3, last / 2, last} {
				fromEmpty, err := reSequence.EmptyReplay(operationCount)
				if err != nil || fromEmpty.FileTreeHashBytes() != hashes[operationCount] {
					t.Fatalf("replay from empty to %d: %v", operationCount, err)
				}
				rewound, err := reSequence.OperationCountRewind(operationCount)
				if err != nil || rewound.FileTreeHashBytes() != hashes[operationCount] {
					t.Fatalf("rewind to %d: %v", operationCount, err)
				}
			}
			for treeIndex, treeAtIndex := range reSequence.FileTreesAtOperationIndex {
				fromTree, err := reSequence.FileTreeAtOperationIndexReplay(treeIndex, last)
				if err != nil || fromTree.FileTreeHashBytes() != hashes[last] {
					t.Fatalf("replay from treeAtIndex %d at %d: %v", treeIndex, treeAtIndex.OperationIndex, err)
				}
			}
			buildDriver, _ := FileLogDriverCreate(empty)
			built, err := FileLogUnOperationPairSequenceBuild(reSequence, buildDriver)
			if err != nil {
				t.Fatal(err)
			}
			builtEncoded, _ := FileLogUnOperationPairSequenceEncode(built)
			appendedEncoded, _ := FileLogUnOperationPairSequenceEncode(unSequence)
			if !bytes.Equal(builtEncoded, appendedEncoded) || buildDriver.FileTreeHashBytes() != hashes[last] {
				t.Fatal("the Un sequence built from the Re sequence differs from the appended one")
			}
		})
	}
}

func TestFileLogRedoUndoLogPlayConflict(t *testing.T) {
	driver := fileLogTestDriver(t)
	var unSequence FileLogUnOperationPairSequence
	if err := unSequence.OperationApplyAppend(driver, FileLogOperation{Kind: FileLogOperationKindFileBytesAppend, FileBytesAppend: FileLogOperationFileBytesAppend{PathText: "/log.bin", Bytes: []byte{1}}}); err != nil {
		t.Fatal(err)
	}
	if err := unSequence.OperationBackwardPlay(driver); err != nil {
		t.Fatal(err)
	}
	// Another writer changes the file, so the appended operation no longer fits.
	if _, err := driver.OperationApply(FileLogOperation{Kind: FileLogOperationKindFileBytesAppend, FileBytesAppend: FileLogOperationFileBytesAppend{PathText: "/log.bin", Bytes: []byte{2}}}); err != nil {
		t.Fatal(err)
	}
	before := driver.FileTreeHashBytes()
	if err := unSequence.OperationForwardPlay(driver); err == nil || driver.FileTreeHashBytes() != before || unSequence.AppliedPairCount != 0 {
		t.Fatalf("forward play on a changed file: %v", err)
	}
}
