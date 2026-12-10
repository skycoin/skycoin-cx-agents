package filelogjournal

// FilelogOperationFileCreate creates a file that does not exist, in a
// directory that does. Its inverse is FileRemove.
type FilelogOperationFileCreate struct {
	PathText    FilelogPathText     `json:"path"`
	CreatedFile FilelogFileSnapshot `json:"created_file"`
}
