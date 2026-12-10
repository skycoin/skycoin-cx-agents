package filelogdriver

// FileLogFileTree maps each absolute path to a file or a directory with its
// content and permission. The root is always a directory.
type FileLogFileTree struct {
	Entries map[FileLogPathText]FileLogFileTreeEntry `json:"entries"`
}
