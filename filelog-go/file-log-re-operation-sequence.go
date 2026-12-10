package filelog

// FileLogReOperationSequence is the redo only form kept on disk (Gray and
// Reuter 1993): operations as given, and trees replay may start from.
type FileLogReOperationSequence struct {
	Operations                []FileLogOperation                `json:"operations,omitempty"`
	FileTreesAtOperationIndex []FileLogFileTreeAtOperationIndex `json:"file_trees_at_operation_index,omitempty"`
}
