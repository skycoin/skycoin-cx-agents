package filelogjournal

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// OperationRecord applies an operation to the driver and adds its record
// after the applied ones, dropping the records that were played backward.
func (log *FilelogRedoUndoLog) OperationRecord(driver *FilelogDriver, operation FilelogOperation) error {
	record, err := driver.OperationApply(operation)
	if err != nil {
		return err
	}
	log.Records = append(log.Records[:log.AppliedRecordCount], record)
	log.AppliedRecordCount++
	return nil
}

// OperationForwardPlay applies the next record's operation, or returns a
// conflict and changes nothing when the driver is not in its prior state.
func (log *FilelogRedoUndoLog) OperationForwardPlay(driver *FilelogDriver) error {
	if log.AppliedRecordCount >= len(log.Records) {
		return fmt.Errorf("%w: every record is applied", FilelogOperationInvalidError)
	}
	record := log.Records[log.AppliedRecordCount]
	captured, err := driver.OperationInverseCapture(record.Operation)
	if err != nil {
		return err
	}
	if !filelogOperationsEqual(captured.Operation, record.Operation) || !filelogOperationsEqual(captured.Inverse, record.Inverse) {
		return fmt.Errorf("%w: record %d was made on another state", FilelogOperationConflictError, log.AppliedRecordCount)
	}
	driver.capturedOperationMutate(record.Operation)
	log.AppliedRecordCount++
	return nil
}

// OperationBackwardPlay applies the last applied record's inverse, or
// returns a conflict and changes nothing when the driver is not as it left.
func (log *FilelogRedoUndoLog) OperationBackwardPlay(driver *FilelogDriver) error {
	if log.AppliedRecordCount <= 0 {
		return fmt.Errorf("%w: no record is applied", FilelogOperationInvalidError)
	}
	record := log.Records[log.AppliedRecordCount-1]
	captured, err := driver.OperationInverseCapture(record.Inverse)
	if err != nil {
		return err
	}
	if !filelogOperationsEqual(captured.Operation, record.Inverse) {
		return fmt.Errorf("%w: record %d was undone on another state", FilelogOperationConflictError, log.AppliedRecordCount-1)
	}
	driver.capturedOperationMutate(record.Inverse)
	log.AppliedRecordCount--
	return nil
}

// filelogOperationsEqual compares the JSON forms, where an empty slice and
// a nil one are the same.
func filelogOperationsEqual(left, right FilelogOperation) bool {
	leftEncoded, leftErr := json.Marshal(left)
	rightEncoded, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && bytes.Equal(leftEncoded, rightEncoded)
}
