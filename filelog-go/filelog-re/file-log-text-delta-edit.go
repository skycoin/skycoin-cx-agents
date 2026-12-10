package filelogre

// fileLogTextDeltaEdit is one step of a line edit script: ' ' keeps a
// line, '-' removes it and '+' adds it.
type fileLogTextDeltaEdit struct {
	kind byte
	text FileLogTextLineText
}
