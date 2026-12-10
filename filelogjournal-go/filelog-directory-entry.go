package filelogjournal

// FilelogDirectoryEntry is a file or a directory below a directory, at a
// path relative to it. Bytes is empty for a directory.
type FilelogDirectoryEntry struct {
	RelativePathText FilelogPathText       `json:"relative_path"`
	Directory        bool                  `json:"directory,omitempty"`
	PermissionCode   FilelogPermissionCode `json:"permission_code"`
	Bytes            []byte                `json:"bytes,omitempty"`
}
