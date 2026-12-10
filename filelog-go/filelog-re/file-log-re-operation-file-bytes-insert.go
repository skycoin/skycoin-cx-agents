package filelogre

import filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"

// FileLogReOperationFileBytesInsert puts Bytes into a file before the byte
// at OffsetIndex, or at the end when OffsetIndex is the file length.
type FileLogReOperationFileBytesInsert struct {
	PathText    filelogdriver.FileLogPathText `json:"path"`
	OffsetIndex int                           `json:"offset"`
	Bytes       []byte                        `json:"bytes,omitempty"`
}
