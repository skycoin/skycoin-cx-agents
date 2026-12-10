package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogReOperationFileModeSet sets the permission of a file or directory.
type FileLogReOperationFileModeSet struct {
	PathText       filelogdriver.FileLogPathText       `json:"path"`
	PermissionCode filelogdriver.FileLogPermissionCode `json:"permission_code"`
}
