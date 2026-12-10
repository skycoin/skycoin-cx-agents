package filelogre

// FileLogReOperationKind says which field of a FileLogReOperation holds it.
// In JSON it is the name after FileLogReOperationKind, such as FileCreate.
type FileLogReOperationKind int

// The kinds of file system operation. The zero kind is no operation.
const (
	FileLogReOperationKindFileCreate FileLogReOperationKind = iota + 1
	FileLogReOperationKindFileMove
	FileLogReOperationKindFileTextDeltaApply
	FileLogReOperationKindFileBytesAppend
	FileLogReOperationKindFileBytesInsert
	FileLogReOperationKindFileBytesRemove
	FileLogReOperationKindFileRemove
	FileLogReOperationKindDirectoryCreate
	FileLogReOperationKindDirectoryRemove
	FileLogReOperationKindFileModeSet
)

// fileLogReOperationKindTexts are the JSON names of the kinds. They leave
// the process, so they are never renamed.
var fileLogReOperationKindTexts = map[FileLogReOperationKind]string{
	FileLogReOperationKindFileCreate:         "FileCreate",
	FileLogReOperationKindFileMove:           "FileMove",
	FileLogReOperationKindFileTextDeltaApply: "FileTextDeltaApply",
	FileLogReOperationKindFileBytesAppend:    "FileBytesAppend",
	FileLogReOperationKindFileBytesInsert:    "FileBytesInsert",
	FileLogReOperationKindFileBytesRemove:    "FileBytesRemove",
	FileLogReOperationKindFileRemove:         "FileRemove",
	FileLogReOperationKindDirectoryCreate:    "DirectoryCreate",
	FileLogReOperationKindDirectoryRemove:    "DirectoryRemove",
	FileLogReOperationKindFileModeSet:        "FileModeSet",
}
