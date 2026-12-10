package filelog

// FileLogOperationFileCreate creates a file that does not exist, in a
// directory that does. Its inverse is FileRemove.
type FileLogOperationFileCreate struct {
	PathText    FileLogPathText     `json:"path"`
	CreatedFile FileLogFileSnapshot `json:"created_file"`
}
