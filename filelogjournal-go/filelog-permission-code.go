package filelogjournal

// FilelogPermissionCode is the Unix permission bits of a file or a
// directory, 0 to 0o7777, such as 0o644.
type FilelogPermissionCode uint32

// FilelogPermissionCodeRootDefault is the permission of the root of an
// empty driver, the state a redo-only log starts from.
const FilelogPermissionCodeRootDefault FilelogPermissionCode = 0o755
