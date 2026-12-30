package agentserverapi

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// directoryCreateTree makes a root with a directory, a file and symlinks.
func directoryCreateTree(t *testing.T) (root, outside string) {
	t.Helper()
	root, outside = t.TempDir(), t.TempDir()
	for _, err := range []error{
		os.Mkdir(filepath.Join(root, "old"), 0o700),
		os.WriteFile(filepath.Join(root, "file"), nil, 0o600),
		os.Symlink("old", filepath.Join(root, "inside")),
		os.Symlink(outside, filepath.Join(root, "link")),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	return root, outside
}

// TestFunctionalDirectoryCreateAsOperatingSystem compares each answer with
// that of os.Mkdir on the same path of an equal tree.
func TestFunctionalDirectoryCreateAsOperatingSystem(t *testing.T) {
	for path, reason := range map[string]string{
		"new":        "",
		"new/":       "",
		"b c's: d":   "",
		"old/new":    "",
		"old//new":   "",
		"inside/new": "",
		"":           "File exists",
		".":          "File exists",
		"old":        "File exists",
		"old/":       "File exists",
		"file":       "File exists",
		"link":       "File exists",
		"new/deep":   "No such file or directory",
		"new/.":      "No such file or directory",
		"file/new":   "Not a directory",
	} {
		root, _ := directoryCreateTree(t)
		reference, _ := directoryCreateTree(t)
		err := DirectoryCreate(root, path)
		want := os.Mkdir(reference+"/"+path, 0o777)
		if (err == nil) != (want == nil) || (err == nil) != (reason == "") {
			t.Errorf("%q: %v, os.Mkdir gives %v", path, err, want)
			continue
		}
		if err == nil {
			made, madeErr := os.Stat(filepath.Join(root, path))
			wantMade, wantErr := os.Stat(filepath.Join(reference, path))
			if madeErr != nil || wantErr != nil || made.Mode() != wantMade.Mode() {
				t.Errorf("%q: made %v %v, os.Mkdir %v %v", path, made, madeErr, wantMade, wantErr)
			}
			continue
		}
		var number syscall.Errno
		if !errors.As(want, &number) || !strings.EqualFold(number.Error(), reason) || !strings.HasSuffix(err.Error(), "'/spiffs/"+path+"': "+reason) {
			t.Errorf("%q: %v, want %q, os.Mkdir gives %v", path, err, reason, want)
		}
		if _, err := os.Stat(filepath.Join(root, "new")); err == nil {
			t.Errorf("%q made the missing parent", path)
		}
	}
}

func TestFunctionalDirectoryCreateOutside(t *testing.T) {
	root, outside := directoryCreateTree(t)
	for _, path := range []string{"link/new", "../up", "old/../../up"} {
		if err := DirectoryCreate(root, path); err == nil || !strings.HasSuffix(err.Error(), ": Permission denied") {
			t.Errorf("%q: %v", path, err)
		}
	}
	if entries, err := os.ReadDir(outside); err != nil || len(entries) != 0 {
		t.Errorf("the directory outside holds %v, %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "up")); err == nil {
		t.Error("made a directory beside the root")
	}
}
