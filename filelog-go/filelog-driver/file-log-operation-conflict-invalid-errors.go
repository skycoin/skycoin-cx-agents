package filelogdriver

import "errors"

// FileLogOperationConflictError is wrapped by every error where the file
// system does not match what an operation expects, so nothing is changed.
var FileLogOperationConflictError = errors.New("filelog: the file system does not match the operation")

// FileLogOperationInvalidError is wrapped by every error where an
// operation or a sequence is malformed, whatever the file tree holds.
var FileLogOperationInvalidError = errors.New("filelog: the operation is malformed")
