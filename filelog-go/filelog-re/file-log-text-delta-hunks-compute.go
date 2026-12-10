package filelogre

import "strings"

// fileLogTextDeltaContextLineCount is the most unchanged lines a hunk
// keeps on each side of a change, as diff -u does.
const fileLogTextDeltaContextLineCount = 3

// fileLogTextDeltaCellLimit bounds the table of the line diff. Past it
// the delta removes every old line and adds every new one.
const fileLogTextDeltaCellLimit = 4 << 20

// FileLogTextDeltaHunksCompute returns the hunks that change the text
// before into after, none when they are equal.
func FileLogTextDeltaHunksCompute(beforeBytes, afterBytes []byte) []FileLogTextDeltaHunk {
	edits := fileLogTextDeltaEditsCompute(FileLogTextLinesSplit(beforeBytes), FileLogTextLinesSplit(afterBytes))
	var hunks []FileLogTextDeltaHunk
	oldLineIndex, newLineIndex := 0, 0
	for position := 0; position < len(edits); {
		if edits[position].kind == ' ' {
			oldLineIndex++
			newLineIndex++
			position++
			continue
		}
		hunk := FileLogTextDeltaHunk{OldLineIndex: oldLineIndex, NewLineIndex: newLineIndex}
		contextStart := position
		for contextStart > 0 && position-contextStart < fileLogTextDeltaContextLineCount && edits[contextStart-1].kind == ' ' {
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
		for contextEnd := position; contextEnd < len(edits) && contextEnd-position < fileLogTextDeltaContextLineCount && edits[contextEnd].kind == ' '; contextEnd++ {
			hunk.ContextAfterLines = append(hunk.ContextAfterLines, edits[contextEnd].text)
		}
		hunks = append(hunks, hunk)
	}
	return hunks
}

// FileLogTextLinesSplit splits text into lines that keep their newline.
func FileLogTextLinesSplit(textBytes []byte) []FileLogTextLineText {
	if len(textBytes) == 0 {
		return nil
	}
	var lines []FileLogTextLineText
	for _, line := range strings.SplitAfter(string(textBytes), "\n") {
		if line != "" {
			lines = append(lines, FileLogTextLineText(line))
		}
	}
	return lines
}

// fileLogTextDeltaEditsCompute is the edit script of a longest common
// subsequence of the lines, mirroring agenttrace-go/delta-unified-diff.go.
func fileLogTextDeltaEditsCompute(oldLines, newLines []FileLogTextLineText) []fileLogTextDeltaEdit {
	prefix := 0
	for prefix < len(oldLines) && prefix < len(newLines) && oldLines[prefix] == newLines[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(oldLines)-prefix && suffix < len(newLines)-prefix && oldLines[len(oldLines)-1-suffix] == newLines[len(newLines)-1-suffix] {
		suffix++
	}
	oldMiddle, newMiddle := oldLines[prefix:len(oldLines)-suffix], newLines[prefix:len(newLines)-suffix]

	var edits []fileLogTextDeltaEdit
	for _, line := range oldLines[:prefix] {
		edits = append(edits, fileLogTextDeltaEdit{' ', line})
	}
	rows, columns := len(oldMiddle), len(newMiddle)
	if (rows+1)*(columns+1) > fileLogTextDeltaCellLimit {
		for _, line := range oldMiddle {
			edits = append(edits, fileLogTextDeltaEdit{'-', line})
		}
		for _, line := range newMiddle {
			edits = append(edits, fileLogTextDeltaEdit{'+', line})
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
				edits = append(edits, fileLogTextDeltaEdit{' ', oldMiddle[i]})
				i++
				j++
			case i < rows && (j == columns || common[i+1][j] >= common[i][j+1]):
				edits = append(edits, fileLogTextDeltaEdit{'-', oldMiddle[i]})
				i++
			default:
				edits = append(edits, fileLogTextDeltaEdit{'+', newMiddle[j]})
				j++
			}
		}
	}
	for _, line := range oldLines[len(oldLines)-suffix:] {
		edits = append(edits, fileLogTextDeltaEdit{' ', line})
	}
	return edits
}
