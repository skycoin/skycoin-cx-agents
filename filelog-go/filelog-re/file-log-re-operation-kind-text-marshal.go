package filelogre

import (
	"fmt"
	"strconv"

	filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"
)

// String returns the kind's JSON name, or its number when it has none.
func (kind FileLogReOperationKind) String() string {
	if text, found := fileLogReOperationKindTexts[kind]; found {
		return text
	}
	return "FileLogReOperationKind(" + strconv.Itoa(int(kind)) + ")"
}

// MarshalText writes the kind's JSON name.
func (kind FileLogReOperationKind) MarshalText() ([]byte, error) {
	text, found := fileLogReOperationKindTexts[kind]
	if !found {
		return nil, fmt.Errorf("%w: unknown operation kind %d", filelogdriver.FileLogOperationInvalidError, int(kind))
	}
	return []byte(text), nil
}

// UnmarshalText reads a kind from its JSON name.
func (kind *FileLogReOperationKind) UnmarshalText(text []byte) error {
	for candidate, candidateText := range fileLogReOperationKindTexts {
		if candidateText == string(text) {
			*kind = candidate
			return nil
		}
	}
	return fmt.Errorf("%w: unknown operation kind %q", filelogdriver.FileLogOperationInvalidError, text)
}
