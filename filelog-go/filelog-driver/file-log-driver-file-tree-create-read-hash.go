package filelogdriver

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"path"
	"slices"
	"strings"
)

// FileLogFileTreeEmptyCreate returns a file tree holding only the root, with
// FileLogPermissionCodeRootDefault, which a replay starts from.
func FileLogFileTreeEmptyCreate() FileLogFileTree {
	return FileLogFileTree{Entries: map[FileLogPathText]FileLogFileTreeEntry{
		FileLogPathRootText: {Directory: true, PermissionCode: FileLogPermissionCodeRootDefault},
	}}
}

// FileLogDriverCreate returns a driver holding a copy of fileTree.
func FileLogDriverCreate(fileTree FileLogFileTree) (*FileLogDriver, error) {
	if err := fileTree.EntriesCheck(); err != nil {
		return nil, err
	}
	return &FileLogDriver{fileTree: fileTree.Copy()}, nil
}

// FileTreeCopy returns a copy of the file tree the driver holds.
func (driver *FileLogDriver) FileTreeCopy() FileLogFileTree {
	return driver.fileTree.Copy()
}

// Copy returns a copy of the tree that shares no byte slice with it.
func (fileTree FileLogFileTree) Copy() FileLogFileTree {
	copied := FileLogFileTree{Entries: make(map[FileLogPathText]FileLogFileTreeEntry, len(fileTree.Entries))}
	for entryPath, entry := range fileTree.Entries {
		entry.Bytes = bytes.Clone(entry.Bytes)
		copied.Entries[entryPath] = entry
	}
	return copied
}

// EntriesCheck fails unless the root is a directory and every other path is
// absolute and clean, below a directory, with its permission in range.
func (fileTree FileLogFileTree) EntriesCheck() error {
	if root, found := fileTree.Entries[FileLogPathRootText]; !found || !root.Directory {
		return fmt.Errorf("%w: the file tree has no root directory", FileLogOperationInvalidError)
	}
	for entryPath, entry := range fileTree.Entries {
		if err := entryPath.AbsoluteCleanCheck(); err != nil {
			return err
		}
		if err := entry.PermissionCode.RangeCheck(); err != nil {
			return err
		}
		if entry.Directory && len(entry.Bytes) > 0 {
			return fmt.Errorf("%w: directory %s has bytes", FileLogOperationInvalidError, entryPath)
		}
		if entryPath == FileLogPathRootText {
			continue
		}
		if parent, found := fileTree.Entries[FileLogPathText(path.Dir(string(entryPath)))]; !found || !parent.Directory {
			return fmt.Errorf("%w: %s has no directory above it", FileLogOperationInvalidError, entryPath)
		}
	}
	return nil
}

// FileSnapshotRead returns a copy of the file at filePath.
func (driver *FileLogDriver) FileSnapshotRead(filePath FileLogPathText) (FileLogFileSnapshot, error) {
	entry, err := driver.fileEntryRead(filePath)
	if err != nil {
		return FileLogFileSnapshot{}, err
	}
	return FileLogFileSnapshot{Bytes: bytes.Clone(entry.Bytes), PermissionCode: entry.PermissionCode}, nil
}

// FileByteCountRead returns the length of the file at filePath.
func (driver *FileLogDriver) FileByteCountRead(filePath FileLogPathText) (int, error) {
	entry, err := driver.fileEntryRead(filePath)
	return len(entry.Bytes), err
}

// FileBytesRead returns a copy of byteCount bytes of a file from offsetIndex.
func (driver *FileLogDriver) FileBytesRead(filePath FileLogPathText, offsetIndex, byteCount int) ([]byte, error) {
	entry, err := driver.fileEntryRead(filePath)
	if err != nil {
		return nil, err
	}
	if err := fileLogByteRangeCheck(filePath, len(entry.Bytes), offsetIndex, byteCount); err != nil {
		return nil, err
	}
	return bytes.Clone(entry.Bytes[offsetIndex : offsetIndex+byteCount]), nil
}

// EntryPermissionCodeRead returns the permission of a file or a directory.
func (driver *FileLogDriver) EntryPermissionCodeRead(entryPath FileLogPathText) (FileLogPermissionCode, error) {
	if err := entryPath.AbsoluteCleanCheck(); err != nil {
		return 0, err
	}
	entry, found := driver.fileTree.Entries[entryPath]
	if !found {
		return 0, fmt.Errorf("%w: %s does not exist", FileLogOperationConflictError, entryPath)
	}
	return entry.PermissionCode, nil
}

