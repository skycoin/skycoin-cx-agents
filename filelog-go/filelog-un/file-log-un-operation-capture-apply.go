package filelogun

import (
	"bytes"
	"encoding/json"
	"fmt"

	filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"
	filelogre "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-re"
)

// FileLogUnOperationPairCapture reads from the driver what a Re operation
// would destroy, changing nothing, and returns the Un operation with its undo.
func FileLogUnOperationPairCapture(driver *filelogdriver.FileLogDriver, operation filelogre.FileLogReOperation) (FileLogUnOperationPair, error) {
	switch operation.Kind {
	case filelogre.FileLogReOperationKindFileCreate:
		create := FileLogUnOperationFileCreate(operation.FileCreate)
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{Kind: FileLogUnOperationKindFileCreate, FileCreate: create},
			Undo: FileLogUnOperation{Kind: FileLogUnOperationKindFileRemove, FileRemove: FileLogUnOperationFileRemove{PathText: create.PathText, RemovedFile: create.CreatedFile}},
		}, nil
	case filelogre.FileLogReOperationKindFileMove:
		move := FileLogUnOperationFileMove{SourcePathText: operation.FileMove.SourcePathText, TargetPathText: operation.FileMove.TargetPathText}
		if overwritten, err := driver.FileSnapshotRead(move.TargetPathText); err == nil {
			move.TargetOverwrittenFile = &overwritten
		}
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{Kind: FileLogUnOperationKindFileMove, FileMove: move},
			Undo: FileLogUnOperation{Kind: FileLogUnOperationKindFileMove, FileMove: FileLogUnOperationFileMove{
				SourcePathText:        move.TargetPathText,
				TargetPathText:        move.SourcePathText,
				SourceReplacementFile: move.TargetOverwrittenFile,
			}},
		}, nil
	case filelogre.FileLogReOperationKindFileTextDeltaApply:
		delta := FileLogUnOperationFileTextDeltaApply(operation.FileTextDeltaApply)
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{Kind: FileLogUnOperationKindFileTextDeltaApply, FileTextDeltaApply: delta},
			Undo: FileLogUnOperation{Kind: FileLogUnOperationKindFileTextDeltaApply, FileTextDeltaApply: FileLogUnOperationFileTextDeltaApply{
				PathText: delta.PathText,
				Hunks:    filelogre.FileLogTextDeltaHunksInvert(delta.Hunks),
			}},
		}, nil
	case filelogre.FileLogReOperationKindFileBytesAppend:
		appended := FileLogUnOperationFileBytesAppend(operation.FileBytesAppend)
		byteCount, err := driver.FileByteCountRead(appended.PathText)
		if err != nil {
			return FileLogUnOperationPair{}, err
		}
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{Kind: FileLogUnOperationKindFileBytesAppend, FileBytesAppend: appended},
			Undo: FileLogUnOperation{Kind: FileLogUnOperationKindFileBytesRemove, FileBytesRemove: FileLogUnOperationFileBytesRemove{PathText: appended.PathText, OffsetIndex: byteCount, RemovedBytes: appended.Bytes}},
		}, nil
	case filelogre.FileLogReOperationKindFileBytesInsert:
		insert := FileLogUnOperationFileBytesInsert(operation.FileBytesInsert)
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{Kind: FileLogUnOperationKindFileBytesInsert, FileBytesInsert: insert},
			Undo: FileLogUnOperation{Kind: FileLogUnOperationKindFileBytesRemove, FileBytesRemove: FileLogUnOperationFileBytesRemove{PathText: insert.PathText, OffsetIndex: insert.OffsetIndex, RemovedBytes: insert.Bytes}},
		}, nil
	case filelogre.FileLogReOperationKindFileBytesRemove:
		remove := operation.FileBytesRemove
		removed, err := driver.FileBytesRead(remove.PathText, remove.OffsetIndex, remove.RemovedByteCount)
		if err != nil {
			return FileLogUnOperationPair{}, err
		}
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{Kind: FileLogUnOperationKindFileBytesRemove, FileBytesRemove: FileLogUnOperationFileBytesRemove{PathText: remove.PathText, OffsetIndex: remove.OffsetIndex, RemovedBytes: removed}},
			Undo: FileLogUnOperation{Kind: FileLogUnOperationKindFileBytesInsert, FileBytesInsert: FileLogUnOperationFileBytesInsert{PathText: remove.PathText, OffsetIndex: remove.OffsetIndex, Bytes: removed}},
		}, nil
	case filelogre.FileLogReOperationKindFileRemove:
		filePath := operation.FileRemove.PathText
		removed, err := driver.FileSnapshotRead(filePath)
		if err != nil {
			return FileLogUnOperationPair{}, err
		}
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{Kind: FileLogUnOperationKindFileRemove, FileRemove: FileLogUnOperationFileRemove{PathText: filePath, RemovedFile: removed}},
			Undo: FileLogUnOperation{Kind: FileLogUnOperationKindFileCreate, FileCreate: FileLogUnOperationFileCreate{PathText: filePath, CreatedFile: removed}},
		}, nil
	case filelogre.FileLogReOperationKindDirectoryCreate:
		create := FileLogUnOperationDirectoryCreate(operation.DirectoryCreate)
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{Kind: FileLogUnOperationKindDirectoryCreate, DirectoryCreate: create},
			Undo: FileLogUnOperation{Kind: FileLogUnOperationKindDirectoryRemove, DirectoryRemove: FileLogUnOperationDirectoryRemove{PathText: create.PathText, RemovedDirectory: create.CreatedDirectory}},
		}, nil
	case filelogre.FileLogReOperationKindDirectoryRemove:
		directoryPath := operation.DirectoryRemove.PathText
		removed, err := driver.DirectorySnapshotRead(directoryPath)
		if err != nil {
			return FileLogUnOperationPair{}, err
		}
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{Kind: FileLogUnOperationKindDirectoryRemove, DirectoryRemove: FileLogUnOperationDirectoryRemove{PathText: directoryPath, RemovedDirectory: removed}},
			Undo: FileLogUnOperation{Kind: FileLogUnOperationKindDirectoryCreate, DirectoryCreate: FileLogUnOperationDirectoryCreate{PathText: directoryPath, CreatedDirectory: removed}},
		}, nil
	case filelogre.FileLogReOperationKindFileModeSet:
		modeSet := operation.FileModeSet
		previous, err := driver.EntryPermissionCodeRead(modeSet.PathText)
		if err != nil {
			return FileLogUnOperationPair{}, err
		}
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{Kind: FileLogUnOperationKindFileModeSet, FileModeSet: FileLogUnOperationFileModeSet{PathText: modeSet.PathText, PermissionCode: modeSet.PermissionCode, PreviousPermissionCode: previous}},
			Undo: FileLogUnOperation{Kind: FileLogUnOperationKindFileModeSet, FileModeSet: FileLogUnOperationFileModeSet{PathText: modeSet.PathText, PermissionCode: previous, PreviousPermissionCode: modeSet.PermissionCode}},
		}, nil
	}
	return FileLogUnOperationPair{}, fmt.Errorf("%w: unknown operation kind %d", filelogdriver.FileLogOperationInvalidError, int(operation.Kind))
}

