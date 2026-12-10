package filelogjournal

// FilelogOperationFileBytesRemove removes RemovedByteCount bytes of a file
// from OffsetIndex. RemovedBytes keeps them, nil in a redo-only log.
type FilelogOperationFileBytesRemove struct {
	PathText         FilelogPathText `json:"path"`
	OffsetIndex      int             `json:"offset"`
	RemovedByteCount int             `json:"removed_byte_count"`
	RemovedBytes     []byte          `json:"removed_bytes,omitempty"`
}
