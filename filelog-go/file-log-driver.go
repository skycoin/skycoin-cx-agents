package filelog

// FileLogDriver applies operations to the file tree it holds in memory.
// It owns the tree's byte slices and copies them in and out.
type FileLogDriver struct {
	fileTree FileLogFileTree
}
