package filelog

import (
	"encoding/json"
	"fmt"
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

// FileLogUnOperationPairSequenceEncode returns the JSON form of a Un pair
// sequence, for disk. It fails on an unknown kind or an applied count past the end.
func FileLogUnOperationPairSequenceEncode(sequence FileLogUnOperationPairSequence) ([]byte, error) {
	if err := sequence.appliedPairCountCheck(); err != nil {
		return nil, err
	}
	return json.Marshal(sequence)
}

// FileLogUnOperationPairSequenceDecode reads a pair sequence from its
// JSON form.
func FileLogUnOperationPairSequenceDecode(encoded []byte) (FileLogUnOperationPairSequence, error) {
	var sequence FileLogUnOperationPairSequence
	if err := json.Unmarshal(encoded, &sequence); err != nil {
		return FileLogUnOperationPairSequence{}, err
	}
	return sequence, sequence.appliedPairCountCheck()
}

// fileTreesAtOperationIndexCheck fails unless the file trees are in
// operation order, within the sequence, and well formed.
func (sequence FileLogReOperationSequence) fileTreesAtOperationIndexCheck() error {
	previousIndex := 0
	for treeIndex, treeAtIndex := range sequence.FileTreesAtOperationIndex {
		if treeAtIndex.OperationIndex < previousIndex || treeAtIndex.OperationIndex > len(sequence.Operations) {
			return fmt.Errorf("%w: file tree %d at operation %d is out of order", FileLogOperationInvalidError, treeIndex, treeAtIndex.OperationIndex)
		}
		if err := treeAtIndex.FileTree.EntriesCheck(); err != nil {
			return fmt.Errorf("file tree %d: %w", treeIndex, err)
		}
		previousIndex = treeAtIndex.OperationIndex
	}
	return nil
}

func (sequence FileLogUnOperationPairSequence) appliedPairCountCheck() error {
	if sequence.AppliedPairCount < 0 || sequence.AppliedPairCount > len(sequence.Pairs) {
		return fmt.Errorf("%w: %d applied pairs in a sequence of %d", FileLogOperationInvalidError, sequence.AppliedPairCount, len(sequence.Pairs))
	}
	return nil
}
