package modelbackend

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// providerTestRequest has every part the ports send: a system prompt, tools,
// a text message, an assistant turn with a tool call and a tool result.
const providerTestRequest = `{"model":"claude-opus-4-5","max_tokens":4096,"system":"You are terse.",` +
	`"messages":[{"role":"user","content":"read /spiffs/a.md"},` +
	`{"role":"assistant","content":[{"type":"text","text":"Let me check."},{"type":"tool_use","id":"toolu_1","name":"read_file","input":{"path":"/spiffs/a.md"}}]},` +
	`{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_1","content":"hello"}]}],` +
	`"tools":[{"name":"read_file","description":"Read a file.","input_schema":{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}}]}`

func TestFunctionalAnthropicRequestToOpenAIConvert(t *testing.T) {
	got, err := AnthropicRequestToOpenAIConvert([]byte(providerTestRequest))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"model":"claude-opus-4-5","max_tokens":4096,"messages":[` +
		`{"role":"system","content":"You are terse."},` +
		`{"role":"user","content":"read /spiffs/a.md"},` +
		`{"role":"assistant","content":"Let me check.","tool_calls":[{"id":"toolu_1","type":"function","function":{"name":"read_file","arguments":"{\"path\":\"/spiffs/a.md\"}"}}]},` +
		`{"role":"tool","content":"hello","tool_call_id":"toolu_1"}],` +
		`"tools":[{"type":"function","function":{"name":"read_file","description":"Read a file.","parameters":{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}}}]}`
	if string(got) != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestFunctionalAnthropicRequestToOpenAIConvertSystemBlocks(t *testing.T) {
	body := `{"model":"m","system":[{"type":"text","text":"You are terse."},{"type":"text","text":"Be brief."}],"messages":[{"role":"user","content":"hi"}]}`
	got, err := AnthropicRequestToOpenAIConvert([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"model":"m","messages":[{"role":"system","content":"You are terse.\n\nBe brief."},{"role":"user","content":"hi"}]}`
	if string(got) != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestFunctionalAnthropicRequestThroughOpenAIRoundTrip(t *testing.T) {
	openai, err := AnthropicRequestToOpenAIConvert([]byte(providerTestRequest))
	if err != nil {
		t.Fatal(err)
	}
	back, err := AnthropicRequestFromOpenAI(openai)
	if err != nil {
		t.Fatal(err)
	}
	var a, b any
	json.Unmarshal([]byte(providerTestRequest), &a)
	json.Unmarshal(back, &b)
	// The user text comes back as a string, and the tool result content too.
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("round trip changed the request:\n%s\n%s", providerTestRequest, back)
	}
}

func TestFunctionalAnthropicReplyFromOpenAI(t *testing.T) {
	reply := `{"id":"chatcmpl-1","model":"m","choices":[{"message":{"role":"assistant","content":"On it.",` +
		`"tool_calls":[{"id":"call_1","type":"function","function":{"name":"read_file","arguments":"{\"path\":\"/spiffs/a.md\"}"}}]},` +
		`"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":10,"completion_tokens":3}}`
	status, got, err := AnthropicReplyFromOpenAI(200, []byte(reply))
	if err != nil || status != 200 {
		t.Fatal(status, err)
	}
	want := `{"id":"chatcmpl-1","type":"message","role":"assistant","model":"m","content":[{"type":"text","text":"On it."},` +
		`{"type":"tool_use","id":"call_1","name":"read_file","input":{"path":"/spiffs/a.md"}}],"stop_reason":"tool_use","usage":{"input_tokens":10,"output_tokens":3}}`
	if string(got) != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	status, got, _ = AnthropicReplyFromOpenAI(429, []byte(`{"error":{"message":"slow down","type":"rate_limit"}}`))
	if status != 429 || string(got) != `{"type":"error","error":{"type":"rate_limit","message":"slow down"}}` {
		t.Fatalf("error reply: %d %s", status, got)
	}
}

