package agentserverapi

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// RunClientDirectoryCreate is the mkdir operation of a run client. It makes
// the one directory that pathFile names, relative to root, as mkdir(2) does.
func RunClientDirectoryCreate(root, pathFile string) error {
	content, err := os.ReadFile(pathFile)
	if err != nil {
		return err
	}
	return DirectoryCreate(root, string(content))
}

// DirectoryCreate makes directory, a slash separated path below root. The
// error ends in ": " and the reason in the words of Linux, which the LLM reads.
func DirectoryCreate(root, directory string) error {
	below := strings.TrimLeft(directory, "/")
	if below == "" {
		below = "."
	}
	rootDirectory, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = rootDirectory.Close() }()
	if err := rootDirectory.Mkdir(below, 0o777); err != nil {
		return fmt.Errorf("mkdir: cannot create directory '/spiffs/%s': %s", directory, directoryCreateReasonText(err))
	}
	return nil
}

// directoryCreateReasonText spells the reason of err as mkdir(1) prints it. The
// refusal of os.Root to leave the root reads as a missing permission.
func directoryCreateReasonText(err error) string {
	var pathError *fs.PathError
	if errors.As(err, &pathError) {
		err = pathError.Err
	}
	reason := err.Error()
	if reason == "path escapes from parent" {
		return "Permission denied"
	}
	return strings.ToUpper(reason[:1]) + reason[1:]
}
