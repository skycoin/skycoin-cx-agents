package filelogjournal

// filelogTextDeltaEdit is one step of a line edit script: ' ' keeps a
// line, '-' removes it and '+' adds it.
type filelogTextDeltaEdit struct {
	kind byte
	text FilelogTextLineText
}
