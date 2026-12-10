package filelogjournal

// FilelogOperationFileModeSet sets the permission of a file or directory.
// PreviousPermissionCode keeps the old one, nil in a redo-only log.
type FilelogOperationFileModeSet struct {
	PathText               FilelogPathText        `json:"path"`
	PermissionCode         FilelogPermissionCode  `json:"permission_code"`
	PreviousPermissionCode *FilelogPermissionCode `json:"previous_permission_code,omitempty"`
}
