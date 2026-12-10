package filelogre

import (
	"encoding/json"
	"fmt"

	filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"
)

// FileLogReOperationSequenceEncode returns the JSON form of a Re
// sequence, for disk. It fails on an unknown kind or a misplaced file tree.
func FileLogReOperationSequenceEncode(sequence FileLogReOperationSequence) ([]byte, error) {
	if err := sequence.fileTreesAtOperationIndexCheck(); err != nil {
		return nil, err
	}
	return json.Marshal(sequence)
}

// FileLogReOperationSequenceDecode reads a Re sequence from its
// JSON form.
func FileLogReOperationSequenceDecode(encoded []byte) (FileLogReOperationSequence, error) {
	var sequence FileLogReOperationSequence
	if err := json.Unmarshal(encoded, &sequence); err != nil {
		return FileLogReOperationSequence{}, err
	}
	return sequence, sequence.fileTreesAtOperationIndexCheck()
}

// fileTreesAtOperationIndexCheck fails unless the file trees are in
// operation order, within the sequence, and well formed.
func (sequence FileLogReOperationSequence) fileTreesAtOperationIndexCheck() error {
	previousIndex := 0
	for treeIndex, treeAtIndex := range sequence.FileTreesAtOperationIndex {
		if treeAtIndex.OperationIndex < previousIndex || treeAtIndex.OperationIndex > len(sequence.Operations) {
			return fmt.Errorf("%w: file tree %d at operation %d is out of order", filelogdriver.FileLogOperationInvalidError, treeIndex, treeAtIndex.OperationIndex)
		}
		if err := treeAtIndex.FileTree.EntriesCheck(); err != nil {
			return fmt.Errorf("file tree %d: %w", treeIndex, err)
		}
		previousIndex = treeAtIndex.OperationIndex
	}
	return nil
}
