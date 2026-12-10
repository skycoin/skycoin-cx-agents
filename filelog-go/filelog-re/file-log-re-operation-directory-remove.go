package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogReOperationDirectoryRemove removes a directory and everything
// below it.
type FileLogReOperationDirectoryRemove struct {
	PathText filelogdriver.FileLogPathText `json:"path"`
}
