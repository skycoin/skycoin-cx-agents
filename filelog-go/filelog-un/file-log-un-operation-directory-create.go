package filelogun

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogUnOperationDirectoryCreate creates a directory that does not
// exist, with the entries of CreatedDirectory below it, usually none.
type FileLogUnOperationDirectoryCreate struct {
	PathText         filelogdriver.FileLogPathText          `json:"path"`
	CreatedDirectory filelogdriver.FileLogDirectorySnapshot `json:"created_directory"`
}
