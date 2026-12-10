package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogReOperationFileBytesAppend adds Bytes at the end of a file.
type FileLogReOperationFileBytesAppend struct {
	PathText filelogdriver.FileLogPathText `json:"path"`
	Bytes    []byte                        `json:"bytes,omitempty"`
}
