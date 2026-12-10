package filelogun

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogUnOperationFileRemove removes a file. RemovedFile keeps its content
// and permission. Its undo is FileCreate.
type FileLogUnOperationFileRemove struct {
	PathText    filelogdriver.FileLogPathText     `json:"path"`
	RemovedFile filelogdriver.FileLogFileSnapshot `json:"removed_file"`
}
