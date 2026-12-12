package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// The Model Context Protocol, https://modelcontextprotocol.io/specification/2025-06-18:
// JSON-RPC 2.0 messages, one per line on stdio (Basic, Transports, stdio).
const mcpProtocolVersionText = "2025-06-18"

const (
	mcpErrorParse          = -32700
	mcpErrorMethodNotFound = -32601
	mcpErrorParamsInvalid  = -32602
)

const (
	mcpTurnWaitSecondsDefault = 120
	mcpTurnWaitSecondsLimit   = 600
	mcpTurnPollMilliseconds   = 500
	mcpLineBytesLimit         = 16 << 20
	mcpFileBytesLimit         = 256 << 10
)

type mcpRequest struct {
	MCPRequestVersionText string          `json:"jsonrpc"`
	MCPRequestIdentifier  json.RawMessage `json:"id,omitempty"`
	MCPRequestMethodText  string          `json:"method"`
	MCPRequestParameters  json.RawMessage `json:"params,omitempty"`
}

type mcpResponse struct {
	MCPResponseVersionText string          `json:"jsonrpc"`
	MCPResponseIdentifier  json.RawMessage `json:"id"`
	MCPResponseResult      any             `json:"result,omitempty"`
	MCPResponseError       *mcpError       `json:"error,omitempty"`
}

type mcpError struct {
	MCPErrorCode            int    `json:"code"`
	MCPErrorDescriptionText string `json:"message"`
}

type mcpTool struct {
	MCPToolName            string         `json:"name"`
	MCPToolDescriptionText string         `json:"description"`
	MCPToolInputSchema     map[string]any `json:"inputSchema"`
}

type mcpToolCall struct {
	MCPToolCallName      string          `json:"name"`
	MCPToolCallArguments json.RawMessage `json:"arguments,omitempty"`
}

type mcpToolArguments struct {
	MCPToolArgumentsSandboxName     string `json:"sandbox,omitempty"`
	MCPToolArgumentsAgentName       string `json:"agent,omitempty"`
	MCPToolArgumentsRunIdentifier   string `json:"run,omitempty"`
	MCPToolArgumentsUserRequestText string `json:"message,omitempty"`
	MCPToolArgumentsBackendName     string `json:"backend,omitempty"`
	MCPToolArgumentsPathText        string `json:"path,omitempty"`
	MCPToolArgumentsWaitSeconds     int    `json:"wait_seconds,omitempty"`
}

// mcpTurnAnswer is what run_start and run_send return: the run and the
// answer of its last turn.
type mcpTurnAnswer struct {
	MCPTurnAnswerRunIdentifier string  `json:"run"`
	MCPTurnAnswerState         string  `json:"state"`
	MCPTurnAnswerReason        string  `json:"reason,omitempty"`
	MCPTurnAnswerTurnIndex     int     `json:"turn"`
	MCPTurnAnswerText          string  `json:"answer"`
	MCPTurnAnswerExitCode      int     `json:"exit_code"`
	MCPTurnAnswerCostUSD       float64 `json:"cost_usd"`
	MCPTurnAnswerWaitEnded     bool    `json:"wait_ended,omitempty"`
}

// mcpServe answers MCP on stdin and stdout with the agent server API, so an
// agent such as Crush can run CX agents. It returns when stdin ends.
func (c *cli) mcpServe() error {
	interrupt, interruptStop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer interruptStop()
	encoder := json.NewEncoder(os.Stdout)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64<<10), mcpLineBytesLimit)
	for scanner.Scan() {
		if interrupt.Err() != nil {
			return nil
		}
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var request mcpRequest
		if err := json.Unmarshal(line, &request); err != nil {
			encoder.Encode(mcpResponse{MCPResponseVersionText: "2.0", MCPResponseIdentifier: json.RawMessage("null"), MCPResponseError: &mcpError{mcpErrorParse, err.Error()}}) //nolint:errcheck
			continue
		}
		if len(request.MCPRequestIdentifier) == 0 {
			continue
		}
		response := mcpResponse{MCPResponseVersionText: "2.0", MCPResponseIdentifier: request.MCPRequestIdentifier}
		response.MCPResponseResult, response.MCPResponseError = c.mcpRequestAnswer(interrupt, request)
		encoder.Encode(response) //nolint:errcheck
	}
	return scanner.Err()
}

func (c *cli) mcpRequestAnswer(ctx context.Context, request mcpRequest) (any, *mcpError) {
	switch request.MCPRequestMethodText {
	case "initialize":
		return map[string]any{
			"protocolVersion": mcpProtocolVersionText,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "cx-agent-server", "version": "0.1.0"},
			"instructions":    "The agent server runs CX agents, such as cx-agent, in sandboxes. Create a sandbox, then run_start gives the agent a task and returns its answer. run_send continues the same conversation.",
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": mcpToolsList()}, nil
	case "tools/call":
		var call mcpToolCall
		if err := json.Unmarshal(request.MCPRequestParameters, &call); err != nil {
			return nil, &mcpError{mcpErrorParamsInvalid, err.Error()}
		}
		return c.mcpToolCall(ctx, call), nil
	default:
		return nil, &mcpError{mcpErrorMethodNotFound, "unknown method " + request.MCPRequestMethodText}
	}
}

