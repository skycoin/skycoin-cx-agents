package filelogun

// FileLogUnOperationPair is an operation holding everything it
// destroys, as Redo, and the operation that reverses it, as Undo.
type FileLogUnOperationPair struct {
	Redo FileLogUnOperation `json:"redo"`
	Undo FileLogUnOperation `json:"undo"`
}
