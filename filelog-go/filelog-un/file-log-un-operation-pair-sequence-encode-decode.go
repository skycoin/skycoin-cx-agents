package filelogun

import (
	"encoding/json"
	"fmt"

	filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"
)

// FileLogUnOperationPairSequenceEncode returns the JSON form of a Un pair
// sequence, for disk. It fails on an unknown kind or an applied count past the end.
func FileLogUnOperationPairSequenceEncode(sequence FileLogUnOperationPairSequence) ([]byte, error) {
	if err := sequence.appliedPairCountCheck(); err != nil {
		return nil, err
	}
	return json.Marshal(sequence)
}

// FileLogUnOperationPairSequenceDecode reads a pair sequence from its
// JSON form.
func FileLogUnOperationPairSequenceDecode(encoded []byte) (FileLogUnOperationPairSequence, error) {
	var sequence FileLogUnOperationPairSequence
	if err := json.Unmarshal(encoded, &sequence); err != nil {
		return FileLogUnOperationPairSequence{}, err
	}
	return sequence, sequence.appliedPairCountCheck()
}

func (sequence FileLogUnOperationPairSequence) appliedPairCountCheck() error {
	if sequence.AppliedPairCount < 0 || sequence.AppliedPairCount > len(sequence.Pairs) {
		return fmt.Errorf("%w: %d applied pairs in a sequence of %d", filelogdriver.FileLogOperationInvalidError, sequence.AppliedPairCount, len(sequence.Pairs))
	}
	return nil
}
