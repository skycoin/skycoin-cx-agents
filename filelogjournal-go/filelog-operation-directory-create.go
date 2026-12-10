package filelogjournal

// FilelogOperationDirectoryCreate creates a directory that does not
// exist, with the entries of CreatedDirectory below it, usually none.
type FilelogOperationDirectoryCreate struct {
	PathText         FilelogPathText          `json:"path"`
	CreatedDirectory FilelogDirectorySnapshot `json:"created_directory"`
}
