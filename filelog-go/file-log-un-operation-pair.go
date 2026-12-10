package filelog

// FileLogUnOperationPair is an operation holding everything it
// destroys, as Redo, and the operation that reverses it, as Undo.
type FileLogUnOperationPair struct {
	Redo FileLogOperation `json:"redo"`
	Undo FileLogOperation `json:"undo"`
}
