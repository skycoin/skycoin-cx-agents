package main

import (
	"encoding/json"
	"testing"

	modelstub "github.com/skycoin/skycoin-cx-agents/modelstub-go"
)

func TestFunctionalStubUsageIsEstimated(t *testing.T) {
	body := `{"model":"m","messages":[{"role":"user","content":"hello"}]}`
	status, data, err := modelstub.ReplyFor([]byte(body))
	if err != nil || status != 200 {
		t.Fatal(status, err)
	}
	var reply struct {
		Content json.RawMessage `json:"content"`
		Usage   modelstub.Usage `json:"usage"`
	}
	if err := json.Unmarshal(data, &reply); err != nil {
		t.Fatal(err)
	}
	if want := (len(body) + 3) / 4; reply.Usage.InputTokens != want {
		t.Errorf("input_tokens %d, want %d", reply.Usage.InputTokens, want)
	}
	if want := (len(reply.Content) + 3) / 4; reply.Usage.OutputTokens != want {
		t.Errorf("output_tokens %d, want %d", reply.Usage.OutputTokens, want)
	}
}
