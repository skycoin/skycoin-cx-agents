package filelogjournal

import (
	"bytes"
	"fmt"
	"path"
	"slices"
	"strings"
)

// OperationInverseCapture checks an operation against the driver without
// changing it. It returns the operation holding what it would destroy, and
// its inverse. Destroyed state the operation already holds must match.
func (driver *FilelogDriver) OperationInverseCapture(operation FilelogOperation) (FilelogRedoUndoRecord, error) {
	switch operation.Kind {
	case FilelogOperationKindFileCreate:
		return driver.fileCreateCapture(operation.FileCreate)
	case FilelogOperationKindFileMove:
		return driver.fileMoveCapture(operation.FileMove)
	case FilelogOperationKindFileTextDeltaApply:
		return driver.fileTextDeltaApplyCapture(operation.FileTextDeltaApply)
	case FilelogOperationKindFileBytesAppend:
		return driver.fileBytesAppendCapture(operation.FileBytesAppend)
	case FilelogOperationKindFileBytesInsert:
		return driver.fileBytesInsertCapture(operation.FileBytesInsert)
	case FilelogOperationKindFileBytesRemove:
		return driver.fileBytesRemoveCapture(operation.FileBytesRemove)
	case FilelogOperationKindFileRemove:
		return driver.fileRemoveCapture(operation.FileRemove)
	case FilelogOperationKindDirectoryCreate:
		return driver.directoryCreateCapture(operation.DirectoryCreate)
	case FilelogOperationKindDirectoryRemove:
		return driver.directoryRemoveCapture(operation.DirectoryRemove)
	case FilelogOperationKindFileModeSet:
		return driver.fileModeSetCapture(operation.FileModeSet)
	}
	return FilelogRedoUndoRecord{}, fmt.Errorf("%w: unknown operation kind %d", FilelogOperationInvalidError, int(operation.Kind))
}

// newEntryCheck fails unless entryPath is a clean absolute path that does
// not exist, in a directory that does.
func (driver *FilelogDriver) newEntryCheck(entryPath FilelogPathText) error {
	if err := entryPath.AbsoluteCleanCheck(); err != nil {
		return err
	}
	if _, found := driver.entries[entryPath]; found {
		return fmt.Errorf("%w: %s exists", FilelogOperationConflictError, entryPath)
	}
	if parent, found := driver.entries[FilelogPathText(path.Dir(string(entryPath)))]; !found || !parent.Directory {
		return fmt.Errorf("%w: the directory of %s does not exist", FilelogOperationConflictError, entryPath)
	}
	return nil
}

// fileEntryRead returns the file at filePath, which must be a clean
// absolute path.
func (driver *FilelogDriver) fileEntryRead(filePath FilelogPathText) (FilelogDriverEntry, error) {
	if err := filePath.AbsoluteCleanCheck(); err != nil {
		return FilelogDriverEntry{}, err
	}
	entry, found := driver.entries[filePath]
	if !found || entry.Directory {
		return FilelogDriverEntry{}, fmt.Errorf("%w: %s is not a file", FilelogOperationConflictError, filePath)
	}
	return entry, nil
}

func (driver *FilelogDriver) fileCreateCapture(create FilelogOperationFileCreate) (FilelogRedoUndoRecord, error) {
	if err := driver.newEntryCheck(create.PathText); err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	if err := create.CreatedFile.PermissionCode.RangeCheck(); err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	createdFile := create.CreatedFile
	return FilelogRedoUndoRecord{
		Operation: FilelogOperation{Kind: FilelogOperationKindFileCreate, FileCreate: create},
		Inverse:   FilelogOperation{Kind: FilelogOperationKindFileRemove, FileRemove: FilelogOperationFileRemove{PathText: create.PathText, RemovedFile: &createdFile}},
	}, nil
}

