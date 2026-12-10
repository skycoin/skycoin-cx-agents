package filelogjournal

// FilelogRedoOnlyRecord is one operation of a redo-only log, as it was
// given, without what it destroys.
type FilelogRedoOnlyRecord struct {
	Operation FilelogOperation `json:"operation"`
}
