package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogReOperationFileMove moves a file, replacing a file at the target.
type FileLogReOperationFileMove struct {
	SourcePathText filelogdriver.FileLogPathText `json:"source_path"`
	TargetPathText filelogdriver.FileLogPathText `json:"target_path"`
}