// ReOperationConvert returns the operation without what it destroys. A
// FileMove loses its SourceReplacementFile, which only an undo sets.
func (operation FileLogUnOperation) ReOperationConvert() filelogre.FileLogReOperation {
	switch operation.Kind {
	case FileLogUnOperationKindFileCreate:
		return filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileCreate, FileCreate: filelogre.FileLogReOperationFileCreate(operation.FileCreate)}
	case FileLogUnOperationKindFileMove:
		move := operation.FileMove
		return filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileMove, FileMove: filelogre.FileLogReOperationFileMove{SourcePathText: move.SourcePathText, TargetPathText: move.TargetPathText}}
	case FileLogUnOperationKindFileTextDeltaApply:
		return filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileTextDeltaApply, FileTextDeltaApply: filelogre.FileLogReOperationFileTextDeltaApply(operation.FileTextDeltaApply)}
	case FileLogUnOperationKindFileBytesAppend:
		return filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileBytesAppend, FileBytesAppend: filelogre.FileLogReOperationFileBytesAppend(operation.FileBytesAppend)}
	case FileLogUnOperationKindFileBytesInsert:
		return filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileBytesInsert, FileBytesInsert: filelogre.FileLogReOperationFileBytesInsert(operation.FileBytesInsert)}
	case FileLogUnOperationKindFileBytesRemove:
		remove := operation.FileBytesRemove
		return filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileBytesRemove, FileBytesRemove: filelogre.FileLogReOperationFileBytesRemove{PathText: remove.PathText, OffsetIndex: remove.OffsetIndex, RemovedByteCount: len(remove.RemovedBytes)}}
	case FileLogUnOperationKindFileRemove:
		return filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileRemove, FileRemove: filelogre.FileLogReOperationFileRemove{PathText: operation.FileRemove.PathText}}
	case FileLogUnOperationKindDirectoryCreate:
		return filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindDirectoryCreate, DirectoryCreate: filelogre.FileLogReOperationDirectoryCreate(operation.DirectoryCreate)}
	case FileLogUnOperationKindDirectoryRemove:
		return filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindDirectoryRemove, DirectoryRemove: filelogre.FileLogReOperationDirectoryRemove{PathText: operation.DirectoryRemove.PathText}}
	case FileLogUnOperationKindFileModeSet:
		modeSet := operation.FileModeSet
		return filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileModeSet, FileModeSet: filelogre.FileLogReOperationFileModeSet{PathText: modeSet.PathText, PermissionCode: modeSet.PermissionCode}}
	}
	return filelogre.FileLogReOperation{}
}