func (driver *FilelogDriver) fileMoveCapture(move FilelogOperationFileMove) (FilelogRedoUndoRecord, error) {
	if err := move.TargetPathText.AbsoluteCleanCheck(); err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	if move.SourcePathText == move.TargetPathText {
		return FilelogRedoUndoRecord{}, fmt.Errorf("%w: %s moves onto itself", FilelogOperationInvalidError, move.SourcePathText)
	}
	if _, err := driver.fileEntryRead(move.SourcePathText); err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	if move.SourceReplacementFile != nil {
		if err := move.SourceReplacementFile.PermissionCode.RangeCheck(); err != nil {
			return FilelogRedoUndoRecord{}, err
		}
	}
	captured := move
	target, found := driver.entries[move.TargetPathText]
	switch {
	case found && target.Directory:
		return FilelogRedoUndoRecord{}, fmt.Errorf("%w: %s is a directory", FilelogOperationConflictError, move.TargetPathText)
	case found:
		overwritten := FilelogFileSnapshot{Bytes: bytes.Clone(target.Bytes), PermissionCode: target.PermissionCode}
		if move.TargetOverwrittenFile != nil && !filelogFileSnapshotsEqual(*move.TargetOverwrittenFile, overwritten) {
			return FilelogRedoUndoRecord{}, fmt.Errorf("%w: %s is not the file the move overwrote", FilelogOperationConflictError, move.TargetPathText)
		}
		captured.TargetOverwrittenFile = &overwritten
	case move.TargetOverwrittenFile != nil:
		return FilelogRedoUndoRecord{}, fmt.Errorf("%w: %s does not exist to be overwritten", FilelogOperationConflictError, move.TargetPathText)
	default:
		if parent, found := driver.entries[FilelogPathText(path.Dir(string(move.TargetPathText)))]; !found || !parent.Directory {
			return FilelogRedoUndoRecord{}, fmt.Errorf("%w: the directory of %s does not exist", FilelogOperationConflictError, move.TargetPathText)
		}
	}
	return FilelogRedoUndoRecord{
		Operation: FilelogOperation{Kind: FilelogOperationKindFileMove, FileMove: captured},
		Inverse: FilelogOperation{Kind: FilelogOperationKindFileMove, FileMove: FilelogOperationFileMove{
			SourcePathText:        move.TargetPathText,
			TargetPathText:        move.SourcePathText,
			TargetOverwrittenFile: captured.SourceReplacementFile,
			SourceReplacementFile: captured.TargetOverwrittenFile,
		}},
	}, nil
}

func (driver *FilelogDriver) fileTextDeltaApplyCapture(delta FilelogOperationFileTextDeltaApply) (FilelogRedoUndoRecord, error) {
	entry, err := driver.fileEntryRead(delta.PathText)
	if err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	if _, err := FilelogTextDeltaHunksApply(FilelogTextLinesSplit(entry.Bytes), delta.Hunks); err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	return FilelogRedoUndoRecord{
		Operation: FilelogOperation{Kind: FilelogOperationKindFileTextDeltaApply, FileTextDeltaApply: delta},
		Inverse: FilelogOperation{Kind: FilelogOperationKindFileTextDeltaApply, FileTextDeltaApply: FilelogOperationFileTextDeltaApply{
			PathText: delta.PathText,
			Hunks:    FilelogTextDeltaHunksInvert(delta.Hunks),
		}},
	}, nil
}

func (driver *FilelogDriver) fileBytesAppendCapture(appended FilelogOperationFileBytesAppend) (FilelogRedoUndoRecord, error) {
	entry, err := driver.fileEntryRead(appended.PathText)
	if err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	return FilelogRedoUndoRecord{
		Operation: FilelogOperation{Kind: FilelogOperationKindFileBytesAppend, FileBytesAppend: appended},
		Inverse: FilelogOperation{Kind: FilelogOperationKindFileBytesRemove, FileBytesRemove: FilelogOperationFileBytesRemove{
			PathText:         appended.PathText,
			OffsetIndex:      len(entry.Bytes),
			RemovedByteCount: len(appended.Bytes),
			RemovedBytes:     appended.Bytes,
		}},
	}, nil
}

