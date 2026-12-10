package filelogun

import (
	"fmt"

	filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"
	filelogre "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-re"
)

// OperationApplyAppend applies a Re operation to the driver and appends its
// pair after the applied ones, dropping the pairs that were played backward.
func (sequence *FileLogUnOperationPairSequence) OperationApplyAppend(driver *filelogdriver.FileLogDriver, operation filelogre.FileLogReOperation) error {
	pair, err := FileLogUnOperationPairCapture(driver, operation)
	if err != nil {
		return err
	}
	if err := filelogre.FileLogReOperationApply(driver, operation); err != nil {
		return err
	}
	sequence.Pairs = append(sequence.Pairs[:sequence.AppliedPairCount], pair)
	sequence.AppliedPairCount++
	return nil
}

// OperationForwardPlay applies the Redo of the next pair, or returns a
// conflict and changes nothing when the driver is not in its prior state.
func (sequence *FileLogUnOperationPairSequence) OperationForwardPlay(driver *filelogdriver.FileLogDriver) error {
	if sequence.AppliedPairCount >= len(sequence.Pairs) {
		return fmt.Errorf("%w: every pair is applied", filelogdriver.FileLogOperationInvalidError)
	}
	pair := sequence.Pairs[sequence.AppliedPairCount]
	captured, err := fileLogUnOperationPairRecapture(driver, pair.Redo)
	if err != nil {
		return err
	}
	if !fileLogUnOperationsEqual(captured.Redo, pair.Redo) || !fileLogUnOperationsEqual(captured.Undo, pair.Undo) {
		return fmt.Errorf("%w: pair %d was made on another tree", filelogdriver.FileLogOperationConflictError, sequence.AppliedPairCount)
	}
	if err := fileLogUnOperationMutate(driver, pair.Redo); err != nil {
		return err
	}
	sequence.AppliedPairCount++
	return nil
}

// OperationBackwardPlay applies the Undo of the newest applied pair, or
// returns a conflict and changes nothing when the driver is not as it left.
func (sequence *FileLogUnOperationPairSequence) OperationBackwardPlay(driver *filelogdriver.FileLogDriver) error {
	if sequence.AppliedPairCount <= 0 {
		return fmt.Errorf("%w: no pair is applied", filelogdriver.FileLogOperationInvalidError)
	}
	if _, err := FileLogUnOperationApply(driver, sequence.Pairs[sequence.AppliedPairCount-1].Undo); err != nil {
		return fmt.Errorf("pair %d: %w", sequence.AppliedPairCount-1, err)
	}
	sequence.AppliedPairCount--
	return nil
}

// FileLogUnOperationPairSequenceBuild replays a Re sequence on a driver at its
// starting tree and returns the applied Un pairs. The driver ends at the last tree.
func FileLogUnOperationPairSequenceBuild(reSequence filelogre.FileLogReOperationSequence, driver *filelogdriver.FileLogDriver) (FileLogUnOperationPairSequence, error) {
	pairSequence := FileLogUnOperationPairSequence{Pairs: make([]FileLogUnOperationPair, 0, len(reSequence.Operations))}
	for operationIndex, operation := range reSequence.Operations {
		if err := pairSequence.OperationApplyAppend(driver, operation); err != nil {
			return FileLogUnOperationPairSequence{}, fmt.Errorf("operation %d: %w", operationIndex, err)
		}
	}
	return pairSequence, nil
}
