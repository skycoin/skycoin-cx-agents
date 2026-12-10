package filelog

// FileLogOperationFileRemove removes a file. RemovedFile keeps its content
// and permission, nil in a Re sequence. Its inverse is FileCreate.
type FileLogOperationFileRemove struct {
	PathText    FileLogPathText      `json:"path"`
	RemovedFile *FileLogFileSnapshot `json:"removed_file,omitempty"`
}
