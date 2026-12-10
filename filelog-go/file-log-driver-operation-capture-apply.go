package filelog

import (
	"bytes"
	"fmt"
	"path"
	"slices"
	"strings"
)

// UnOperationPairCapture checks an operation against the driver, changing
// nothing, and returns it holding what it destroys, with its undo.
func (driver *FileLogDriver) UnOperationPairCapture(operation FileLogOperation) (FileLogUnOperationPair, error) {
	switch operation.Kind {
	case FileLogOperationKindFileCreate:
		return driver.fileCreateCapture(operation.FileCreate)
	case FileLogOperationKindFileMove:
		return driver.fileMoveCapture(operation.FileMove)
	case FileLogOperationKindFileTextDeltaApply:
		return driver.fileTextDeltaApplyCapture(operation.FileTextDeltaApply)
	case FileLogOperationKindFileBytesAppend:
		return driver.fileBytesAppendCapture(operation.FileBytesAppend)
	case FileLogOperationKindFileBytesInsert:
		return driver.fileBytesInsertCapture(operation.FileBytesInsert)
	case FileLogOperationKindFileBytesRemove:
		return driver.fileBytesRemoveCapture(operation.FileBytesRemove)
	case FileLogOperationKindFileRemove:
		return driver.fileRemoveCapture(operation.FileRemove)
	case FileLogOperationKindDirectoryCreate:
		return driver.directoryCreateCapture(operation.DirectoryCreate)
	case FileLogOperationKindDirectoryRemove:
		return driver.directoryRemoveCapture(operation.DirectoryRemove)
	case FileLogOperationKindFileModeSet:
		return driver.fileModeSetCapture(operation.FileModeSet)
	}
	return FileLogUnOperationPair{}, fmt.Errorf("%w: unknown operation kind %d", FileLogOperationInvalidError, int(operation.Kind))
}

// newEntryCheck fails unless entryPath is a clean absolute path that does
// not exist, in a directory that does.
func (driver *FileLogDriver) newEntryCheck(entryPath FileLogPathText) error {
	if err := entryPath.AbsoluteCleanCheck(); err != nil {
		return err
	}
	if _, found := driver.fileTree.Entries[entryPath]; found {
		return fmt.Errorf("%w: %s exists", FileLogOperationConflictError, entryPath)
	}
	if parent, found := driver.fileTree.Entries[FileLogPathText(path.Dir(string(entryPath)))]; !found || !parent.Directory {
		return fmt.Errorf("%w: the directory of %s does not exist", FileLogOperationConflictError, entryPath)
	}
	return nil
}

// fileEntryRead returns the file at filePath, which must be a clean
// absolute path.
func (driver *FileLogDriver) fileEntryRead(filePath FileLogPathText) (FileLogFileTreeEntry, error) {
	if err := filePath.AbsoluteCleanCheck(); err != nil {
		return FileLogFileTreeEntry{}, err
	}
	entry, found := driver.fileTree.Entries[filePath]
	if !found || entry.Directory {
		return FileLogFileTreeEntry{}, fmt.Errorf("%w: %s is not a file", FileLogOperationConflictError, filePath)
	}
	return entry, nil
}

func (driver *FileLogDriver) fileCreateCapture(create FileLogOperationFileCreate) (FileLogUnOperationPair, error) {
	if err := driver.newEntryCheck(create.PathText); err != nil {
		return FileLogUnOperationPair{}, err
	}
	if err := create.CreatedFile.PermissionCode.RangeCheck(); err != nil {
		return FileLogUnOperationPair{}, err
	}
	createdFile := create.CreatedFile
	return FileLogUnOperationPair{
		Redo: FileLogOperation{Kind: FileLogOperationKindFileCreate, FileCreate: create},
		Undo: FileLogOperation{Kind: FileLogOperationKindFileRemove, FileRemove: FileLogOperationFileRemove{PathText: create.PathText, RemovedFile: &createdFile}},
	}, nil
}

