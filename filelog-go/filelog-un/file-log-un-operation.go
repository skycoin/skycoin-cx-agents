// Package filelogun keeps file system operations as undoable (Un) pairs
// that carry what each operation destroys, played forward and backward.
package filelogun

// FileLogUnOperation is one undoable file system operation. Kind names
// the one field that holds it, and the other fields are zero.
type FileLogUnOperation struct {
	Kind               FileLogUnOperationKind               `json:"kind"`
	FileCreate         FileLogUnOperationFileCreate         `json:"file_create,omitzero"`
	FileMove           FileLogUnOperationFileMove           `json:"file_move,omitzero"`
	FileTextDeltaApply FileLogUnOperationFileTextDeltaApply `json:"file_text_delta_apply,omitzero"`
	FileBytesAppend    FileLogUnOperationFileBytesAppend    `json:"file_bytes_append,omitzero"`
	FileBytesInsert    FileLogUnOperationFileBytesInsert    `json:"file_bytes_insert,omitzero"`
	FileBytesRemove    FileLogUnOperationFileBytesRemove    `json:"file_bytes_remove,omitzero"`
	FileRemove         FileLogUnOperationFileRemove         `json:"file_remove,omitzero"`
	DirectoryCreate    FileLogUnOperationDirectoryCreate    `json:"directory_create,omitzero"`
	DirectoryRemove    FileLogUnOperationDirectoryRemove    `json:"directory_remove,omitzero"`
	FileModeSet        FileLogUnOperationFileModeSet        `json:"file_mode_set,omitzero"`
}
