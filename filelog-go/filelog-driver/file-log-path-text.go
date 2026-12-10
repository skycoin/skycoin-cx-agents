package filelogdriver

// FileLogPathText is a slash separated path. A driver path is absolute
// and clean, such as /notes/today.txt. A directory entry path is relative.
type FileLogPathText string

// FileLogPathRootText is the root directory, which always exists.
const FileLogPathRootText FileLogPathText = "/"
