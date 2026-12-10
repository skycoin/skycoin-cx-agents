package filelogre

import (
	"fmt"
	"slices"

	filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"
)

// FileLogTextDeltaHunksApply returns the lines after the hunks, or a
// conflict when a context or removed line is not where the hunk says.
func FileLogTextDeltaHunksApply(lines []FileLogTextLineText, hunks []FileLogTextDeltaHunk) ([]FileLogTextLineText, error) {
	var output []FileLogTextLineText
	consumedCount := 0
	for hunkIndex, hunk := range hunks {
		if hunk.OldLineIndex < consumedCount || hunk.NewLineIndex < 0 {
			return nil, fmt.Errorf("%w: hunk %d is out of order", filelogdriver.FileLogOperationInvalidError, hunkIndex)
		}
		start := hunk.OldLineIndex - len(hunk.ContextBeforeLines)
		removedEnd := hunk.OldLineIndex + len(hunk.RemovedLines)
		end := removedEnd + len(hunk.ContextAfterLines)
		if start < 0 || end > len(lines) ||
			!slices.Equal(lines[start:hunk.OldLineIndex], hunk.ContextBeforeLines) ||
			!slices.Equal(lines[hunk.OldLineIndex:removedEnd], hunk.RemovedLines) ||
			!slices.Equal(lines[removedEnd:end], hunk.ContextAfterLines) {
			return nil, fmt.Errorf("%w: hunk %d does not match the lines at %d", filelogdriver.FileLogOperationConflictError, hunkIndex, hunk.OldLineIndex)
		}
		output = append(output, lines[consumedCount:hunk.OldLineIndex]...)
		if len(output) != hunk.NewLineIndex {
			return nil, fmt.Errorf("%w: hunk %d puts its lines at %d, not %d", filelogdriver.FileLogOperationInvalidError, hunkIndex, len(output), hunk.NewLineIndex)
		}
		output = append(output, hunk.AddedLines...)
		consumedCount = removedEnd
	}
	return append(output, lines[consumedCount:]...), nil
}

// FileLogTextDeltaHunksInvert returns the hunks that undo hunks.
func FileLogTextDeltaHunksInvert(hunks []FileLogTextDeltaHunk) []FileLogTextDeltaHunk {
	inverse := make([]FileLogTextDeltaHunk, len(hunks))
	for hunkIndex, hunk := range hunks {
		inverse[hunkIndex] = FileLogTextDeltaHunk{
			OldLineIndex:       hunk.NewLineIndex,
			NewLineIndex:       hunk.OldLineIndex,
			ContextBeforeLines: hunk.ContextBeforeLines,
			RemovedLines:       hunk.AddedLines,
			AddedLines:         hunk.RemovedLines,
			ContextAfterLines:  hunk.ContextAfterLines,
		}
	}
	return inverse
}