func TestFunctionalStoreKeyNamesProviderAndModel(t *testing.T) {
	body := []byte(providerTestRequest)
	keys := map[string]bool{
		StoreKey(ProviderAnthropic, "a", 0, nil, body): true,
		StoreKey(ProviderOpenAI, "a", 0, nil, body):    true,
		StoreKey(ProviderAnthropic, "b", 0, nil, body): true,
		StoreKey(ProviderOpenAI, "b", 0, nil, body):    true,
	}
	if len(keys) != 4 {
		t.Fatalf("%d distinct keys of 4", len(keys))
	}
}

// upstreamCounting serves the stub in format and counts the requests.
func TestFunctionalRequestCacheMark(t *testing.T) {
	cases := []struct{ name, request, wantSystem string }{
		{"string", `{"model":"m","system":"You are terse.","messages":[]}`,
			`[{"cache_control":{"type":"ephemeral"},"text":"You are terse.","type":"text"}]`},
		{"blocks", `{"model":"m","system":[{"type":"text","text":"a"},{"type":"text","text":"b"}],"messages":[]}`,
			`[{"text":"a","type":"text"},{"cache_control":{"type":"ephemeral"},"text":"b","type":"text"}]`},
		{"marked", `{"model":"m","system":[{"type":"text","text":"a","cache_control":{"type":"ephemeral","ttl":"1h"}}],"messages":[]}`,
			`[{"type":"text","text":"a","cache_control":{"type":"ephemeral","ttl":"1h"}}]`},
		{"empty", `{"model":"m","system":"","messages":[]}`, `""`},
		{"none", `{"model":"m","messages":[]}`, ``},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := RequestCacheMark([]byte(c.request))
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(got, &fields); err != nil {
				t.Fatal(err)
			}
			if string(fields["system"]) != c.wantSystem {
				t.Fatalf("system %s, want %s", fields["system"], c.wantSystem)
			}
			if string(fields["model"]) != `"m"` || string(fields["messages"]) != `[]` {
				t.Fatalf("other fields changed: %s", got)
			}
		})
	}
}

// TestIntegrationServeCacheMarksOnlyTheUpstreamCopy checks that -cache marks the
// request the provider gets and stores the port's request unchanged.
func TestFunctionalRequestLimitsSet(t *testing.T) {
	body := []byte(`{"model":"m","max_tokens":4096,"messages":[]}`)
	reasoning, err := ReasoningJSON("off")
	if err != nil {
		t.Fatal(err)
	}
	out, err := RequestLimitsSet(body, 16384, reasoning)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		MaxTokens int `json:"max_tokens"`
		Reasoning struct {
			Effort string `json:"effort"`
		} `json:"reasoning"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got.MaxTokens != 16384 || got.Reasoning.Effort != "none" {
		t.Fatalf("got %s", out)
	}
	openAI, err := AnthropicRequestToOpenAIConvert(out)
	if err != nil || !strings.Contains(string(openAI), `"reasoning":{"effort":"none"}`) {
		t.Fatalf("openai request %s, %v", openAI, err)
	}
	if _, err := ReasoningJSON("loud"); err == nil {
		t.Fatal("unknown setting accepted")
	}
}

func TestFunctionalStoreKeyTakesTheLimits(t *testing.T) {
	body := []byte(`{"model":"a"}`)
	plain := StoreKey(ProviderAnthropic, "a", 0, nil, body)
	if StoreKey(ProviderAnthropic, "a", 100, nil, body) == plain || StoreKey(ProviderAnthropic, "a", 0, json.RawMessage(`{"effort":"low"}`), body) == plain {
		t.Fatal("a reply limit or reasoning does not change the key")
	}
	old := sha256.Sum256(append([]byte("backendstore key 2\x00anthropic\x00a\x00"), body...))
	if plain != hex.EncodeToString(old[:]) {
		t.Fatal("with no limits the key is not the one stores were recorded with")
	}
}
