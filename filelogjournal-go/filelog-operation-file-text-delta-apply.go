package filelogjournal

// FilelogOperationFileTextDeltaApply changes the lines of a text file.
// Its inverse swaps the removed and added lines of each hunk.
type FilelogOperationFileTextDeltaApply struct {
	PathText FilelogPathText        `json:"path"`
	Hunks    []FilelogTextDeltaHunk `json:"hunks,omitempty"`
}
