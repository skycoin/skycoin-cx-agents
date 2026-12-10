package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogReOperationFileCreate creates a file that does not exist, in a
// directory that does.
type FileLogReOperationFileCreate struct {
	PathText    filelogdriver.FileLogPathText     `json:"path"`
	CreatedFile filelogdriver.FileLogFileSnapshot `json:"created_file"`
}
