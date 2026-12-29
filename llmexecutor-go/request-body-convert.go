package llmexecutor

import (
	"encoding/json"

	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
	modelstub "github.com/skycoin/skycoin-cx-agents/modelstub-go"
)

type requestTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type requestBody struct {
	Model              string        `json:"model"`
	AnswerTokenMaximum int           `json:"max_tokens"`
	Turns              []requestTurn `json:"messages"`
}

// requestBodyMake returns an Anthropic request that sends contextText as the text of
// the user.
func requestBodyMake(options ExecutorOptions, contextText string) ([]byte, error) {
	return json.Marshal(requestBody{options.ExecutorOptionsModel, options.ExecutorOptionsAnswerTokensMaximum, []requestTurn{{"user", contextText}}})
}

// answerTextOf returns the text of a reply, false when it has none.
func answerTextOf(reply modelbackend.ProviderReply) (string, bool) {
	if !modelbackend.ProviderReplyUsable(reply.Status, reply.Reply) {
		return "", false
	}
	var decoded modelstub.Reply
	if json.Unmarshal(reply.Reply, &decoded) != nil {
		return "", false
	}
	answerText := ""
	for _, block := range decoded.Content {
		if block.Type == "text" {
			answerText += block.Text
		}
	}
	return answerText, answerText != ""
}