func (driver *FilelogDriver) fileBytesInsertCapture(insert FilelogOperationFileBytesInsert) (FilelogRedoUndoRecord, error) {
	entry, err := driver.fileEntryRead(insert.PathText)
	if err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	if insert.OffsetIndex < 0 {
		return FilelogRedoUndoRecord{}, fmt.Errorf("%w: negative offset %d", FilelogOperationInvalidError, insert.OffsetIndex)
	}
	if insert.OffsetIndex > len(entry.Bytes) {
		return FilelogRedoUndoRecord{}, fmt.Errorf("%w: offset %d is past the end of %s", FilelogOperationConflictError, insert.OffsetIndex, insert.PathText)
	}
	return FilelogRedoUndoRecord{
		Operation: FilelogOperation{Kind: FilelogOperationKindFileBytesInsert, FileBytesInsert: insert},
		Inverse: FilelogOperation{Kind: FilelogOperationKindFileBytesRemove, FileBytesRemove: FilelogOperationFileBytesRemove{
			PathText:         insert.PathText,
			OffsetIndex:      insert.OffsetIndex,
			RemovedByteCount: len(insert.Bytes),
			RemovedBytes:     insert.Bytes,
		}},
	}, nil
}

func (driver *FilelogDriver) fileBytesRemoveCapture(remove FilelogOperationFileBytesRemove) (FilelogRedoUndoRecord, error) {
	entry, err := driver.fileEntryRead(remove.PathText)
	if err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	if remove.OffsetIndex < 0 || remove.RemovedByteCount < 0 {
		return FilelogRedoUndoRecord{}, fmt.Errorf("%w: negative offset %d or count %d", FilelogOperationInvalidError, remove.OffsetIndex, remove.RemovedByteCount)
	}
	if remove.OffsetIndex+remove.RemovedByteCount > len(entry.Bytes) {
		return FilelogRedoUndoRecord{}, fmt.Errorf("%w: bytes %d to %d are past the end of %s", FilelogOperationConflictError, remove.OffsetIndex, remove.OffsetIndex+remove.RemovedByteCount, remove.PathText)
	}
	removed := bytes.Clone(entry.Bytes[remove.OffsetIndex : remove.OffsetIndex+remove.RemovedByteCount])
	if remove.RemovedBytes != nil && !bytes.Equal(remove.RemovedBytes, removed) {
		return FilelogRedoUndoRecord{}, fmt.Errorf("%w: the bytes at %d of %s are not the ones removed", FilelogOperationConflictError, remove.OffsetIndex, remove.PathText)
	}
	captured := remove
	captured.RemovedBytes = removed
	return FilelogRedoUndoRecord{
		Operation: FilelogOperation{Kind: FilelogOperationKindFileBytesRemove, FileBytesRemove: captured},
		Inverse: FilelogOperation{Kind: FilelogOperationKindFileBytesInsert, FileBytesInsert: FilelogOperationFileBytesInsert{
			PathText:    remove.PathText,
			OffsetIndex: remove.OffsetIndex,
			Bytes:       removed,
		}},
	}, nil
}

func (driver *FilelogDriver) fileRemoveCapture(remove FilelogOperationFileRemove) (FilelogRedoUndoRecord, error) {
	entry, err := driver.fileEntryRead(remove.PathText)
	if err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	removed := FilelogFileSnapshot{Bytes: bytes.Clone(entry.Bytes), PermissionCode: entry.PermissionCode}
	if remove.RemovedFile != nil && !filelogFileSnapshotsEqual(*remove.RemovedFile, removed) {
		return FilelogRedoUndoRecord{}, fmt.Errorf("%w: %s is not the file removed", FilelogOperationConflictError, remove.PathText)
	}
	return FilelogRedoUndoRecord{
		Operation: FilelogOperation{Kind: FilelogOperationKindFileRemove, FileRemove: FilelogOperationFileRemove{PathText: remove.PathText, RemovedFile: &removed}},
		Inverse:   FilelogOperation{Kind: FilelogOperationKindFileCreate, FileCreate: FilelogOperationFileCreate{PathText: remove.PathText, CreatedFile: removed}},
	}, nil
}

