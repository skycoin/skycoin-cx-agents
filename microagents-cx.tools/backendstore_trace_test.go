package main

import (
	"bytes"
	"encoding/json"
	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
)

// The stub with -trace writes an llm event per request and a tool event
// for the tool call of the first reply, with the result the second
// request carries.
func TestIntegrationStubTraceHasLLMAndToolEvents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "model-trace.ndjson")
	trace, err := serveTraceStart(path)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(&stubServer{format: modelbackend.ProviderAnthropic, trace: trace})
	defer server.Close()
	post := func(body string) []byte {
		resp, err := http.Post(server.URL+"/v1/messages", "application/json", bytes.NewReader([]byte(body)))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		reply, _ := io.ReadAll(resp.Body)
		return reply
	}
	first := `{"model":"m","messages":[{"role":"user","content":"What is in /spiffs/notes.md?"}]}`
	reply := post(first)
	var decoded struct {
		Content []struct {
			Type, ID string
		}
	}
	if err := json.Unmarshal(reply, &decoded); err != nil || len(decoded.Content) != 2 || decoded.Content[1].Type != "tool_use" {
		t.Fatalf("first reply %s", reply)
	}
	id := decoded.Content[1].ID
	post(`{"model":"m","messages":[{"role":"user","content":"What is in /spiffs/notes.md?"},{"role":"assistant","content":[]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"` + id + `","content":"buy milk"}]}]}`)
	if err := trace.finish(); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	events, err := agenttrace.EventsRead(file)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 || events[0].Kind != agenttrace.KindLLM || events[1].Kind != agenttrace.KindTool || events[2].Kind != agenttrace.KindLLM {
		t.Fatalf("events %+v", events)
	}
	if tool := events[1]; tool.ToolName != "read_file" || tool.ToolResult != "buy milk" || string(tool.ToolInput) != `{"path":"/spiffs/notes.md"}` || tool.Sequence != 2 {
		t.Errorf("tool event %+v", tool)
	}
	if events[0].Request != first || events[0].Model != "m" || events[0].TokensIn == 0 {
		t.Errorf("llm event %+v", events[0])
	}
}
