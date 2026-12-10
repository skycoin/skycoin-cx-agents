package filelogjournal

// FilelogRedoUndoRecord is an operation holding everything it destroys,
// and the operation that undoes it.
type FilelogRedoUndoRecord struct {
	Operation FilelogOperation `json:"operation"`
	Inverse   FilelogOperation `json:"inverse"`
}
