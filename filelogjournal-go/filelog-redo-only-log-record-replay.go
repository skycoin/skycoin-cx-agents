package filelogjournal

import "fmt"

// OperationRecord applies an operation to the driver and adds it to the log
// as it was given, so the log grows from empty as the file system changes.
func (log *FilelogRedoOnlyLog) OperationRecord(driver *FilelogDriver, operation FilelogOperation) error {
	if _, err := driver.OperationApply(operation); err != nil {
		return err
	}
	log.Records = append(log.Records, FilelogRedoOnlyRecord{Operation: operation})
	return nil
}

// CheckpointRecord adds a checkpoint of the driver, which must hold the
// state after every record of the log.
func (log *FilelogRedoOnlyLog) CheckpointRecord(driver *FilelogDriver) error {
	rootDirectory, err := driver.DirectorySnapshotCapture(FilelogPathRootText)
	if err != nil {
		return err
	}
	log.Checkpoints = append(log.Checkpoints, FilelogRedoOnlyCheckpoint{RecordCount: len(log.Records), RootDirectory: rootDirectory})
	return nil
}

// EmptyReplay returns a driver holding the state after the first
// recordCount records, replayed from the empty root.
func (log FilelogRedoOnlyLog) EmptyReplay(recordCount int) (*FilelogDriver, error) {
	driver, err := FilelogDriverCreate(FilelogDirectorySnapshot{PermissionCode: FilelogPermissionCodeRootDefault})
	if err != nil {
		return nil, err
	}
	return driver, log.recordsReplay(driver, 0, recordCount)
}

// CheckpointReplay returns a driver holding the state after the first
// recordCount records, replayed from the checkpoint at checkpointIndex.
func (log FilelogRedoOnlyLog) CheckpointReplay(checkpointIndex, recordCount int) (*FilelogDriver, error) {
	if checkpointIndex < 0 || checkpointIndex >= len(log.Checkpoints) {
		return nil, fmt.Errorf("%w: no checkpoint %d", FilelogOperationInvalidError, checkpointIndex)
	}
	checkpoint := log.Checkpoints[checkpointIndex]
	if recordCount < checkpoint.RecordCount {
		return nil, fmt.Errorf("%w: checkpoint %d is after record %d", FilelogOperationInvalidError, checkpointIndex, recordCount)
	}
	driver, err := FilelogDriverCreate(checkpoint.RootDirectory)
	if err != nil {
		return nil, err
	}
	return driver, log.recordsReplay(driver, checkpoint.RecordCount, recordCount)
}

// RecordCountRewind returns a driver holding the state after the first
// recordCount records, replayed from the last checkpoint at or before it.
func (log FilelogRedoOnlyLog) RecordCountRewind(recordCount int) (*FilelogDriver, error) {
	for checkpointIndex := len(log.Checkpoints) - 1; checkpointIndex >= 0; checkpointIndex-- {
		if log.Checkpoints[checkpointIndex].RecordCount <= recordCount {
			return log.CheckpointReplay(checkpointIndex, recordCount)
		}
	}
	return log.EmptyReplay(recordCount)
}

// recordsReplay applies records firstIndex up to endIndex to the driver.
func (log FilelogRedoOnlyLog) recordsReplay(driver *FilelogDriver, firstIndex, endIndex int) error {
	if firstIndex < 0 || endIndex > len(log.Records) || firstIndex > endIndex {
		return fmt.Errorf("%w: records %d to %d are not in a log of %d", FilelogOperationInvalidError, firstIndex, endIndex, len(log.Records))
	}
	for recordIndex, record := range log.Records[firstIndex:endIndex] {
		if _, err := driver.OperationApply(record.Operation); err != nil {
			return fmt.Errorf("record %d: %w", firstIndex+recordIndex, err)
		}
	}
	return nil
}

// FilelogRedoUndoLogBuild replays a redo-only log on a driver holding the
// state the log starts from, and returns the redo/undo log of the same
// operations, all applied. The driver ends in the state after the last one.
func FilelogRedoUndoLogBuild(redoOnlyLog FilelogRedoOnlyLog, driver *FilelogDriver) (FilelogRedoUndoLog, error) {
	redoUndoLog := FilelogRedoUndoLog{Records: make([]FilelogRedoUndoRecord, 0, len(redoOnlyLog.Records))}
	for recordIndex, record := range redoOnlyLog.Records {
		if err := redoUndoLog.OperationRecord(driver, record.Operation); err != nil {
			return FilelogRedoUndoLog{}, fmt.Errorf("record %d: %w", recordIndex, err)
		}
	}
	return redoUndoLog, nil
}