// DirectorySnapshotRead returns a copy of the directory at directoryPath
// and everything below it.
func (driver *FileLogDriver) DirectorySnapshotRead(directoryPath FileLogPathText) (FileLogDirectorySnapshot, error) {
	if err := directoryPath.AbsoluteCleanCheck(); err != nil {
		return FileLogDirectorySnapshot{}, err
	}
	entry, found := driver.fileTree.Entries[directoryPath]
	if !found || !entry.Directory {
		return FileLogDirectorySnapshot{}, fmt.Errorf("%w: %s is not a directory", FileLogOperationConflictError, directoryPath)
	}
	snapshot := FileLogDirectorySnapshot{PermissionCode: entry.PermissionCode}
	prefix := fileLogDirectoryPrefix(directoryPath)
	for entryPath, below := range driver.fileTree.Entries {
		if entryPath != directoryPath && strings.HasPrefix(string(entryPath), prefix) {
			snapshot.Entries = append(snapshot.Entries, FileLogDirectoryEntry{
				RelativePathText: entryPath[len(prefix):],
				Directory:        below.Directory,
				PermissionCode:   below.PermissionCode,
				Bytes:            bytes.Clone(below.Bytes),
			})
		}
	}
	slices.SortFunc(snapshot.Entries, func(left, right FileLogDirectoryEntry) int {
		return strings.Compare(string(left.RelativePathText), string(right.RelativePathText))
	})
	return snapshot, nil
}

// FileTreeHashBytes is the SHA-256 of every path, kind, permission and content,
// equal for two drivers exactly when they hold the same file tree.
func (driver *FileLogDriver) FileTreeHashBytes() [sha256.Size]byte {
	paths := make([]FileLogPathText, 0, len(driver.fileTree.Entries))
	for entryPath := range driver.fileTree.Entries {
		paths = append(paths, entryPath)
	}
	slices.Sort(paths)
	hash := sha256.New()
	for _, entryPath := range paths {
		entry := driver.fileTree.Entries[entryPath]
		var header []byte
		header = binary.AppendUvarint(header, uint64(len(entryPath)))
		header = append(header, entryPath...)
		if entry.Directory {
			header = append(header, 'd')
		} else {
			header = append(header, 'f')
		}
		header = binary.AppendUvarint(header, uint64(entry.PermissionCode))
		header = binary.AppendUvarint(header, uint64(len(entry.Bytes)))
		hash.Write(header)
		hash.Write(entry.Bytes)
	}
	return [sha256.Size]byte(hash.Sum(nil))
}

// EntriesCheck fails unless the permissions are in range and the entries
// are sorted, relative and clean, each below a directory listed before it.
func (snapshot FileLogDirectorySnapshot) EntriesCheck() error {
	if err := snapshot.PermissionCode.RangeCheck(); err != nil {
		return err
	}
	directories := map[FileLogPathText]bool{".": true}
	for entryIndex, entry := range snapshot.Entries {
		if err := entry.RelativePathText.RelativeCleanCheck(); err != nil {
			return err
		}
		if err := entry.PermissionCode.RangeCheck(); err != nil {
			return err
		}
		if entryIndex > 0 && snapshot.Entries[entryIndex-1].RelativePathText >= entry.RelativePathText {
			return fmt.Errorf("%w: entry %s is not sorted after the one before", FileLogOperationInvalidError, entry.RelativePathText)
		}
		if !directories[FileLogPathText(path.Dir(string(entry.RelativePathText)))] {
			return fmt.Errorf("%w: entry %s has no directory above it", FileLogOperationInvalidError, entry.RelativePathText)
		}
		if entry.Directory {
			if len(entry.Bytes) > 0 {
				return fmt.Errorf("%w: directory entry %s has bytes", FileLogOperationInvalidError, entry.RelativePathText)
			}
			directories[entry.RelativePathText] = true
		}
	}
	return nil
}

// fileLogDirectoryPrefix is what every path below directoryPath starts with.
func fileLogDirectoryPrefix(directoryPath FileLogPathText) string {
	if directoryPath == FileLogPathRootText {
		return "/"
	}
	return string(directoryPath) + "/"
}
