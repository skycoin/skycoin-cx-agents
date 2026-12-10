package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogReOperationFileTextDeltaApply changes the lines of a text file.
type FileLogReOperationFileTextDeltaApply struct {
	PathText filelogdriver.FileLogPathText `json:"path"`
	Hunks    []FileLogTextDeltaHunk        `json:"hunks,omitempty"`
}
