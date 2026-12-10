package filelogun

// FileLogUnOperationPairSequence is the undoable sequence (ARIES,
// Mohan et al. 1992). The first AppliedPairCount pairs are applied.
type FileLogUnOperationPairSequence struct {
	Pairs            []FileLogUnOperationPair `json:"pairs,omitempty"`
	AppliedPairCount int                      `json:"applied_pair_count"`
}
