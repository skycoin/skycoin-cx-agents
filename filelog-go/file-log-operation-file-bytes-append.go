package filelog

// FileLogOperationFileBytesAppend adds Bytes at the end of a file.
type FileLogOperationFileBytesAppend struct {
	PathText FileLogPathText `json:"path"`
	Bytes    []byte          `json:"bytes,omitempty"`
}
