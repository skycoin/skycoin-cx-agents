package filelogjournal

// FilelogRedoUndoLog is the invertible log (ARIES, Mohan et al. 1992). The
// first AppliedRecordCount records are applied to the driver it plays on.
type FilelogRedoUndoLog struct {
	Records            []FilelogRedoUndoRecord `json:"records,omitempty"`
	AppliedRecordCount int                     `json:"applied_record_count"`
}
