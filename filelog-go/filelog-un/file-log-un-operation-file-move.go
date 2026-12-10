package filelogun

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogUnOperationFileMove moves a file. TargetOverwrittenFile keeps a file
// it replaced. SourceReplacementFile, set only in an undo, goes at the source.
type FileLogUnOperationFileMove struct {
	SourcePathText        filelogdriver.FileLogPathText      `json:"source_path"`
	TargetPathText        filelogdriver.FileLogPathText      `json:"target_path"`
	TargetOverwrittenFile *filelogdriver.FileLogFileSnapshot `json:"target_overwritten_file,omitempty"`
	SourceReplacementFile *filelogdriver.FileLogFileSnapshot `json:"source_replacement_file,omitempty"`
}
