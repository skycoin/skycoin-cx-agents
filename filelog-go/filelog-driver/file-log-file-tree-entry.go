package filelogdriver

// FileLogFileTreeEntry is a file or a directory of a FileLogFileTree.
// Bytes is empty for a directory.
type FileLogFileTreeEntry struct {
	Directory      bool                  `json:"directory,omitempty"`
	PermissionCode FileLogPermissionCode `json:"permission_code"`
	Bytes          []byte                `json:"bytes,omitempty"`
}
