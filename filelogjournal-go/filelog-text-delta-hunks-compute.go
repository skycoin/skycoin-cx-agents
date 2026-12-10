package filelogjournal

import "strings"

// filelogTextDeltaContextLineCount is the most unchanged lines a hunk
// keeps on each side of a change, as diff -u does.
const filelogTextDeltaContextLineCount = 3

// filelogTextDeltaCellLimit bounds the table of the line diff. Past it
// the delta removes every old line and adds every new one.
const filelogTextDeltaCellLimit = 4 << 20

// FilelogTextDeltaHunksCompute returns the hunks that change the text
// before into after, none when they are equal.
func FilelogTextDeltaHunksCompute(beforeBytes, afterBytes []byte) []FilelogTextDeltaHunk {
	edits := filelogTextDeltaEditsCompute(FilelogTextLinesSplit(beforeBytes), FilelogTextLinesSplit(afterBytes))
	var hunks []FilelogTextDeltaHunk
	oldLineIndex, newLineIndex := 0, 0
	for position := 0; position < len(edits); {
		if edits[position].kind == ' ' {
			oldLineIndex++
			newLineIndex++
			position++
			continue
		}
		hunk := FilelogTextDeltaHunk{OldLineIndex: oldLineIndex, NewLineIndex: newLineIndex}
		contextStart := position
		for contextStart > 0 && position-contextStart < filelogTextDeltaContextLineCount && edits[contextStart-1].kind == ' ' {
			contextStart--
		}
		for _, edit := range edits[contextStart:position] {
			hunk.ContextBeforeLines = append(hunk.ContextBeforeLines, edit.text)
		}
		for ; position < len(edits) && edits[position].kind != ' '; position++ {
			if edits[position].kind == '-' {
				hunk.RemovedLines = append(hunk.RemovedLines, edits[position].text)
				oldLineIndex++
			} else {
				hunk.AddedLines = append(hunk.AddedLines, edits[position].text)
				newLineIndex++
			}
		}
		for contextEnd := position; contextEnd < len(edits) && contextEnd-position < filelogTextDeltaContextLineCount && edits[contextEnd].kind == ' '; contextEnd++ {
			hunk.ContextAfterLines = append(hunk.ContextAfterLines, edits[contextEnd].text)
		}
		hunks = append(hunks, hunk)
	}
	return hunks
}

// FilelogTextLinesSplit splits text into lines that keep their newline.
func FilelogTextLinesSplit(textBytes []byte) []FilelogTextLineText {
	if len(textBytes) == 0 {
		return nil
	}
	var lines []FilelogTextLineText
	for _, line := range strings.SplitAfter(string(textBytes), "\n") {
		if line != "" {
			lines = append(lines, FilelogTextLineText(line))
		}
	}
	return lines
}

// filelogTextDeltaEditsCompute is the edit script of a longest common
// subsequence of the lines, mirroring agenttrace-go/delta-unified-diff.go.
func filelogTextDeltaEditsCompute(oldLines, newLines []FilelogTextLineText) []filelogTextDeltaEdit {
	prefix := 0
	for prefix < len(oldLines) && prefix < len(newLines) && oldLines[prefix] == newLines[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(oldLines)-prefix && suffix < len(newLines)-prefix && oldLines[len(oldLines)-1-suffix] == newLines[len(newLines)-1-suffix] {
		suffix++
	}
	oldMiddle, newMiddle := oldLines[prefix:len(oldLines)-suffix], newLines[prefix:len(newLines)-suffix]

	var edits []filelogTextDeltaEdit
	for _, line := range oldLines[:prefix] {
		edits = append(edits, filelogTextDeltaEdit{' ', line})
	}
	rows, columns := len(oldMiddle), len(newMiddle)
	if (rows+1)*(columns+1) > filelogTextDeltaCellLimit {
		for _, line := range oldMiddle {
			edits = append(edits, filelogTextDeltaEdit{'-', line})
		}
		for _, line := range newMiddle {
			edits = append(edits, filelogTextDeltaEdit{'+', line})
		}
	} else {
		// common[i][j] is the length of a longest common subsequence of
		// oldMiddle[i:] and newMiddle[j:].
		common := make([][]int32, rows+1)
		for i := range common {
			common[i] = make([]int32, columns+1)
		}
		for i := rows - 1; i >= 0; i-- {
			for j := columns - 1; j >= 0; j-- {
				if oldMiddle[i] == newMiddle[j] {
					common[i][j] = common[i+1][j+1] + 1
				} else {
					common[i][j] = max(common[i+1][j], common[i][j+1])
				}
			}
		}
		i, j := 0, 0
		for i < rows || j < columns {
			switch {
			case i < rows && j < columns && oldMiddle[i] == newMiddle[j]:
				edits = append(edits, filelogTextDeltaEdit{' ', oldMiddle[i]})
				i++
				j++
			case i < rows && (j == columns || common[i+1][j] >= common[i][j+1]):
				edits = append(edits, filelogTextDeltaEdit{'-', oldMiddle[i]})
				i++
			default:
				edits = append(edits, filelogTextDeltaEdit{'+', newMiddle[j]})
				j++
			}
		}
	}
	for _, line := range oldLines[len(oldLines)-suffix:] {
		edits = append(edits, filelogTextDeltaEdit{' ', line})
	}
	return edits
}
