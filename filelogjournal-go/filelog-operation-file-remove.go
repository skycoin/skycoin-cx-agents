package filelogjournal

// FilelogOperationFileRemove removes a file. RemovedFile keeps its content
// and permission, nil in a redo-only log. Its inverse is FileCreate.
type FilelogOperationFileRemove struct {
	PathText    FilelogPathText      `json:"path"`
	RemovedFile *FilelogFileSnapshot `json:"removed_file,omitempty"`
}
