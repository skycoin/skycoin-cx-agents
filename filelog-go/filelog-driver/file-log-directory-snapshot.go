package filelogdriver

// FileLogDirectorySnapshot is a directory and everything below it.
// Entries are sorted by relative path, so a parent comes before its children.
type FileLogDirectorySnapshot struct {
	PermissionCode FileLogPermissionCode   `json:"permission_code"`
	Entries        []FileLogDirectoryEntry `json:"entries,omitempty"`
}
