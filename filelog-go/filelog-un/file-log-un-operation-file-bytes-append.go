package filelogun

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogUnOperationFileBytesAppend adds Bytes at the end of a file.
type FileLogUnOperationFileBytesAppend struct {
	PathText filelogdriver.FileLogPathText `json:"path"`
	Bytes    []byte                        `json:"bytes,omitempty"`
}