func (driver *FileLogDriver) fileMoveCapture(move FileLogOperationFileMove) (FileLogUnOperationPair, error) {
	if err := move.TargetPathText.AbsoluteCleanCheck(); err != nil {
		return FileLogUnOperationPair{}, err
	}
	if move.SourcePathText == move.TargetPathText {
		return FileLogUnOperationPair{}, fmt.Errorf("%w: %s moves onto itself", FileLogOperationInvalidError, move.SourcePathText)
	}
	if _, err := driver.fileEntryRead(move.SourcePathText); err != nil {
		return FileLogUnOperationPair{}, err
	}
	if move.SourceReplacementFile != nil {
		if err := move.SourceReplacementFile.PermissionCode.RangeCheck(); err != nil {
			return FileLogUnOperationPair{}, err
		}
	}
	captured := move
	target, found := driver.fileTree.Entries[move.TargetPathText]
	switch {
	case found && target.Directory:
		return FileLogUnOperationPair{}, fmt.Errorf("%w: %s is a directory", FileLogOperationConflictError, move.TargetPathText)
	case found:
		overwritten := FileLogFileSnapshot{Bytes: bytes.Clone(target.Bytes), PermissionCode: target.PermissionCode}
		if move.TargetOverwrittenFile != nil && !fileLogFileSnapshotsEqual(*move.TargetOverwrittenFile, overwritten) {
			return FileLogUnOperationPair{}, fmt.Errorf("%w: %s is not the file the move overwrote", FileLogOperationConflictError, move.TargetPathText)
		}
		captured.TargetOverwrittenFile = &overwritten
	case move.TargetOverwrittenFile != nil:
		return FileLogUnOperationPair{}, fmt.Errorf("%w: %s does not exist to be overwritten", FileLogOperationConflictError, move.TargetPathText)
	default:
		if parent, found := driver.fileTree.Entries[FileLogPathText(path.Dir(string(move.TargetPathText)))]; !found || !parent.Directory {
			return FileLogUnOperationPair{}, fmt.Errorf("%w: the directory of %s does not exist", FileLogOperationConflictError, move.TargetPathText)
		}
	}
	return FileLogUnOperationPair{
		Redo: FileLogOperation{Kind: FileLogOperationKindFileMove, FileMove: captured},
		Undo: FileLogOperation{Kind: FileLogOperationKindFileMove, FileMove: FileLogOperationFileMove{
			SourcePathText:        move.TargetPathText,
			TargetPathText:        move.SourcePathText,
			TargetOverwrittenFile: captured.SourceReplacementFile,
			SourceReplacementFile: captured.TargetOverwrittenFile,
		}},
	}, nil
}

func (driver *FileLogDriver) fileTextDeltaApplyCapture(delta FileLogOperationFileTextDeltaApply) (FileLogUnOperationPair, error) {
	entry, err := driver.fileEntryRead(delta.PathText)
	if err != nil {
		return FileLogUnOperationPair{}, err
	}
	if _, err := FileLogTextDeltaHunksApply(FileLogTextLinesSplit(entry.Bytes), delta.Hunks); err != nil {
		return FileLogUnOperationPair{}, err
	}
	return FileLogUnOperationPair{
		Redo: FileLogOperation{Kind: FileLogOperationKindFileTextDeltaApply, FileTextDeltaApply: delta},
		Undo: FileLogOperation{Kind: FileLogOperationKindFileTextDeltaApply, FileTextDeltaApply: FileLogOperationFileTextDeltaApply{
			PathText: delta.PathText,
			Hunks:    FileLogTextDeltaHunksInvert(delta.Hunks),
		}},
	}, nil
}

func (driver *FileLogDriver) fileBytesAppendCapture(appended FileLogOperationFileBytesAppend) (FileLogUnOperationPair, error) {
	entry, err := driver.fileEntryRead(appended.PathText)
	if err != nil {
		return FileLogUnOperationPair{}, err
	}
	return FileLogUnOperationPair{
		Redo: FileLogOperation{Kind: FileLogOperationKindFileBytesAppend, FileBytesAppend: appended},
		Undo: FileLogOperation{Kind: FileLogOperationKindFileBytesRemove, FileBytesRemove: FileLogOperationFileBytesRemove{
			PathText:         appended.PathText,
			OffsetIndex:      len(entry.Bytes),
			RemovedByteCount: len(appended.Bytes),
			RemovedBytes:     appended.Bytes,
		}},
	}, nil
}

