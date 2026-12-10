package filelogjournal

// FilelogOperationFileBytesAppend adds Bytes at the end of a file.
type FilelogOperationFileBytesAppend struct {
	PathText FilelogPathText `json:"path"`
	Bytes    []byte          `json:"bytes,omitempty"`
}
