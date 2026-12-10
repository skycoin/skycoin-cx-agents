// Package filelogdriver holds a file tree in memory and changes it by
// primitive file operations, each of which changes nothing when it fails.
package filelogdriver

// FileLogDriver holds a file tree in memory and changes it by primitive
// operations. It owns the tree's byte slices and copies them in and out.
type FileLogDriver struct {
	fileTree FileLogFileTree
}
