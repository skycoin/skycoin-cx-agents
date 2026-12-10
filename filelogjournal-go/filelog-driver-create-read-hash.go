package filelogjournal

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"path"
	"slices"
	"strings"
)

// FilelogDriverCreate returns a driver holding rootDirectory at the root.
func FilelogDriverCreate(rootDirectory FilelogDirectorySnapshot) (*FilelogDriver, error) {
	if err := rootDirectory.EntriesCheck(); err != nil {
		return nil, err
	}
	driver := &FilelogDriver{entries: map[FilelogPathText]FilelogDriverEntry{}}
	driver.directoryTreeInsert(FilelogPathRootText, rootDirectory)
	return driver, nil
}

// FileSnapshotRead returns a copy of the file at filePath.
func (driver *FilelogDriver) FileSnapshotRead(filePath FilelogPathText) (FilelogFileSnapshot, error) {
	entry, found := driver.entries[filePath]
	if !found || entry.Directory {
		return FilelogFileSnapshot{}, fmt.Errorf("%w: %s is not a file", FilelogOperationConflictError, filePath)
	}
	return FilelogFileSnapshot{Bytes: bytes.Clone(entry.Bytes), PermissionCode: entry.PermissionCode}, nil
}

// DirectorySnapshotCapture returns a copy of the directory at directoryPath
// and everything below it. The root's snapshot is the whole file system.
func (driver *FilelogDriver) DirectorySnapshotCapture(directoryPath FilelogPathText) (FilelogDirectorySnapshot, error) {
	entry, found := driver.entries[directoryPath]
	if !found || !entry.Directory {
		return FilelogDirectorySnapshot{}, fmt.Errorf("%w: %s is not a directory", FilelogOperationConflictError, directoryPath)
	}
	snapshot := FilelogDirectorySnapshot{PermissionCode: entry.PermissionCode}
	prefix := filelogDirectoryPrefix(directoryPath)
	for entryPath, below := range driver.entries {
		if entryPath != directoryPath && strings.HasPrefix(string(entryPath), prefix) {
			snapshot.Entries = append(snapshot.Entries, FilelogDirectoryEntry{
				RelativePathText: entryPath[len(prefix):],
				Directory:        below.Directory,
				PermissionCode:   below.PermissionCode,
				Bytes:            bytes.Clone(below.Bytes),
			})
		}
	}
	slices.SortFunc(snapshot.Entries, func(left, right FilelogDirectoryEntry) int {
		return strings.Compare(string(left.RelativePathText), string(right.RelativePathText))
	})
	return snapshot, nil
}

// StateHashBytes is the SHA-256 of every path, kind, permission and content,
// equal for two drivers exactly when they hold the same file system.
func (driver *FilelogDriver) StateHashBytes() [sha256.Size]byte {
	paths := make([]FilelogPathText, 0, len(driver.entries))
	for entryPath := range driver.entries {
		paths = append(paths, entryPath)
	}
	slices.Sort(paths)
	hash := sha256.New()
	for _, entryPath := range paths {
		entry := driver.entries[entryPath]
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
func (snapshot FilelogDirectorySnapshot) EntriesCheck() error {
	if err := snapshot.PermissionCode.RangeCheck(); err != nil {
		return err
	}
	directories := map[FilelogPathText]bool{".": true}
	for entryIndex, entry := range snapshot.Entries {
		if err := entry.RelativePathText.RelativeCleanCheck(); err != nil {
			return err
		}
		if err := entry.PermissionCode.RangeCheck(); err != nil {
			return err
		}
		if entryIndex > 0 && snapshot.Entries[entryIndex-1].RelativePathText >= entry.RelativePathText {
			return fmt.Errorf("%w: entry %s is not sorted after the one before", FilelogOperationInvalidError, entry.RelativePathText)
		}
		if !directories[FilelogPathText(path.Dir(string(entry.RelativePathText)))] {
			return fmt.Errorf("%w: entry %s has no directory above it", FilelogOperationInvalidError, entry.RelativePathText)
		}
		if entry.Directory {
			if len(entry.Bytes) > 0 {
				return fmt.Errorf("%w: directory entry %s has bytes", FilelogOperationInvalidError, entry.RelativePathText)
			}
			directories[entry.RelativePathText] = true
		}
	}
	return nil
}

// filelogDirectoryPrefix is what every path below directoryPath starts with.
func filelogDirectoryPrefix(directoryPath FilelogPathText) string {
	if directoryPath == FilelogPathRootText {
		return "/"
	}
	return string(directoryPath) + "/"
}

// directoryTreeInsert adds a checked directory snapshot at directoryPath.
func (driver *FilelogDriver) directoryTreeInsert(directoryPath FilelogPathText, snapshot FilelogDirectorySnapshot) {
	driver.entries[directoryPath] = FilelogDriverEntry{Directory: true, PermissionCode: snapshot.PermissionCode}
	prefix := filelogDirectoryPrefix(directoryPath)
	for _, entry := range snapshot.Entries {
		driver.entries[FilelogPathText(prefix)+entry.RelativePathText] = FilelogDriverEntry{
			Directory:      entry.Directory,
			PermissionCode: entry.PermissionCode,
			Bytes:          bytes.Clone(entry.Bytes),
		}
	}
}
