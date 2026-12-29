package llmexecutor

import "unicode/utf8"

// A server that takes and returns only text has no tokens to give, so each byte of
// the UTF-8 text is one token, 0 to 255.

// contextTextOf returns the text of contextTokens, false when a token is no byte or
// the bytes are no UTF-8.
func contextTextOf(contextTokens []int32) (string, bool) {
	text := make([]byte, len(contextTokens))
	for index, token := range contextTokens {
		if token < 0 || token > 255 {
			return "", false
		}
		text[index] = byte(token)
	}
	return string(text), utf8.Valid(text)
}

func answerTokensOf(text string) []int32 {
	answerTokens := make([]int32, len(text))
	for index := range len(text) {
		answerTokens[index] = int32(text[index])
	}
	return answerTokens
}
