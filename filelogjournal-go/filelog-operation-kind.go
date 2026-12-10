package filelogjournal

// FilelogOperationKind says which field of a FilelogOperation holds it.
// In JSON it is the name after FilelogOperationKind, such as FileCreate.
type FilelogOperationKind int

// The kinds of file system operation. The zero kind is no operation.
const (
	FilelogOperationKindFileCreate FilelogOperationKind = iota + 1
	FilelogOperationKindFileMove
	FilelogOperationKindFileTextDeltaApply
	FilelogOperationKindFileBytesAppend
	FilelogOperationKindFileBytesInsert
	FilelogOperationKindFileBytesRemove
	FilelogOperationKindFileRemove
	FilelogOperationKindDirectoryCreate
	FilelogOperationKindDirectoryRemove
	FilelogOperationKindFileModeSet
)

// filelogOperationKindTexts are the JSON names of the kinds. They leave
// the process, so they are never renamed.
var filelogOperationKindTexts = map[FilelogOperationKind]string{
	FilelogOperationKindFileCreate:         "FileCreate",
	FilelogOperationKindFileMove:           "FileMove",
	FilelogOperationKindFileTextDeltaApply: "FileTextDeltaApply",
	FilelogOperationKindFileBytesAppend:    "FileBytesAppend",
	FilelogOperationKindFileBytesInsert:    "FileBytesInsert",
	FilelogOperationKindFileBytesRemove:    "FileBytesRemove",
	FilelogOperationKindFileRemove:         "FileRemove",
	FilelogOperationKindDirectoryCreate:    "DirectoryCreate",
	FilelogOperationKindDirectoryRemove:    "DirectoryRemove",
	FilelogOperationKindFileModeSet:        "FileModeSet",
}