func (driver *FileLogDriver) fileBytesInsertCapture(insert FileLogOperationFileBytesInsert) (FileLogUnOperationPair, error) {
	entry, err := driver.fileEntryRead(insert.PathText)
	if err != nil {
		return FileLogUnOperationPair{}, err
	}
	if insert.OffsetIndex < 0 {
		return FileLogUnOperationPair{}, fmt.Errorf("%w: negative offset %d", FileLogOperationInvalidError, insert.OffsetIndex)
	}
	if insert.OffsetIndex > len(entry.Bytes) {
		return FileLogUnOperationPair{}, fmt.Errorf("%w: offset %d is past the end of %s", FileLogOperationConflictError, insert.OffsetIndex, insert.PathText)
	}
	return FileLogUnOperationPair{
		Redo: FileLogOperation{Kind: FileLogOperationKindFileBytesInsert, FileBytesInsert: insert},
		Undo: FileLogOperation{Kind: FileLogOperationKindFileBytesRemove, FileBytesRemove: FileLogOperationFileBytesRemove{
			PathText:         insert.PathText,
			OffsetIndex:      insert.OffsetIndex,
			RemovedByteCount: len(insert.Bytes),
			RemovedBytes:     insert.Bytes,
		}},
	}, nil
}

func (driver *FileLogDriver) fileBytesRemoveCapture(remove FileLogOperationFileBytesRemove) (FileLogUnOperationPair, error) {
	entry, err := driver.fileEntryRead(remove.PathText)
	if err != nil {
		return FileLogUnOperationPair{}, err
	}
	if remove.OffsetIndex < 0 || remove.RemovedByteCount < 0 {
		return FileLogUnOperationPair{}, fmt.Errorf("%w: negative offset %d or count %d", FileLogOperationInvalidError, remove.OffsetIndex, remove.RemovedByteCount)
	}
	if remove.OffsetIndex+remove.RemovedByteCount > len(entry.Bytes) {
		return FileLogUnOperationPair{}, fmt.Errorf("%w: bytes %d to %d are past the end of %s", FileLogOperationConflictError, remove.OffsetIndex, remove.OffsetIndex+remove.RemovedByteCount, remove.PathText)
	}
	removed := bytes.Clone(entry.Bytes[remove.OffsetIndex : remove.OffsetIndex+remove.RemovedByteCount])
	if remove.RemovedBytes != nil && !bytes.Equal(remove.RemovedBytes, removed) {
		return FileLogUnOperationPair{}, fmt.Errorf("%w: the bytes at %d of %s are not the ones removed", FileLogOperationConflictError, remove.OffsetIndex, remove.PathText)
	}
	captured := remove
	captured.RemovedBytes = removed
	return FileLogUnOperationPair{
		Redo: FileLogOperation{Kind: FileLogOperationKindFileBytesRemove, FileBytesRemove: captured},
		Undo: FileLogOperation{Kind: FileLogOperationKindFileBytesInsert, FileBytesInsert: FileLogOperationFileBytesInsert{
			PathText:    remove.PathText,
			OffsetIndex: remove.OffsetIndex,
			Bytes:       removed,
		}},
	}, nil
}

func (driver *FileLogDriver) fileRemoveCapture(remove FileLogOperationFileRemove) (FileLogUnOperationPair, error) {
	entry, err := driver.fileEntryRead(remove.PathText)
	if err != nil {
		return FileLogUnOperationPair{}, err
	}
	removed := FileLogFileSnapshot{Bytes: bytes.Clone(entry.Bytes), PermissionCode: entry.PermissionCode}
	if remove.RemovedFile != nil && !fileLogFileSnapshotsEqual(*remove.RemovedFile, removed) {
		return FileLogUnOperationPair{}, fmt.Errorf("%w: %s is not the file removed", FileLogOperationConflictError, remove.PathText)
	}
	return FileLogUnOperationPair{
		Redo: FileLogOperation{Kind: FileLogOperationKindFileRemove, FileRemove: FileLogOperationFileRemove{PathText: remove.PathText, RemovedFile: &removed}},
		Undo: FileLogOperation{Kind: FileLogOperationKindFileCreate, FileCreate: FileLogOperationFileCreate{PathText: remove.PathText, CreatedFile: removed}},
	}, nil
}