// FileLogUnOperationApply applies a Un operation when what it says it
// destroys is what the driver holds, else changes nothing and returns a conflict.
func FileLogUnOperationApply(driver *filelogdriver.FileLogDriver, operation FileLogUnOperation) (FileLogUnOperationPair, error) {
	captured, err := fileLogUnOperationPairRecapture(driver, operation)
	if err != nil {
		return FileLogUnOperationPair{}, err
	}
	if !fileLogUnOperationsEqual(captured.Redo, operation) {
		return FileLogUnOperationPair{}, fmt.Errorf("%w: the operation was made on another tree", filelogdriver.FileLogOperationConflictError)
	}
	return captured, fileLogUnOperationMutate(driver, operation)
}

// fileLogUnOperationPairRecapture captures the pair of a Un operation again
// from the driver, keeping the SourceReplacementFile of a move.
func fileLogUnOperationPairRecapture(driver *filelogdriver.FileLogDriver, operation FileLogUnOperation) (FileLogUnOperationPair, error) {
	pair, err := FileLogUnOperationPairCapture(driver, operation.ReOperationConvert())
	if err != nil || operation.Kind != FileLogUnOperationKindFileMove || operation.FileMove.SourceReplacementFile == nil {
		return pair, err
	}
	pair.Redo.FileMove.SourceReplacementFile = operation.FileMove.SourceReplacementFile
	pair.Undo.FileMove.TargetOverwrittenFile = operation.FileMove.SourceReplacementFile
	return pair, nil
}

// fileLogUnOperationMutate changes the driver by a Un operation, or changes
// nothing and returns the error.
func fileLogUnOperationMutate(driver *filelogdriver.FileLogDriver, operation FileLogUnOperation) error {
	replacement := operation.FileMove.SourceReplacementFile
	if operation.Kind != FileLogUnOperationKindFileMove || replacement == nil {
		return filelogre.FileLogReOperationApply(driver, operation.ReOperationConvert())
	}
	if err := replacement.PermissionCode.RangeCheck(); err != nil {
		return err
	}
	if err := filelogre.FileLogReOperationApply(driver, operation.ReOperationConvert()); err != nil {
		return err
	}
	return driver.FileCreate(operation.FileMove.SourcePathText, *replacement)
}

// fileLogUnOperationsEqual compares the JSON forms, where an empty slice and
// a nil one are the same.
func fileLogUnOperationsEqual(left, right FileLogUnOperation) bool {
	leftEncoded, leftErr := json.Marshal(left)
	rightEncoded, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && bytes.Equal(leftEncoded, rightEncoded)
}
