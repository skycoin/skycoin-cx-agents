// Package filelogre keeps file system operations as a redo only (Re)
// sequence for disk, which carries nothing an operation destroys.
package filelogre

// FileLogReOperation is one redo only file system operation. Kind names
// the one field that holds it, and the other fields are zero.
type FileLogReOperation struct {
	Kind               FileLogReOperationKind               `json:"kind"`
	FileCreate         FileLogReOperationFileCreate         `json:"file_create,omitzero"`
	FileMove           FileLogReOperationFileMove           `json:"file_move,omitzero"`
	FileTextDeltaApply FileLogReOperationFileTextDeltaApply `json:"file_text_delta_apply,omitzero"`
	FileBytesAppend    FileLogReOperationFileBytesAppend    `json:"file_bytes_append,omitzero"`
	FileBytesInsert    FileLogReOperationFileBytesInsert    `json:"file_bytes_insert,omitzero"`
	FileBytesRemove    FileLogReOperationFileBytesRemove    `json:"file_bytes_remove,omitzero"`
	FileRemove         FileLogReOperationFileRemove         `json:"file_remove,omitzero"`
	DirectoryCreate    FileLogReOperationDirectoryCreate    `json:"directory_create,omitzero"`
	DirectoryRemove    FileLogReOperationDirectoryRemove    `json:"directory_remove,omitzero"`
	FileModeSet        FileLogReOperationFileModeSet        `json:"file_mode_set,omitzero"`
}
