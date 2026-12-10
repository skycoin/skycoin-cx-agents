package filelog

// FileLogFileTreeAtOperationIndex is the whole file tree after the
// operations before OperationIndex, so replay starts at OperationIndex.
type FileLogFileTreeAtOperationIndex struct {
	OperationIndex int             `json:"operation_index"`
	FileTree       FileLogFileTree `json:"file_tree"`
}
