package main

import (
	"bufio"
	"encoding/json"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestIntegrationMCPServe drives agent-server-cli mcp as Crush does: it
// creates a sandbox, starts cx-agent on the stub backend, which writes a
// file, then sends a second turn and reads the file back.
func TestIntegrationMCPServe(t *testing.T) {
	e := e2eStart(t, cxPath(t))
	firstMessage, err := json.Marshal(toolDirective("write_file", map[string]any{"path": "/spiffs/a.txt", "content": "mcp\n"}) + "[[then]][[say written]]")
	if err != nil {
		t.Fatal(err)
	}
	requests := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"sandbox_create","arguments":{"sandbox":"work"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"run_start","arguments":{"sandbox":"work","backend":"stub","message":` + string(firstMessage) + `}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"file_read","arguments":{"sandbox":"work","path":"/spiffs/a.txt"}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"run_list","arguments":{"sandbox":"work"}}}`,
		`{"jsonrpc":"2.0","id":7,"method":"resources/list"}`,
	}, "\n") + "\n"
	out, err := e.runInput([]byte(requests), "mcp")
	if err != nil {
		t.Fatalf("agent-server-cli mcp: %v\n%s", err, out)
	}
	responses := map[float64]map[string]any{}
	scanner := bufio.NewScanner(strings.NewReader(out))
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	for scanner.Scan() {
		var response map[string]any
		if err := json.Unmarshal(scanner.Bytes(), &response); err != nil {
			t.Fatalf("%v: %s", err, scanner.Text())
		}
		responses[response["id"].(float64)] = response
	}
	if len(responses) != 7 {
		t.Fatalf("%d responses, want 7 (the notification gets none):\n%s", len(responses), out)
	}
	toolText := func(id float64) string {
		t.Helper()
		toolResult := responses[id]["result"].(map[string]any)
		if toolResult["isError"] != nil {
			t.Fatalf("response %v is an error: %v", id, toolResult)
		}
		return toolResult["content"].([]any)[0].(map[string]any)["text"].(string)
	}
	if count := len(responses[2]["result"].(map[string]any)["tools"].([]any)); count != 12 {
		t.Fatalf("tools/list gives %d tools, want 12", count)
	}
	var answer mcpTurnAnswer
	if err := json.Unmarshal([]byte(toolText(4)), &answer); err != nil {
		t.Fatal(err)
	}
	if answer.MCPTurnAnswerState != "idle" || answer.MCPTurnAnswerTurnIndex != 1 || !strings.Contains(answer.MCPTurnAnswerText, "written") || answer.MCPTurnAnswerExitCode != 0 {
		t.Fatalf("run_start: %+v", answer)
	}
	if fileText := toolText(5); fileText != "mcp\n" {
		t.Fatalf("file_read gives %q", fileText)
	}
	if !strings.Contains(toolText(6), answer.MCPTurnAnswerRunIdentifier) {
		t.Fatalf("run_list does not list %s", answer.MCPTurnAnswerRunIdentifier)
	}
	if responses[7]["error"] == nil {
		t.Fatalf("an unknown method gives no error: %v", responses[7])
	}
}

// TestIntegrationMCPServeHTTP serves MCP over HTTP with mcp -listen and
// calls it as an agent on another machine does.
func TestIntegrationMCPServeHTTP(t *testing.T) {
	e := e2eStart(t, cxPath(t))
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	listenAddress := listener.Addr().String()
	listener.Close() //nolint:errcheck
	command := exec.Command(e.cli, "-server", e.address, "-token-file", filepath.Join(e.data, "api.token"), "mcp", "-listen", listenAddress)
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		command.Process.Kill() //nolint:errcheck
		command.Wait()         //nolint:errcheck
	})
	call := func(request string) (int, map[string]any) {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for {
			response, err := http.Post("http://"+listenAddress+"/mcp", "application/json", strings.NewReader(request))
			if err != nil {
				if time.Now().After(deadline) {
					t.Fatal(err)
				}
				time.Sleep(50 * time.Millisecond)
				continue
			}
			defer response.Body.Close() //nolint:errcheck
			var answer map[string]any
			if response.StatusCode == http.StatusOK {
				if err := json.NewDecoder(response.Body).Decode(&answer); err != nil {
					t.Fatal(err)
				}
			}
			return response.StatusCode, answer
		}
	}
	if statusCode, tools := call(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`); statusCode != http.StatusOK || len(tools["result"].(map[string]any)["tools"].([]any)) != 12 {
		t.Fatalf("tools/list over HTTP: %d %v", statusCode, tools)
	}
	if statusCode, _ := call(`{"jsonrpc":"2.0","method":"notifications/initialized"}`); statusCode != http.StatusAccepted {
		t.Fatalf("a notification gives %d, want 202", statusCode)
	}
	_, created := call(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"sandbox_create","arguments":{"sandbox":"remote"}}}`)
	if text := created["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string); !strings.Contains(text, `"name": "remote"`) {
		t.Fatalf("sandbox_create over HTTP: %v", created)
	}
}
