// Package filelogjournal records file system operations as a redo-only log,
// replayed forward from empty or from a checkpoint, and as a redo/undo log,
// played forward and backward one operation at a time.
package filelogjournal

// FilelogOperation is one file system operation. Kind names the one field
// that holds it, and the other fields are zero.
type FilelogOperation struct {
	Kind               FilelogOperationKind               `json:"kind"`
	FileCreate         FilelogOperationFileCreate         `json:"file_create,omitzero"`
	FileMove           FilelogOperationFileMove           `json:"file_move,omitzero"`
	FileTextDeltaApply FilelogOperationFileTextDeltaApply `json:"file_text_delta_apply,omitzero"`
	FileBytesAppend    FilelogOperationFileBytesAppend    `json:"file_bytes_append,omitzero"`
	FileBytesInsert    FilelogOperationFileBytesInsert    `json:"file_bytes_insert,omitzero"`
	FileBytesRemove    FilelogOperationFileBytesRemove    `json:"file_bytes_remove,omitzero"`
	FileRemove         FilelogOperationFileRemove         `json:"file_remove,omitzero"`
	DirectoryCreate    FilelogOperationDirectoryCreate    `json:"directory_create,omitzero"`
	DirectoryRemove    FilelogOperationDirectoryRemove    `json:"directory_remove,omitzero"`
	FileModeSet        FilelogOperationFileModeSet        `json:"file_mode_set,omitzero"`
}
