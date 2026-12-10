package filelog

// FileLogOperationFileTextDeltaApply changes the lines of a text file.
// Its inverse swaps the removed and added lines of each hunk.
type FileLogOperationFileTextDeltaApply struct {
	PathText FileLogPathText        `json:"path"`
	Hunks    []FileLogTextDeltaHunk `json:"hunks,omitempty"`
}
