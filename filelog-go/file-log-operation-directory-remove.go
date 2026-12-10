package filelog

// FileLogOperationDirectoryRemove removes a directory and everything
// below it. RemovedDirectory keeps that tree, nil in a Re sequence.
type FileLogOperationDirectoryRemove struct {
	PathText         FileLogPathText           `json:"path"`
	RemovedDirectory *FileLogDirectorySnapshot `json:"removed_directory,omitempty"`
}
