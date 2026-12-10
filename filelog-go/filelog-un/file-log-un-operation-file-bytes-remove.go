package filelogun

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogUnOperationFileBytesRemove removes RemovedBytes from a file at
// OffsetIndex, and keeps them for the undo.
type FileLogUnOperationFileBytesRemove struct {
	PathText     filelogdriver.FileLogPathText `json:"path"`
	OffsetIndex  int                           `json:"offset"`
	RemovedBytes []byte                        `json:"removed_bytes,omitempty"`
}