func (driver *FilelogDriver) directoryCreateCapture(create FilelogOperationDirectoryCreate) (FilelogRedoUndoRecord, error) {
	if err := driver.newEntryCheck(create.PathText); err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	if err := create.CreatedDirectory.EntriesCheck(); err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	createdDirectory := create.CreatedDirectory
	return FilelogRedoUndoRecord{
		Operation: FilelogOperation{Kind: FilelogOperationKindDirectoryCreate, DirectoryCreate: create},
		Inverse:   FilelogOperation{Kind: FilelogOperationKindDirectoryRemove, DirectoryRemove: FilelogOperationDirectoryRemove{PathText: create.PathText, RemovedDirectory: &createdDirectory}},
	}, nil
}

func (driver *FilelogDriver) directoryRemoveCapture(remove FilelogOperationDirectoryRemove) (FilelogRedoUndoRecord, error) {
	if err := remove.PathText.AbsoluteCleanCheck(); err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	if remove.PathText == FilelogPathRootText {
		return FilelogRedoUndoRecord{}, fmt.Errorf("%w: the root cannot be removed", FilelogOperationInvalidError)
	}
	removed, err := driver.DirectorySnapshotCapture(remove.PathText)
	if err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	if remove.RemovedDirectory != nil && !filelogDirectorySnapshotsEqual(*remove.RemovedDirectory, removed) {
		return FilelogRedoUndoRecord{}, fmt.Errorf("%w: %s is not the directory removed", FilelogOperationConflictError, remove.PathText)
	}
	return FilelogRedoUndoRecord{
		Operation: FilelogOperation{Kind: FilelogOperationKindDirectoryRemove, DirectoryRemove: FilelogOperationDirectoryRemove{PathText: remove.PathText, RemovedDirectory: &removed}},
		Inverse:   FilelogOperation{Kind: FilelogOperationKindDirectoryCreate, DirectoryCreate: FilelogOperationDirectoryCreate{PathText: remove.PathText, CreatedDirectory: removed}},
	}, nil
}

func (driver *FilelogDriver) fileModeSetCapture(modeSet FilelogOperationFileModeSet) (FilelogRedoUndoRecord, error) {
	if err := modeSet.PathText.AbsoluteCleanCheck(); err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	if err := modeSet.PermissionCode.RangeCheck(); err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	entry, found := driver.entries[modeSet.PathText]
	if !found {
		return FilelogRedoUndoRecord{}, fmt.Errorf("%w: %s does not exist", FilelogOperationConflictError, modeSet.PathText)
	}
	previous := entry.PermissionCode
	if modeSet.PreviousPermissionCode != nil && *modeSet.PreviousPermissionCode != previous {
		return FilelogRedoUndoRecord{}, fmt.Errorf("%w: %s has permission %o, not %o", FilelogOperationConflictError, modeSet.PathText, previous, *modeSet.PreviousPermissionCode)
	}
	permission := modeSet.PermissionCode
	return FilelogRedoUndoRecord{
		Operation: FilelogOperation{Kind: FilelogOperationKindFileModeSet, FileModeSet: FilelogOperationFileModeSet{PathText: modeSet.PathText, PermissionCode: permission, PreviousPermissionCode: &previous}},
		Inverse:   FilelogOperation{Kind: FilelogOperationKindFileModeSet, FileModeSet: FilelogOperationFileModeSet{PathText: modeSet.PathText, PermissionCode: previous, PreviousPermissionCode: &permission}},
	}, nil
}

func filelogFileSnapshotsEqual(left, right FilelogFileSnapshot) bool {
	return left.PermissionCode == right.PermissionCode && bytes.Equal(left.Bytes, right.Bytes)
}

