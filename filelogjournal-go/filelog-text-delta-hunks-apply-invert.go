package filelogjournal

import (
	"fmt"
	"slices"
)

// FilelogTextDeltaHunksApply returns the lines after the hunks, or a
// conflict when a context or removed line is not where the hunk says.
func FilelogTextDeltaHunksApply(lines []FilelogTextLineText, hunks []FilelogTextDeltaHunk) ([]FilelogTextLineText, error) {
	var output []FilelogTextLineText
	consumedCount := 0
	for hunkIndex, hunk := range hunks {
		if hunk.OldLineIndex < consumedCount || hunk.NewLineIndex < 0 {
			return nil, fmt.Errorf("%w: hunk %d is out of order", FilelogOperationInvalidError, hunkIndex)
		}
		start := hunk.OldLineIndex - len(hunk.ContextBeforeLines)
		removedEnd := hunk.OldLineIndex + len(hunk.RemovedLines)
		end := removedEnd + len(hunk.ContextAfterLines)
		if start < 0 || end > len(lines) ||
			!slices.Equal(lines[start:hunk.OldLineIndex], hunk.ContextBeforeLines) ||
			!slices.Equal(lines[hunk.OldLineIndex:removedEnd], hunk.RemovedLines) ||
			!slices.Equal(lines[removedEnd:end], hunk.ContextAfterLines) {
			return nil, fmt.Errorf("%w: hunk %d does not match the lines at %d", FilelogOperationConflictError, hunkIndex, hunk.OldLineIndex)
		}
		output = append(output, lines[consumedCount:hunk.OldLineIndex]...)
		if len(output) != hunk.NewLineIndex {
			return nil, fmt.Errorf("%w: hunk %d puts its lines at %d, not %d", FilelogOperationInvalidError, hunkIndex, len(output), hunk.NewLineIndex)
		}
		output = append(output, hunk.AddedLines...)
		consumedCount = removedEnd
	}
	return append(output, lines[consumedCount:]...), nil
}

// FilelogTextDeltaHunksInvert returns the hunks that undo hunks.
func FilelogTextDeltaHunksInvert(hunks []FilelogTextDeltaHunk) []FilelogTextDeltaHunk {
	inverse := make([]FilelogTextDeltaHunk, len(hunks))
	for hunkIndex, hunk := range hunks {
		inverse[hunkIndex] = FilelogTextDeltaHunk{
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
