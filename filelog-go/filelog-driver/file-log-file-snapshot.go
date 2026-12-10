package filelogdriver

// FileLogFileSnapshot is the content and permission of one file.
type FileLogFileSnapshot struct {
	Bytes          []byte                `json:"bytes,omitempty"`
	PermissionCode FileLogPermissionCode `json:"permission_code"`
}
