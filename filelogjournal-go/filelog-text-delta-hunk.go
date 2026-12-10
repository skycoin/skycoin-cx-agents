package filelogjournal

// FilelogTextDeltaHunk replaces RemovedLines at OldLineIndex of the old
// text with AddedLines, which then start at NewLineIndex of the new text.
// The context lines are unchanged lines checked on both sides before
// applying. Indexes count lines from 0.
type FilelogTextDeltaHunk struct {
	OldLineIndex       int                   `json:"old_line_index"`
	NewLineIndex       int                   `json:"new_line_index"`
	ContextBeforeLines []FilelogTextLineText `json:"context_before_lines,omitempty"`
	RemovedLines       []FilelogTextLineText `json:"removed_lines,omitempty"`
	AddedLines         []FilelogTextLineText `json:"added_lines,omitempty"`
	ContextAfterLines  []FilelogTextLineText `json:"context_after_lines,omitempty"`
}
