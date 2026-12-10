package filelogjournal

// FilelogDriver is a file system held in memory, each absolute path mapped
// to a file or directory. It owns its byte slices and copies them in and out.
type FilelogDriver struct {
	entries map[FilelogPathText]FilelogDriverEntry
}