func filelogDirectorySnapshotsEqual(left, right FilelogDirectorySnapshot) bool {
	return left.PermissionCode == right.PermissionCode && slices.EqualFunc(left.Entries, right.Entries, func(leftEntry, rightEntry FilelogDirectoryEntry) bool {
		return leftEntry.RelativePathText == rightEntry.RelativePathText && leftEntry.Directory == rightEntry.Directory &&
			leftEntry.PermissionCode == rightEntry.PermissionCode && bytes.Equal(leftEntry.Bytes, rightEntry.Bytes)
	})
}

// capturedOperationMutate changes the driver by an operation that
// OperationInverseCapture returned.
func (driver *FilelogDriver) capturedOperationMutate(operation FilelogOperation) {
	switch operation.Kind {
	case FilelogOperationKindFileCreate:
		create := operation.FileCreate
		driver.entries[create.PathText] = FilelogDriverEntry{PermissionCode: create.CreatedFile.PermissionCode, Bytes: bytes.Clone(create.CreatedFile.Bytes)}
	case FilelogOperationKindFileMove:
		move := operation.FileMove
		driver.entries[move.TargetPathText] = driver.entries[move.SourcePathText]
		delete(driver.entries, move.SourcePathText)
		if move.SourceReplacementFile != nil {
			driver.entries[move.SourcePathText] = FilelogDriverEntry{PermissionCode: move.SourceReplacementFile.PermissionCode, Bytes: bytes.Clone(move.SourceReplacementFile.Bytes)}
		}
	case FilelogOperationKindFileTextDeltaApply:
		delta := operation.FileTextDeltaApply
		entry := driver.entries[delta.PathText]
		lines, _ := FilelogTextDeltaHunksApply(FilelogTextLinesSplit(entry.Bytes), delta.Hunks)
		var content bytes.Buffer
		for _, line := range lines {
			content.WriteString(string(line))
		}
		entry.Bytes = content.Bytes()
		driver.entries[delta.PathText] = entry
	case FilelogOperationKindFileBytesAppend:
		appended := operation.FileBytesAppend
		entry := driver.entries[appended.PathText]
		entry.Bytes = append(entry.Bytes, appended.Bytes...)
		driver.entries[appended.PathText] = entry
	case FilelogOperationKindFileBytesInsert:
		insert := operation.FileBytesInsert
		entry := driver.entries[insert.PathText]
		entry.Bytes = slices.Concat(entry.Bytes[:insert.OffsetIndex], insert.Bytes, entry.Bytes[insert.OffsetIndex:])
		driver.entries[insert.PathText] = entry
	case FilelogOperationKindFileBytesRemove:
		remove := operation.FileBytesRemove
		entry := driver.entries[remove.PathText]
		entry.Bytes = slices.Concat(entry.Bytes[:remove.OffsetIndex], entry.Bytes[remove.OffsetIndex+remove.RemovedByteCount:])
		driver.entries[remove.PathText] = entry
	case FilelogOperationKindFileRemove:
		delete(driver.entries, operation.FileRemove.PathText)
	case FilelogOperationKindDirectoryCreate:
		driver.directoryTreeInsert(operation.DirectoryCreate.PathText, operation.DirectoryCreate.CreatedDirectory)
	case FilelogOperationKindDirectoryRemove:
		removedPath := operation.DirectoryRemove.PathText
		prefix := filelogDirectoryPrefix(removedPath)
		for entryPath := range driver.entries {
			if entryPath == removedPath || strings.HasPrefix(string(entryPath), prefix) {
				delete(driver.entries, entryPath)
			}
		}
	case FilelogOperationKindFileModeSet:
		modeSet := operation.FileModeSet
		entry := driver.entries[modeSet.PathText]
		entry.PermissionCode = modeSet.PermissionCode
		driver.entries[modeSet.PathText] = entry
	}
}

// OperationApply changes the driver by one operation, or changes nothing and
// returns the error. The record it returns undoes the operation.
func (driver *FilelogDriver) OperationApply(operation FilelogOperation) (FilelogRedoUndoRecord, error) {
	record, err := driver.OperationInverseCapture(operation)
	if err != nil {
		return FilelogRedoUndoRecord{}, err
	}
	driver.capturedOperationMutate(record.Operation)
	return record, nil
}
