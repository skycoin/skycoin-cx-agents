package filelogjournal

// FilelogRedoOnlyLog is the forward only log (Gray and Reuter 1993, event
// sourcing), the form kept on disk. FilelogRedoUndoLogBuild makes it invertible.
type FilelogRedoOnlyLog struct {
	Records     []FilelogRedoOnlyRecord     `json:"records,omitempty"`
	Checkpoints []FilelogRedoOnlyCheckpoint `json:"checkpoints,omitempty"`
}
