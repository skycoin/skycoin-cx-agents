package filelogjournal

import (
	"encoding/json"
	"fmt"
)

// FilelogRedoOnlyLogEncode returns the JSON form of a redo-only log, for
// disk. It fails on a record of unknown kind or a misplaced checkpoint.
func FilelogRedoOnlyLogEncode(log FilelogRedoOnlyLog) ([]byte, error) {
	if err := log.checkpointsCheck(); err != nil {
		return nil, err
	}
	return json.Marshal(log)
}

// FilelogRedoOnlyLogDecode reads a redo-only log from its JSON form.
func FilelogRedoOnlyLogDecode(encoded []byte) (FilelogRedoOnlyLog, error) {
	var log FilelogRedoOnlyLog
	if err := json.Unmarshal(encoded, &log); err != nil {
		return FilelogRedoOnlyLog{}, err
	}
	return log, log.checkpointsCheck()
}

// FilelogRedoUndoLogEncode returns the JSON form of a redo/undo log, for
// disk. It fails on a record of unknown kind or an applied count past the end.
func FilelogRedoUndoLogEncode(log FilelogRedoUndoLog) ([]byte, error) {
	if err := log.appliedRecordCountCheck(); err != nil {
		return nil, err
	}
	return json.Marshal(log)
}

// FilelogRedoUndoLogDecode reads a redo/undo log from its JSON form.
func FilelogRedoUndoLogDecode(encoded []byte) (FilelogRedoUndoLog, error) {
	var log FilelogRedoUndoLog
	if err := json.Unmarshal(encoded, &log); err != nil {
		return FilelogRedoUndoLog{}, err
	}
	return log, log.appliedRecordCountCheck()
}

// checkpointsCheck fails unless the checkpoints are in record order and
// within the log.
func (log FilelogRedoOnlyLog) checkpointsCheck() error {
	previousCount := 0
	for checkpointIndex, checkpoint := range log.Checkpoints {
		if checkpoint.RecordCount < previousCount || checkpoint.RecordCount > len(log.Records) {
			return fmt.Errorf("%w: checkpoint %d at record %d is out of order", FilelogOperationInvalidError, checkpointIndex, checkpoint.RecordCount)
		}
		previousCount = checkpoint.RecordCount
	}
	return nil
}

func (log FilelogRedoUndoLog) appliedRecordCountCheck() error {
	if log.AppliedRecordCount < 0 || log.AppliedRecordCount > len(log.Records) {
		return fmt.Errorf("%w: %d applied records in a log of %d", FilelogOperationInvalidError, log.AppliedRecordCount, len(log.Records))
	}
	return nil
}
