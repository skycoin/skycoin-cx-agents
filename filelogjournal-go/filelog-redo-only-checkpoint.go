package filelogjournal

// FilelogRedoOnlyCheckpoint is the whole file system after the first
// RecordCount records of a redo-only log.
type FilelogRedoOnlyCheckpoint struct {
	RecordCount   int                      `json:"record_count"`
	RootDirectory FilelogDirectorySnapshot `json:"root_directory"`
}
