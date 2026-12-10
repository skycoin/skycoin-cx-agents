package filelogun

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogUnOperationDirectoryRemove removes a directory and everything
// below it. RemovedDirectory keeps that tree.
type FileLogUnOperationDirectoryRemove struct {
	PathText         filelogdriver.FileLogPathText          `json:"path"`
	RemovedDirectory filelogdriver.FileLogDirectorySnapshot `json:"removed_directory"`
}
