package filelogjournal

// FilelogOperationDirectoryRemove removes a directory and everything
// below it. RemovedDirectory keeps that tree, nil in a redo-only log.
type FilelogOperationDirectoryRemove struct {
	PathText         FilelogPathText           `json:"path"`
	RemovedDirectory *FilelogDirectorySnapshot `json:"removed_directory,omitempty"`
}
