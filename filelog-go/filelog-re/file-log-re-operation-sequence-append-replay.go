package filelogre

import (
	"fmt"

	filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"
)

// OperationApplyAppend applies an operation to the driver and appends it as
// it was given, so the sequence grows from the empty tree as the tree changes.
func (sequence *FileLogReOperationSequence) OperationApplyAppend(driver *filelogdriver.FileLogDriver, operation FileLogReOperation) error {
	if err := FileLogReOperationApply(driver, operation); err != nil {
		return err
	}
	sequence.Operations = append(sequence.Operations, operation)
	return nil
}

// FileTreeAtOperationIndexAppend adds the driver's file tree at the end of
// the sequence. The driver must hold the tree after every operation.
func (sequence *FileLogReOperationSequence) FileTreeAtOperationIndexAppend(driver *filelogdriver.FileLogDriver) {
	sequence.FileTreesAtOperationIndex = append(sequence.FileTreesAtOperationIndex, FileLogFileTreeAtOperationIndex{
		OperationIndex: len(sequence.Operations),
		FileTree:       driver.FileTreeCopy(),
	})
}

// EmptyReplay returns a driver holding the tree after the first
// operationCount operations, replayed from the empty tree.
func (sequence FileLogReOperationSequence) EmptyReplay(operationCount int) (*filelogdriver.FileLogDriver, error) {
	driver, err := filelogdriver.FileLogDriverCreate(filelogdriver.FileLogFileTreeEmptyCreate())
	if err != nil {
		return nil, err
	}
	return driver, sequence.operationsReplay(driver, 0, operationCount)
}

// FileTreeAtOperationIndexReplay returns a driver holding the tree after the
// first operationCount operations, replayed from FileTreesAtOperationIndex[treeIndex].
func (sequence FileLogReOperationSequence) FileTreeAtOperationIndexReplay(treeIndex, operationCount int) (*filelogdriver.FileLogDriver, error) {
	if treeIndex < 0 || treeIndex >= len(sequence.FileTreesAtOperationIndex) {
		return nil, fmt.Errorf("%w: no file tree %d", filelogdriver.FileLogOperationInvalidError, treeIndex)
	}
	treeAtIndex := sequence.FileTreesAtOperationIndex[treeIndex]
	if operationCount < treeAtIndex.OperationIndex {
		return nil, fmt.Errorf("%w: file tree %d is after operation %d", filelogdriver.FileLogOperationInvalidError, treeIndex, operationCount)
	}
	driver, err := filelogdriver.FileLogDriverCreate(treeAtIndex.FileTree)
	if err != nil {
		return nil, err
	}
	return driver, sequence.operationsReplay(driver, treeAtIndex.OperationIndex, operationCount)
}

// OperationCountRewind returns a driver holding the tree after the first
// operationCount operations, replayed from the nearest file tree before it.
func (sequence FileLogReOperationSequence) OperationCountRewind(operationCount int) (*filelogdriver.FileLogDriver, error) {
	for treeIndex := len(sequence.FileTreesAtOperationIndex) - 1; treeIndex >= 0; treeIndex-- {
		if sequence.FileTreesAtOperationIndex[treeIndex].OperationIndex <= operationCount {
			return sequence.FileTreeAtOperationIndexReplay(treeIndex, operationCount)
		}
	}
	return sequence.EmptyReplay(operationCount)
}

// operationsReplay applies operations firstIndex up to endIndex to the driver.
func (sequence FileLogReOperationSequence) operationsReplay(driver *filelogdriver.FileLogDriver, firstIndex, endIndex int) error {
	if firstIndex < 0 || endIndex > len(sequence.Operations) || firstIndex > endIndex {
		return fmt.Errorf("%w: operations %d to %d are not in a sequence of %d", filelogdriver.FileLogOperationInvalidError, firstIndex, endIndex, len(sequence.Operations))
	}
	for operationIndex, operation := range sequence.Operations[firstIndex:endIndex] {
		if err := FileLogReOperationApply(driver, operation); err != nil {
			return fmt.Errorf("operation %d: %w", firstIndex+operationIndex, err)
		}
	}
	return nil
}
