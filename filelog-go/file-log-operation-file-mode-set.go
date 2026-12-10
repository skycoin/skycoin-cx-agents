package filelog

// FileLogOperationFileModeSet sets the permission of a file or directory.
// PreviousPermissionCode keeps the old one, nil in a Re sequence.
type FileLogOperationFileModeSet struct {
	PathText               FileLogPathText        `json:"path"`
	PermissionCode         FileLogPermissionCode  `json:"permission_code"`
	PreviousPermissionCode *FileLogPermissionCode `json:"previous_permission_code,omitempty"`
}
