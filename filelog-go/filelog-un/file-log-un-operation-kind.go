package filelogun

// FileLogUnOperationKind says which field of a FileLogUnOperation holds it.
// In JSON it is the name after FileLogUnOperationKind, such as FileCreate.
type FileLogUnOperationKind int

// The kinds of file system operation. The zero kind is no operation.
const (
	FileLogUnOperationKindFileCreate FileLogUnOperationKind = iota + 1
	FileLogUnOperationKindFileMove
	FileLogUnOperationKindFileTextDeltaApply
	FileLogUnOperationKindFileBytesAppend
	FileLogUnOperationKindFileBytesInsert
	FileLogUnOperationKindFileBytesRemove
	FileLogUnOperationKindFileRemove
	FileLogUnOperationKindDirectoryCreate
	FileLogUnOperationKindDirectoryRemove
	FileLogUnOperationKindFileModeSet
)

// fileLogUnOperationKindTexts are the JSON names of the kinds. They leave
// the process, so they are never renamed.
var fileLogUnOperationKindTexts = map[FileLogUnOperationKind]string{
	FileLogUnOperationKindFileCreate:         "FileCreate",
	FileLogUnOperationKindFileMove:           "FileMove",
	FileLogUnOperationKindFileTextDeltaApply: "FileTextDeltaApply",
	FileLogUnOperationKindFileBytesAppend:    "FileBytesAppend",
	FileLogUnOperationKindFileBytesInsert:    "FileBytesInsert",
	FileLogUnOperationKindFileBytesRemove:    "FileBytesRemove",
	FileLogUnOperationKindFileRemove:         "FileRemove",
	FileLogUnOperationKindDirectoryCreate:    "DirectoryCreate",
	FileLogUnOperationKindDirectoryRemove:    "DirectoryRemove",
	FileLogUnOperationKindFileModeSet:        "FileModeSet",
}
