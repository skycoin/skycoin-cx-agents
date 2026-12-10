package filelog

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// OperationApplyAppend applies an operation to the driver and appends its
// pair after the applied ones, dropping the pairs that were played backward.
func (sequence *FileLogUnOperationPairSequence) OperationApplyAppend(driver *FileLogDriver, operation FileLogOperation) error {
	pair, err := driver.OperationApply(operation)
	if err != nil {
		return err
	}
	sequence.Pairs = append(sequence.Pairs[:sequence.AppliedPairCount], pair)
	sequence.AppliedPairCount++
	return nil
}

// OperationForwardPlay applies the Redo of the next pair, or returns a
// conflict and changes nothing when the driver is not in its prior state.
func (sequence *FileLogUnOperationPairSequence) OperationForwardPlay(driver *FileLogDriver) error {
	if sequence.AppliedPairCount >= len(sequence.Pairs) {
		return fmt.Errorf("%w: every pair is applied", FileLogOperationInvalidError)
	}
	pair := sequence.Pairs[sequence.AppliedPairCount]
	captured, err := driver.UnOperationPairCapture(pair.Redo)
	if err != nil {
		return err
	}
	if !fileLogOperationsEqual(captured.Redo, pair.Redo) || !fileLogOperationsEqual(captured.Undo, pair.Undo) {
		return fmt.Errorf("%w: pair %d was made on another tree", FileLogOperationConflictError, sequence.AppliedPairCount)
	}
	driver.capturedOperationMutate(pair.Redo)
	sequence.AppliedPairCount++
	return nil
}

// OperationBackwardPlay applies the Undo of the newest applied pair, or
// returns a conflict and changes nothing when the driver is not as it left.
func (sequence *FileLogUnOperationPairSequence) OperationBackwardPlay(driver *FileLogDriver) error {
	if sequence.AppliedPairCount <= 0 {
		return fmt.Errorf("%w: no pair is applied", FileLogOperationInvalidError)
	}
	pair := sequence.Pairs[sequence.AppliedPairCount-1]
	captured, err := driver.UnOperationPairCapture(pair.Undo)
	if err != nil {
		return err
	}
	if !fileLogOperationsEqual(captured.Redo, pair.Undo) {
		return fmt.Errorf("%w: pair %d is undone on another tree", FileLogOperationConflictError, sequence.AppliedPairCount-1)
	}
	driver.capturedOperationMutate(pair.Undo)
	sequence.AppliedPairCount--
	return nil
}

// fileLogOperationsEqual compares the JSON forms, where an empty slice and
// a nil one are the same.
func fileLogOperationsEqual(left, right FileLogOperation) bool {
	leftEncoded, leftErr := json.Marshal(left)
	rightEncoded, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && bytes.Equal(leftEncoded, rightEncoded)
}
