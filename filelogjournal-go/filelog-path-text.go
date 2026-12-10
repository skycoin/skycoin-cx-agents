package filelogjournal

// FilelogPathText is a slash separated path. A driver path is absolute
// and clean, such as /notes/today.txt. A directory entry path is relative.
type FilelogPathText string

// FilelogPathRootText is the root directory, which always exists.
const FilelogPathRootText FilelogPathText = "/"
