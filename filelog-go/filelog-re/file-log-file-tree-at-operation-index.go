package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogFileTreeAtOperationIndex is the whole file tree after the
// operations before OperationIndex, so replay starts at OperationIndex.
type FileLogFileTreeAtOperationIndex struct {
	OperationIndex int                           `json:"operation_index"`
	FileTree       filelogdriver.FileLogFileTree `json:"file_tree"`
}
