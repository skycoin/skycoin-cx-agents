package filelogdriver

// FileLogDirectoryEntry is a file or a directory below a directory, at a
// path relative to it. Bytes is empty for a directory.
type FileLogDirectoryEntry struct {
	RelativePathText FileLogPathText       `json:"relative_path"`
	Directory        bool                  `json:"directory,omitempty"`
	PermissionCode   FileLogPermissionCode `json:"permission_code"`
	Bytes            []byte                `json:"bytes,omitempty"`
}
