package filelog

// FileLogPermissionCode is the Unix permission bits of a file or a
// directory, 0 to 0o7777, such as 0o644.
type FileLogPermissionCode uint32

// FileLogPermissionCodeRootDefault is the permission of the root of an
// empty file tree, which a Re sequence starts from.
const FileLogPermissionCodeRootDefault FileLogPermissionCode = 0o755
