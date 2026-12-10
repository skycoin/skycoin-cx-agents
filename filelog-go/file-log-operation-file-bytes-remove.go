package filelog

// FileLogOperationFileBytesRemove removes RemovedByteCount bytes of a file
// from OffsetIndex. RemovedBytes keeps them, nil in a Re sequence.
type FileLogOperationFileBytesRemove struct {
	PathText         FileLogPathText `json:"path"`
	OffsetIndex      int             `json:"offset"`
	RemovedByteCount int             `json:"removed_byte_count"`
	RemovedBytes     []byte          `json:"removed_bytes,omitempty"`
}
