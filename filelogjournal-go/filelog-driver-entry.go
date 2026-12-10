package filelogjournal

// FilelogDriverEntry is a file or a directory held by a FilelogDriver.
type FilelogDriverEntry struct {
	Directory      bool
	PermissionCode FilelogPermissionCode
	Bytes          []byte
}
