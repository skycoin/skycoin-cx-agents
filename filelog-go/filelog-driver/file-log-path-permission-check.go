package filelogdriver

import (
	"fmt"
	"path"
	"strings"
)

// AbsoluteCleanCheck fails unless the path is absolute and clean.
func (pathText FileLogPathText) AbsoluteCleanCheck() error {
	if !strings.HasPrefix(string(pathText), "/") || path.Clean(string(pathText)) != string(pathText) {
		return fmt.Errorf("%w: path %q is not absolute and clean", FileLogOperationInvalidError, pathText)
	}
	return nil
}

// RelativeCleanCheck fails unless the path is relative, clean and inside
// the directory it is relative to.
func (pathText FileLogPathText) RelativeCleanCheck() error {
	text := string(pathText)
	if text == "" || text == "." || text == ".." || strings.HasPrefix(text, "/") ||
		strings.HasPrefix(text, "../") || path.Clean(text) != text {
		return fmt.Errorf("%w: path %q is not relative and clean", FileLogOperationInvalidError, pathText)
	}
	return nil
}

// RangeCheck fails when the permission has bits above 0o7777.
func (permissionCode FileLogPermissionCode) RangeCheck() error {
	if permissionCode > 0o7777 {
		return fmt.Errorf("%w: permission %o is above 7777", FileLogOperationInvalidError, permissionCode)
	}
	return nil
}
