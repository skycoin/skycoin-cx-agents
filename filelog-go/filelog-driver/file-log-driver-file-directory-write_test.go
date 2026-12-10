package filelogdriver

import (
	"errors"
	"testing"
)

func fileLogTestDriver(t testing.TB) *FileLogDriver {
	t.Helper()
	driver, err := FileLogDriverCreate(FileLogFileTree{Entries: map[FileLogPathText]FileLogFileTreeEntry{
		"/":          {Directory: true, PermissionCode: 0o755},
		"/log.bin":   {PermissionCode: 0o644, Bytes: []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}},
		"/src":       {Directory: true, PermissionCode: 0o755},
		"/src/a.txt": {PermissionCode: 0o644, Bytes: []byte("alpha\n")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return driver
}

func TestFileLogDriverWriteInvalid(t *testing.T) {
	cases := map[string]func(driver *FileLogDriver) error{
		"FileCreateRelative":  func(driver *FileLogDriver) error { return driver.FileCreate("relative.txt", FileLogFileSnapshot{}) },
		"FileCreateUnclean":   func(driver *FileLogDriver) error { return driver.FileCreate("/src/../x", FileLogFileSnapshot{}) },
		"FileMoveOntoItself":  func(driver *FileLogDriver) error { return driver.FileMove("/log.bin", "/log.bin") },
		"PermissionRange":     func(driver *FileLogDriver) error { return driver.EntryPermissionCodeSet("/log.bin", 0o10000) },
		"DirectoryRemoveRoot": func(driver *FileLogDriver) error { return driver.DirectoryRemove("/") },
		"DirectoryCreateOrphanEntry": func(driver *FileLogDriver) error {
			return driver.DirectoryCreate("/d", FileLogDirectorySnapshot{Entries: []FileLogDirectoryEntry{{RelativePathText: "a/b"}}})
		},
		"FileBytesInsertNegative": func(driver *FileLogDriver) error { return driver.FileBytesInsert("/log.bin", -1, nil) },
		"FileBytesRemoveNegative": func(driver *FileLogDriver) error { return driver.FileBytesRemove("/log.bin", 0, -1) },
	}
	for caseName, write := range cases {
		driver := fileLogTestDriver(t)
		before := driver.FileTreeHashBytes()
		if err := write(driver); !errors.Is(err, FileLogOperationInvalidError) {
			t.Errorf("%s: want invalid, got %v", caseName, err)
		}
		if driver.FileTreeHashBytes() != before {
			t.Errorf("%s: an invalid write changed the driver", caseName)
		}
	}
}

func TestFileLogDriverWriteConflict(t *testing.T) {
	cases := map[string]func(driver *FileLogDriver) error{
		"FileCreateExists":       func(driver *FileLogDriver) error { return driver.FileCreate("/log.bin", FileLogFileSnapshot{}) },
		"FileCreateNoDirectory":  func(driver *FileLogDriver) error { return driver.FileCreate("/nowhere/a.txt", FileLogFileSnapshot{}) },
		"FileMoveOntoDirectory":  func(driver *FileLogDriver) error { return driver.FileMove("/log.bin", "/src") },
		"FileBytesRemovePastEnd": func(driver *FileLogDriver) error { return driver.FileBytesRemove("/log.bin", 8, 5) },
		"FileRemoveDirectory":    func(driver *FileLogDriver) error { return driver.FileRemove("/src") },
		"DirectoryRemoveFile":    func(driver *FileLogDriver) error { return driver.DirectoryRemove("/log.bin") },
	}
	for caseName, write := range cases {
		driver := fileLogTestDriver(t)
		before := driver.FileTreeHashBytes()
		if err := write(driver); !errors.Is(err, FileLogOperationConflictError) {
			t.Errorf("%s: want a conflict, got %v", caseName, err)
		}
		if driver.FileTreeHashBytes() != before {
			t.Errorf("%s: a conflicting write changed the driver", caseName)
		}
	}
}
