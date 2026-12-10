package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogReOperationFileBytesRemove removes RemovedByteCount bytes of a
// file from OffsetIndex.
type FileLogReOperationFileBytesRemove struct {
	PathText         filelogdriver.FileLogPathText `json:"path"`
	OffsetIndex      int                           `json:"offset"`
	RemovedByteCount int                           `json:"removed_byte_count"`
}
