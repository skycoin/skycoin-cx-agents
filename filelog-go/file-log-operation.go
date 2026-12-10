// Package filelog keeps file system operations as a redo only (Re) sequence
// for disk and as an undoable (Un) pair sequence played forward and backward.
package filelog

// FileLogOperation is one file system operation. Kind names the one field
// that holds it, and the other fields are zero.
type FileLogOperation struct {
	Kind               FileLogOperationKind               `json:"kind"`
	FileCreate         FileLogOperationFileCreate         `json:"file_create,omitzero"`
	FileMove           FileLogOperationFileMove           `json:"file_move,omitzero"`
	FileTextDeltaApply FileLogOperationFileTextDeltaApply `json:"file_text_delta_apply,omitzero"`
	FileBytesAppend    FileLogOperationFileBytesAppend    `json:"file_bytes_append,omitzero"`
	FileBytesInsert    FileLogOperationFileBytesInsert    `json:"file_bytes_insert,omitzero"`
	FileBytesRemove    FileLogOperationFileBytesRemove    `json:"file_bytes_remove,omitzero"`
	FileRemove         FileLogOperationFileRemove         `json:"file_remove,omitzero"`
	DirectoryCreate    FileLogOperationDirectoryCreate    `json:"directory_create,omitzero"`
	DirectoryRemove    FileLogOperationDirectoryRemove    `json:"directory_remove,omitzero"`
	FileModeSet        FileLogOperationFileModeSet        `json:"file_mode_set,omitzero"`
}
