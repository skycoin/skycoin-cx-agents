package filelogjournal

// FilelogFileSnapshot is the content and permission of one file.
type FilelogFileSnapshot struct {
	Bytes          []byte                `json:"bytes,omitempty"`
	PermissionCode FilelogPermissionCode `json:"permission_code"`
}
