package filelog

import "fmt"

// OperationApplyAppend applies an operation to the driver and appends it as
// it was given, so the sequence grows from the empty tree as the tree changes.
func (sequence *FileLogReOperationSequence) OperationApplyAppend(driver *FileLogDriver, operation FileLogOperation) error {
	if _, err := driver.OperationApply(operation); err != nil {
		return err
	}
	sequence.Operations = append(sequence.Operations, operation)
	return nil
}

// FileTreeAtOperationIndexAppend adds the driver's file tree at the end of
// the sequence. The driver must hold the tree after every operation.
func (sequence *FileLogReOperationSequence) FileTreeAtOperationIndexAppend(driver *FileLogDriver) {
	sequence.FileTreesAtOperationIndex = append(sequence.FileTreesAtOperationIndex, FileLogFileTreeAtOperationIndex{
		OperationIndex: len(sequence.Operations),
		FileTree:       driver.FileTreeCopy(),
	})
}

// EmptyReplay returns a driver holding the tree after the first
// operationCount operations, replayed from the empty tree.
func (sequence FileLogReOperationSequence) EmptyReplay(operationCount int) (*FileLogDriver, error) {
	driver, err := FileLogDriverCreate(FileLogFileTreeEmptyCreate())
	if err != nil {
		return nil, err
	}
	return driver, sequence.operationsReplay(driver, 0, operationCount)
}

// FileTreeAtOperationIndexReplay returns a driver holding the tree after the
// first operationCount operations, replayed from FileTreesAtOperationIndex[treeIndex].
func (sequence FileLogReOperationSequence) FileTreeAtOperationIndexReplay(treeIndex, operationCount int) (*FileLogDriver, error) {
	if treeIndex < 0 || treeIndex >= len(sequence.FileTreesAtOperationIndex) {
		return nil, fmt.Errorf("%w: no file tree %d", FileLogOperationInvalidError, treeIndex)
	}
	treeAtIndex := sequence.FileTreesAtOperationIndex[treeIndex]
	if operationCount < treeAtIndex.OperationIndex {
		return nil, fmt.Errorf("%w: file tree %d is after operation %d", FileLogOperationInvalidError, treeIndex, operationCount)
	}
	driver, err := FileLogDriverCreate(treeAtIndex.FileTree)
	if err != nil {
		return nil, err
	}
	return driver, sequence.operationsReplay(driver, treeAtIndex.OperationIndex, operationCount)
}

// OperationCountRewind returns a driver holding the tree after the first
// operationCount operations, replayed from the nearest file tree before it.
func (sequence FileLogReOperationSequence) OperationCountRewind(operationCount int) (*FileLogDriver, error) {
	for treeIndex := len(sequence.FileTreesAtOperationIndex) - 1; treeIndex >= 0; treeIndex-- {
		if sequence.FileTreesAtOperationIndex[treeIndex].OperationIndex <= operationCount {
			return sequence.FileTreeAtOperationIndexReplay(treeIndex, operationCount)
		}
	}
	return sequence.EmptyReplay(operationCount)
}

// operationsReplay applies operations firstIndex up to endIndex to the driver.
func (sequence FileLogReOperationSequence) operationsReplay(driver *FileLogDriver, firstIndex, endIndex int) error {
	if firstIndex < 0 || endIndex > len(sequence.Operations) || firstIndex > endIndex {
		return fmt.Errorf("%w: operations %d to %d are not in a sequence of %d", FileLogOperationInvalidError, firstIndex, endIndex, len(sequence.Operations))
	}
	for operationIndex, operation := range sequence.Operations[firstIndex:endIndex] {
		if _, err := driver.OperationApply(operation); err != nil {
			return fmt.Errorf("operation %d: %w", firstIndex+operationIndex, err)
		}
	}
	return nil
}

// FileLogUnOperationPairSequenceBuild replays a Re sequence on a driver at its
// starting tree and returns the applied Un pairs. The driver ends at the last tree.
func FileLogUnOperationPairSequenceBuild(redoOnlySequence FileLogReOperationSequence, driver *FileLogDriver) (FileLogUnOperationPairSequence, error) {
	pairSequence := FileLogUnOperationPairSequence{Pairs: make([]FileLogUnOperationPair, 0, len(redoOnlySequence.Operations))}
	for operationIndex, operation := range redoOnlySequence.Operations {
		if err := pairSequence.OperationApplyAppend(driver, operation); err != nil {
			return FileLogUnOperationPairSequence{}, fmt.Errorf("operation %d: %w", operationIndex, err)
		}
	}
	return pairSequence, nil
}
