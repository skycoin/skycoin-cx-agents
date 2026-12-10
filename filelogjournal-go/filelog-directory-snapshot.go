package filelogjournal

// FilelogDirectorySnapshot is a directory and everything below it.
// Entries are sorted by relative path, so a parent comes before its children.
type FilelogDirectorySnapshot struct {
	PermissionCode FilelogPermissionCode   `json:"permission_code"`
	Entries        []FilelogDirectoryEntry `json:"entries,omitempty"`
}
