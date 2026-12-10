package filelogjournal

import (
	"fmt"
	"strconv"
)

// String returns the kind's JSON name, or its number when it has none.
func (kind FilelogOperationKind) String() string {
	if text, found := filelogOperationKindTexts[kind]; found {
		return text
	}
	return "FilelogOperationKind(" + strconv.Itoa(int(kind)) + ")"
}

// MarshalText writes the kind's JSON name.
func (kind FilelogOperationKind) MarshalText() ([]byte, error) {
	text, found := filelogOperationKindTexts[kind]
	if !found {
		return nil, fmt.Errorf("%w: unknown operation kind %d", FilelogOperationInvalidError, int(kind))
	}
	return []byte(text), nil
}

// UnmarshalText reads a kind from its JSON name.
func (kind *FilelogOperationKind) UnmarshalText(text []byte) error {
	for candidate, candidateText := range filelogOperationKindTexts {
		if candidateText == string(text) {
			*kind = candidate
			return nil
		}
	}
	return fmt.Errorf("%w: unknown operation kind %q", FilelogOperationInvalidError, text)
}