func (driver *FileLogDriver) directoryCreateCapture(create FileLogOperationDirectoryCreate) (FileLogUnOperationPair, error) {
	if err := driver.newEntryCheck(create.PathText); err != nil {
		return FileLogUnOperationPair{}, err
	}
	if err := create.CreatedDirectory.EntriesCheck(); err != nil {
		return FileLogUnOperationPair{}, err
	}
	createdDirectory := create.CreatedDirectory
	return FileLogUnOperationPair{
		Redo: FileLogOperation{Kind: FileLogOperationKindDirectoryCreate, DirectoryCreate: create},
		Undo: FileLogOperation{Kind: FileLogOperationKindDirectoryRemove, DirectoryRemove: FileLogOperationDirectoryRemove{PathText: create.PathText, RemovedDirectory: &createdDirectory}},
	}, nil
}

func (driver *FileLogDriver) directoryRemoveCapture(remove FileLogOperationDirectoryRemove) (FileLogUnOperationPair, error) {
	if err := remove.PathText.AbsoluteCleanCheck(); err != nil {
		return FileLogUnOperationPair{}, err
	}
	if remove.PathText == FileLogPathRootText {
		return FileLogUnOperationPair{}, fmt.Errorf("%w: the root cannot be removed", FileLogOperationInvalidError)
	}
	removed, err := driver.DirectorySnapshotCapture(remove.PathText)
	if err != nil {
		return FileLogUnOperationPair{}, err
	}
	if remove.RemovedDirectory != nil && !fileLogDirectorySnapshotsEqual(*remove.RemovedDirectory, removed) {
		return FileLogUnOperationPair{}, fmt.Errorf("%w: %s is not the directory removed", FileLogOperationConflictError, remove.PathText)
	}
	return FileLogUnOperationPair{
		Redo: FileLogOperation{Kind: FileLogOperationKindDirectoryRemove, DirectoryRemove: FileLogOperationDirectoryRemove{PathText: remove.PathText, RemovedDirectory: &removed}},
		Undo: FileLogOperation{Kind: FileLogOperationKindDirectoryCreate, DirectoryCreate: FileLogOperationDirectoryCreate{PathText: remove.PathText, CreatedDirectory: removed}},
	}, nil
}

func (driver *FileLogDriver) fileModeSetCapture(modeSet FileLogOperationFileModeSet) (FileLogUnOperationPair, error) {
	if err := modeSet.PathText.AbsoluteCleanCheck(); err != nil {
		return FileLogUnOperationPair{}, err
	}
	if err := modeSet.PermissionCode.RangeCheck(); err != nil {
		return FileLogUnOperationPair{}, err
	}
	entry, found := driver.fileTree.Entries[modeSet.PathText]
	if !found {
		return FileLogUnOperationPair{}, fmt.Errorf("%w: %s does not exist", FileLogOperationConflictError, modeSet.PathText)
	}
	previous := entry.PermissionCode
	if modeSet.PreviousPermissionCode != nil && *modeSet.PreviousPermissionCode != previous {
		return FileLogUnOperationPair{}, fmt.Errorf("%w: %s has permission %o, not %o", FileLogOperationConflictError, modeSet.PathText, previous, *modeSet.PreviousPermissionCode)
	}
	permission := modeSet.PermissionCode
	return FileLogUnOperationPair{
		Redo: FileLogOperation{Kind: FileLogOperationKindFileModeSet, FileModeSet: FileLogOperationFileModeSet{PathText: modeSet.PathText, PermissionCode: permission, PreviousPermissionCode: &previous}},
		Undo: FileLogOperation{Kind: FileLogOperationKindFileModeSet, FileModeSet: FileLogOperationFileModeSet{PathText: modeSet.PathText, PermissionCode: previous, PreviousPermissionCode: &permission}},
	}, nil
}

func fileLogFileSnapshotsEqual(left, right FileLogFileSnapshot) bool {
	return left.PermissionCode == right.PermissionCode && bytes.Equal(left.Bytes, right.Bytes)
}

func fileLogDirectorySnapshotsEqual(left, right FileLogDirectorySnapshot) bool {
	return left.PermissionCode == right.PermissionCode && slices.EqualFunc(left.Entries, right.Entries, func(leftEntry, rightEntry FileLogDirectoryEntry) bool {
		return leftEntry.RelativePathText == rightEntry.RelativePathText && leftEntry.Directory == rightEntry.Directory &&
			leftEntry.PermissionCode == rightEntry.PermissionCode && bytes.Equal(leftEntry.Bytes, rightEntry.Bytes)
	})
}

