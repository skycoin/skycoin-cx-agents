package filelogre

import (
	"fmt"
	"strings"

	filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"
)

// FileLogReOperationApply changes the driver by one operation, or changes
// nothing and returns the error.
func FileLogReOperationApply(driver *filelogdriver.FileLogDriver, operation FileLogReOperation) error {
	switch operation.Kind {
	case FileLogReOperationKindFileCreate:
		return driver.FileCreate(operation.FileCreate.PathText, operation.FileCreate.CreatedFile)
	case FileLogReOperationKindFileMove:
		return driver.FileMove(operation.FileMove.SourcePathText, operation.FileMove.TargetPathText)
	case FileLogReOperationKindFileTextDeltaApply:
		return fileLogTextDeltaFileApply(driver, operation.FileTextDeltaApply)
	case FileLogReOperationKindFileBytesAppend:
		return driver.FileBytesAppend(operation.FileBytesAppend.PathText, operation.FileBytesAppend.Bytes)
	case FileLogReOperationKindFileBytesInsert:
		insert := operation.FileBytesInsert
		return driver.FileBytesInsert(insert.PathText, insert.OffsetIndex, insert.Bytes)
	case FileLogReOperationKindFileBytesRemove:
		remove := operation.FileBytesRemove
		return driver.FileBytesRemove(remove.PathText, remove.OffsetIndex, remove.RemovedByteCount)
	case FileLogReOperationKindFileRemove:
		return driver.FileRemove(operation.FileRemove.PathText)
	case FileLogReOperationKindDirectoryCreate:
		return driver.DirectoryCreate(operation.DirectoryCreate.PathText, operation.DirectoryCreate.CreatedDirectory)
	case FileLogReOperationKindDirectoryRemove:
		return driver.DirectoryRemove(operation.DirectoryRemove.PathText)
	case FileLogReOperationKindFileModeSet:
		return driver.EntryPermissionCodeSet(operation.FileModeSet.PathText, operation.FileModeSet.PermissionCode)
	}
	return fmt.Errorf("%w: unknown operation kind %d", filelogdriver.FileLogOperationInvalidError, int(operation.Kind))
}

// fileLogTextDeltaFileApply reads the file, applies the hunks to its lines
// and writes it back.
func fileLogTextDeltaFileApply(driver *filelogdriver.FileLogDriver, delta FileLogReOperationFileTextDeltaApply) error {
	file, err := driver.FileSnapshotRead(delta.PathText)
	if err != nil {
		return err
	}
	lines, err := FileLogTextDeltaHunksApply(FileLogTextLinesSplit(file.Bytes), delta.Hunks)
	if err != nil {
		return err
	}
	var content strings.Builder
	for _, line := range lines {
		content.WriteString(string(line))
	}
	return driver.FileBytesWrite(delta.PathText, []byte(content.String()))
}
