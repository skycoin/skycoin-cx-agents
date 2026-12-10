package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogReOperationFileRemove removes a file.
type FileLogReOperationFileRemove struct {
	PathText filelogdriver.FileLogPathText `json:"path"`
}