// capturedOperationMutate changes the driver by an operation that
// UnOperationPairCapture returned.
func (driver *FileLogDriver) capturedOperationMutate(operation FileLogOperation) {
	switch operation.Kind {
	case FileLogOperationKindFileCreate:
		create := operation.FileCreate
		driver.fileTree.Entries[create.PathText] = FileLogFileTreeEntry{PermissionCode: create.CreatedFile.PermissionCode, Bytes: bytes.Clone(create.CreatedFile.Bytes)}
	case FileLogOperationKindFileMove:
		move := operation.FileMove
		driver.fileTree.Entries[move.TargetPathText] = driver.fileTree.Entries[move.SourcePathText]
		delete(driver.fileTree.Entries, move.SourcePathText)
		if move.SourceReplacementFile != nil {
			driver.fileTree.Entries[move.SourcePathText] = FileLogFileTreeEntry{PermissionCode: move.SourceReplacementFile.PermissionCode, Bytes: bytes.Clone(move.SourceReplacementFile.Bytes)}
		}
	case FileLogOperationKindFileTextDeltaApply:
		delta := operation.FileTextDeltaApply
		entry := driver.fileTree.Entries[delta.PathText]
		lines, _ := FileLogTextDeltaHunksApply(FileLogTextLinesSplit(entry.Bytes), delta.Hunks)
		var content bytes.Buffer
		for _, line := range lines {
			content.WriteString(string(line))
		}
		entry.Bytes = content.Bytes()
		driver.fileTree.Entries[delta.PathText] = entry
	case FileLogOperationKindFileBytesAppend:
		appended := operation.FileBytesAppend
		entry := driver.fileTree.Entries[appended.PathText]
		entry.Bytes = append(entry.Bytes, appended.Bytes...)
		driver.fileTree.Entries[appended.PathText] = entry
	case FileLogOperationKindFileBytesInsert:
		insert := operation.FileBytesInsert
		entry := driver.fileTree.Entries[insert.PathText]
		entry.Bytes = slices.Concat(entry.Bytes[:insert.OffsetIndex], insert.Bytes, entry.Bytes[insert.OffsetIndex:])
		driver.fileTree.Entries[insert.PathText] = entry
	case FileLogOperationKindFileBytesRemove:
		remove := operation.FileBytesRemove
		entry := driver.fileTree.Entries[remove.PathText]
		entry.Bytes = slices.Concat(entry.Bytes[:remove.OffsetIndex], entry.Bytes[remove.OffsetIndex+remove.RemovedByteCount:])
		driver.fileTree.Entries[remove.PathText] = entry
	case FileLogOperationKindFileRemove:
		delete(driver.fileTree.Entries, operation.FileRemove.PathText)
	case FileLogOperationKindDirectoryCreate:
		driver.directoryTreeInsert(operation.DirectoryCreate.PathText, operation.DirectoryCreate.CreatedDirectory)
	case FileLogOperationKindDirectoryRemove:
		removedPath := operation.DirectoryRemove.PathText
		prefix := fileLogDirectoryPrefix(removedPath)
		for entryPath := range driver.fileTree.Entries {
			if entryPath == removedPath || strings.HasPrefix(string(entryPath), prefix) {
				delete(driver.fileTree.Entries, entryPath)
			}
		}
	case FileLogOperationKindFileModeSet:
		modeSet := operation.FileModeSet
		entry := driver.fileTree.Entries[modeSet.PathText]
		entry.PermissionCode = modeSet.PermissionCode
		driver.fileTree.Entries[modeSet.PathText] = entry
	}
}

// OperationApply changes the driver by one operation, or changes nothing and
// returns the error. The pair it returns holds the operation and its undo.
func (driver *FileLogDriver) OperationApply(operation FileLogOperation) (FileLogUnOperationPair, error) {
	pair, err := driver.UnOperationPairCapture(operation)
	if err != nil {
		return FileLogUnOperationPair{}, err
	}
	driver.capturedOperationMutate(pair.Redo)
	return pair, nil
}
