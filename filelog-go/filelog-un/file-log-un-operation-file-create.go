package filelogun

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogUnOperationFileCreate creates a file that does not exist, in a
// directory that does. Its undo is FileRemove.
type FileLogUnOperationFileCreate struct {
	PathText    filelogdriver.FileLogPathText     `json:"path"`
	CreatedFile filelogdriver.FileLogFileSnapshot `json:"created_file"`
}
