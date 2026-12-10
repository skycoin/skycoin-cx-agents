package filelogre

// FileLogTextDeltaHunk replaces RemovedLines at OldLineIndex (from 0) with
// AddedLines at NewLineIndex. Context lines are checked unchanged around them.
type FileLogTextDeltaHunk struct {
	OldLineIndex       int                   `json:"old_line_index"`
	NewLineIndex       int                   `json:"new_line_index"`
	ContextBeforeLines []FileLogTextLineText `json:"context_before_lines,omitempty"`
	RemovedLines       []FileLogTextLineText `json:"removed_lines,omitempty"`
	AddedLines         []FileLogTextLineText `json:"added_lines,omitempty"`
	ContextAfterLines  []FileLogTextLineText `json:"context_after_lines,omitempty"`
}