func mcpSchemaObject(required []string, properties map[string]any) map[string]any {
	schema := map[string]any{"type": "object", "properties": properties}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func mcpSchemaText(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func mcpToolsList() []mcpTool {
	runProperty := mcpSchemaText("the run id, r-...")
	sandboxProperty := mcpSchemaText("the sandbox name")
	waitProperty := map[string]any{"type": "integer", "description": "seconds to wait for the turn to end, default 120, at most 600"}
	return []mcpTool{
		{"agent_list", "The agents the server can run, with their tools.", mcpSchemaObject(nil, map[string]any{})},
		{"backend_list", "The model backends, with the model and whether a key is present.", mcpSchemaObject(nil, map[string]any{})},
		{"file_list", "The files of a sandbox folder.", mcpSchemaObject([]string{"sandbox"}, map[string]any{"sandbox": sandboxProperty, "path": mcpSchemaText("a folder, such as /spiffs")})},
		{"file_read", "A file of a sandbox, as text, at most 256 KiB.", mcpSchemaObject([]string{"sandbox", "path"}, map[string]any{"sandbox": sandboxProperty, "path": mcpSchemaText("the file path, such as /spiffs/hello.cx")})},
		{"run_diff", "What a run changed in its sandbox, as a diff.", mcpSchemaObject([]string{"run"}, map[string]any{"run": runProperty})},
		{"run_list", "The runs, newest first, with state, turns and cost.", mcpSchemaObject(nil, map[string]any{"sandbox": sandboxProperty})},
		{"run_send", "Send the next message of a run's conversation, wait for the turn and return the agent's answer.", mcpSchemaObject([]string{"run", "message"}, map[string]any{"run": runProperty, "message": mcpSchemaText("the message to the agent"), "wait_seconds": waitProperty})},
		{"run_show", "A run with every turn and its answer.", mcpSchemaObject([]string{"run"}, map[string]any{"run": runProperty})},
		{"run_start", "Start a CX agent on a task in a sandbox, wait for its first turn and return its answer and the run id. The agent can run CX with its run_cx tool.", mcpSchemaObject([]string{"sandbox", "message"}, map[string]any{"sandbox": sandboxProperty, "agent": mcpSchemaText("the agent, default cx-agent"), "message": mcpSchemaText("the task for the agent"), "backend": mcpSchemaText("the model backend, see backend_list"), "wait_seconds": waitProperty})},
		{"run_stop", "Stop a run.", mcpSchemaObject([]string{"run"}, map[string]any{"run": runProperty})},
		{"sandbox_create", "Create a sandbox, a folder the agent works in as /spiffs.", mcpSchemaObject([]string{"sandbox"}, map[string]any{"sandbox": sandboxProperty})},
		{"sandbox_list", "The sandboxes, with state and runs.", mcpSchemaObject(nil, map[string]any{})},
	}
}

func (c *cli) mcpToolCall(ctx context.Context, call mcpToolCall) map[string]any {
	var arguments mcpToolArguments
	if len(call.MCPToolCallArguments) > 0 {
		if err := json.Unmarshal(call.MCPToolCallArguments, &arguments); err != nil {
			return mcpToolResultError(err)
		}
	}
	answer, err := c.mcpToolAnswer(ctx, call.MCPToolCallName, arguments)
	if err != nil {
		return mcpToolResultError(err)
	}
	if answerText, found := answer.(string); found {
		return map[string]any{"content": []map[string]any{{"type": "text", "text": answerText}}}
	}
	answerJSONText, err := json.MarshalIndent(answer, "", "  ")
	if err != nil {
		return mcpToolResultError(err)
	}
	return map[string]any{"content": []map[string]any{{"type": "text", "text": string(answerJSONText)}}}
}

func (c *cli) mcpToolAnswer(ctx context.Context, toolName string, arguments mcpToolArguments) (any, error) {
	switch toolName {
	case "agent_list":
		return c.client.AgentList()
	case "backend_list":
		return c.client.BackendList()
	case "sandbox_list":
		return c.client.SandboxList()
	case "sandbox_create":
		return c.client.SandboxCreate(api.SandboxCreate{SandboxName: arguments.MCPToolArgumentsSandboxName})
	case "file_list":
		return c.client.FileList(arguments.MCPToolArgumentsSandboxName, arguments.MCPToolArgumentsPathText)
	case "file_read":
		content, err := c.client.FileRead(arguments.MCPToolArgumentsSandboxName, arguments.MCPToolArgumentsPathText)
		if err != nil {
			return nil, err
		}
		if len(content) > mcpFileBytesLimit {
			return fmt.Sprintf("%s\n[%d more bytes not shown]", content[:mcpFileBytesLimit], len(content)-mcpFileBytesLimit), nil
		}
		return string(content), nil
	case "run_list":
		return c.client.RunList(api.RunListFilter{Sandbox: arguments.MCPToolArgumentsSandboxName})
	case "run_show":
		return c.client.RunShow(arguments.MCPToolArgumentsRunIdentifier)
	case "run_diff":
		return c.client.RunDiff(arguments.MCPToolArgumentsRunIdentifier, 0, "")
	case "run_stop":
		return c.client.RunStop(arguments.MCPToolArgumentsRunIdentifier, false)
	case "run_start":
		agentName := arguments.MCPToolArgumentsAgentName
		if agentName == "" {
			agentName = "cx-agent"
		}
		run, err := c.client.RunStart(api.RunStart{
			Sandbox:         arguments.MCPToolArgumentsSandboxName,
			Agent:           agentName,
			UserRequestText: arguments.MCPToolArgumentsUserRequestText,
			Backend:         arguments.MCPToolArgumentsBackendName,
			CodeTools:       []string{"run_cx"},
		})
		if err != nil {
			return nil, err
		}
		return c.mcpTurnWait(ctx, run.Identifier, arguments.MCPToolArgumentsWaitSeconds)
	case "run_send":
		if _, err := c.client.RunSend(arguments.MCPToolArgumentsRunIdentifier, arguments.MCPToolArgumentsUserRequestText); err != nil {
			return nil, err
		}
		return c.mcpTurnWait(ctx, arguments.MCPToolArgumentsRunIdentifier, arguments.MCPToolArgumentsWaitSeconds)
	default:
		return nil, errors.New("unknown tool " + toolName)
	}
}

// mcpTurnWait polls the run until its turn ends, the wait runs out or ctx
// is done, and returns the answer of its last turn.
func (c *cli) mcpTurnWait(ctx context.Context, runIdentifier string, waitSeconds int) (mcpTurnAnswer, error) {
	if waitSeconds <= 0 {
		waitSeconds = mcpTurnWaitSecondsDefault
	}
	deadline := time.Now().Add(time.Duration(min(waitSeconds, mcpTurnWaitSecondsLimit)) * time.Second)
	for {
		run, err := c.client.RunShow(runIdentifier)
		if err != nil {
			return mcpTurnAnswer{}, err
		}
		waitEnded := time.Now().After(deadline) || ctx.Err() != nil
		if waitEnded || (run.State != api.RunStateStarting && run.State != api.RunStateRunning) {
			answer := mcpTurnAnswer{MCPTurnAnswerRunIdentifier: run.Identifier, MCPTurnAnswerState: run.State, MCPTurnAnswerReason: run.Reason, MCPTurnAnswerCostUSD: run.Totals.CostUSD, MCPTurnAnswerWaitEnded: waitEnded}
			if len(run.Turns) > 0 {
				lastTurn := run.Turns[len(run.Turns)-1]
				answer.MCPTurnAnswerTurnIndex, answer.MCPTurnAnswerText, answer.MCPTurnAnswerExitCode = lastTurn.TurnIndex, lastTurn.Answer, lastTurn.ExitCode
			}
			return answer, nil
		}
		select {
		case <-ctx.Done():
		case <-time.After(mcpTurnPollMilliseconds * time.Millisecond):
		}
	}
}

func mcpToolResultError(err error) map[string]any {
	return map[string]any{"content": []map[string]any{{"type": "text", "text": err.Error()}}, "isError": true}
}

// mcpHTTPServe answers MCP over HTTP at /mcp of listenAddress, the
// Streamable HTTP transport with JSON answers only (Basic, Transports), so
// an agent on another machine, such as Crush in the skywire wasm desk, can
// run CX agents.
func (c *cli) mcpHTTPServe(listenAddress string) error {
	interrupt, interruptStop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer interruptStop()
	mcpRoutes := http.NewServeMux()
	mcpRoutes.HandleFunc("POST /mcp", func(writer http.ResponseWriter, request *http.Request) {
		var mcpRequestRead mcpRequest
		response := mcpResponse{MCPResponseVersionText: "2.0", MCPResponseIdentifier: json.RawMessage("null")}
		if err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, mcpLineBytesLimit)).Decode(&mcpRequestRead); err != nil {
			response.MCPResponseError = &mcpError{mcpErrorParse, err.Error()}
		} else if len(mcpRequestRead.MCPRequestIdentifier) == 0 {
			writer.WriteHeader(http.StatusAccepted)
			return
		} else {
			response.MCPResponseIdentifier = mcpRequestRead.MCPRequestIdentifier
			response.MCPResponseResult, response.MCPResponseError = c.mcpRequestAnswer(request.Context(), mcpRequestRead)
		}
		writer.Header().Set("Content-Type", "application/json")
		json.NewEncoder(writer).Encode(response) //nolint:errcheck
	})
	httpServer := &http.Server{Addr: listenAddress, Handler: mcpRoutes, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-interrupt.Done()
		httpServer.Close() //nolint:errcheck
	}()
	fmt.Fprintln(os.Stderr, "agent-server-cli: MCP on http://"+listenAddress+"/mcp")
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
