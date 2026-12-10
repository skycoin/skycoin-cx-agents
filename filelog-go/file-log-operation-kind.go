package filelog

// FileLogOperationKind says which field of a FileLogOperation holds it.
// In JSON it is the name after FileLogOperationKind, such as FileCreate.
type FileLogOperationKind int

// The kinds of file system operation. The zero kind is no operation.
const (
	FileLogOperationKindFileCreate FileLogOperationKind = iota + 1
	FileLogOperationKindFileMove
	FileLogOperationKindFileTextDeltaApply
	FileLogOperationKindFileBytesAppend
	FileLogOperationKindFileBytesInsert
	FileLogOperationKindFileBytesRemove
	FileLogOperationKindFileRemove
	FileLogOperationKindDirectoryCreate
	FileLogOperationKindDirectoryRemove
	FileLogOperationKindFileModeSet
)

// fileLogOperationKindTexts are the JSON names of the kinds. They leave
// the process, so they are never renamed.
var fileLogOperationKindTexts = map[FileLogOperationKind]string{
	FileLogOperationKindFileCreate:         "FileCreate",
	FileLogOperationKindFileMove:           "FileMove",
	FileLogOperationKindFileTextDeltaApply: "FileTextDeltaApply",
	FileLogOperationKindFileBytesAppend:    "FileBytesAppend",
	FileLogOperationKindFileBytesInsert:    "FileBytesInsert",
	FileLogOperationKindFileBytesRemove:    "FileBytesRemove",
	FileLogOperationKindFileRemove:         "FileRemove",
	FileLogOperationKindDirectoryCreate:    "DirectoryCreate",
	FileLogOperationKindDirectoryRemove:    "DirectoryRemove",
	FileLogOperationKindFileModeSet:        "FileModeSet",
}
