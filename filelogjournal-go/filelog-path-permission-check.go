package filelogjournal

import (
	"fmt"
	"path"
	"strings"
)

// AbsoluteCleanCheck fails unless the path is absolute and clean.
func (pathText FilelogPathText) AbsoluteCleanCheck() error {
	if !strings.HasPrefix(string(pathText), "/") || path.Clean(string(pathText)) != string(pathText) {
		return fmt.Errorf("%w: path %q is not absolute and clean", FilelogOperationInvalidError, pathText)
	}
	return nil
}

// RelativeCleanCheck fails unless the path is relative, clean and inside
// the directory it is relative to.
func (pathText FilelogPathText) RelativeCleanCheck() error {
	text := string(pathText)
	if text == "" || text == "." || text == ".." || strings.HasPrefix(text, "/") ||
		strings.HasPrefix(text, "../") || path.Clean(text) != text {
		return fmt.Errorf("%w: path %q is not relative and clean", FilelogOperationInvalidError, pathText)
	}
	return nil
}

// RangeCheck fails when the permission has bits above 0o7777.
func (permissionCode FilelogPermissionCode) RangeCheck() error {
	if permissionCode > 0o7777 {
		return fmt.Errorf("%w: permission %o is above 7777", FilelogOperationInvalidError, permissionCode)
	}
	return nil
}
