package filelog

// FileLogOperationFileBytesInsert puts Bytes into a file before the byte
// at OffsetIndex, or at the end when OffsetIndex is the file length.
type FileLogOperationFileBytesInsert struct {
	PathText    FileLogPathText `json:"path"`
	OffsetIndex int             `json:"offset"`
	Bytes       []byte          `json:"bytes,omitempty"`
}
