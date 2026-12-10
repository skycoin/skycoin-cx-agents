package filelogjournal

import "errors"

// FilelogOperationConflictError is wrapped by every error where the file
// system does not match what an operation expects, so nothing is changed.
var FilelogOperationConflictError = errors.New("filelogjournal: the file system does not match the operation")

// FilelogOperationInvalidError is wrapped by every error where an
// operation or a log is malformed, whatever the file system holds.
var FilelogOperationInvalidError = errors.New("filelogjournal: the operation is malformed")
