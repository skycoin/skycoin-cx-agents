package filelogun

import (
	filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"
	filelogre "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-re"
)

// FileLogUnOperationFileTextDeltaApply changes the lines of a text file.
// The hunks hold the removed lines, so its undo swaps them with the added.
type FileLogUnOperationFileTextDeltaApply struct {
	PathText filelogdriver.FileLogPathText    `json:"path"`
	Hunks    []filelogre.FileLogTextDeltaHunk `json:"hunks,omitempty"`
}
