package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
)

func eventsParse(t *testing.T, ndjson string) []agenttrace.Event {
	t.Helper()
	events, err := agenttrace.EventsRead(strings.NewReader(ndjson))
	if err != nil {
		t.Fatal(err)
	}
	return events
}

// tapeCost prices the net-reply records of a tape with the price code
// codingbench's tapeCostUSD uses.
func tapeCost(t *testing.T, tape []byte, price modelbackend.Price) float64 {
	t.Helper()
	total := 0.0
	scanner := bufio.NewScanner(bytes.NewReader(tape))
	scanner.Buffer(make([]byte, 0, 1<<16), 1<<30)
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), "\t")
		if len(fields) != 3 || fields[0] != "net-reply" {
			continue
		}
		if usage, _, found := modelbackend.UsageRead([]byte(agenttrace.TapeUnescape(fields[2]))); found {
			total += modelbackend.CostUSD(price, usage)
		}
	}
	return total
}

// TestIntegrationLogAndOperations is the T58c acceptance.
func TestIntegrationLogAndOperations(t *testing.T) {
	cx := cxPath(t)
	backends := filepath.Join(t.TempDir(), "backends.txt")
	os.WriteFile(backends, []byte("backend pricey\nprovider stub\nmodel stub-priced\nprice_input_usd_per_million 3\nprice_output_usd_per_million 15\n"), 0o600)
	e := e2eStart(t, cx, "-backends", backends)
	e.run("sandbox", "create", "log")
	message := toolDirective("write_file", map[string]any{"path": "/spiffs/loop.cx", "content": loopProgram}) +
		"[[then]]" + toolDirective("edit_file", map[string]any{"path": "/spiffs/loop.cx", "old_string": "20000000", "new_string": "2000"}) +
		"[[then]]" + toolDirective("run_cx", map[string]any{"files": []string{"/spiffs/loop.cx"}})

	followed := e.run("-json", "run", "start", "-sandbox", "log", "-agent", "femtoclaw", "-backend", "pricey", "-code-tools", "run_cx", "-message", message, "-follow")
	var runs []api.RunSummary
	e.json(&runs, "run", "list")
	r := e.runWait(runs[0].Identifier)
	if r.State != api.RunStateIdle {
		t.Fatalf("run %s", r.State)
	}
	all := e.run("-json", "log", r.Identifier)
	if followed != all {
		t.Fatalf("the follow stream got %d bytes, the log has %d", len(followed), len(all))
	}
	events := eventsParse(t, all)
	counts := agenttrace.EventsCount(events)
	if counts["llm"] != 4 || counts["tool"] != 3 || counts["proc"] != 1 || counts["file"] == 0 || counts["state"] != 2 {
		t.Fatalf("event counts %v", counts)
	}

	var rows []api.Operation
	e.json(&rows, "ops", r.Identifier)
	var order []string
	for _, op := range rows {
		switch {
		case op.Kind == "file" && op.Path == "spiffs/loop.cx" && op.FileOp == "write":
			order = append(order, "write")
		case op.Kind == "tool":
			order = append(order, op.ToolName)
		case op.Kind == "proc":
			order = append(order, "proc")
		}
	}
	want := "write_file write edit_file write run_cx proc"
	if got := strings.Join(order, " "); got != want {
		t.Fatalf("operations in order: %s, want %s", got, want)
	}
	var edit api.Operation
	for _, op := range rows {
		if op.Kind == "file" && op.FileOp == "write" && op.Path == "spiffs/loop.cx" {
			edit = op
		}
	}
	var full agenttrace.Event
	e.json(&full, "ops", r.Identifier, strconv.Itoa(edit.Sequence))
	if !strings.Contains(full.Delta, "-\tfor i := 0; i < 20000000; i++ {") || !strings.Contains(full.Delta, "+\tfor i := 0; i < 2000; i++ {") {
		t.Fatalf("edit delta %q", full.Delta)
	}

	price := modelbackend.Price{Input: 3, Output: 15}
	wantCost := tapeCost(t, e.tape(r.Identifier, 1), price)
	eventCost := 0.0
	for _, event := range events {
		eventCost += event.CostUSD
	}
	if wantCost == 0 || math.Abs(r.Totals.CostUSD-wantCost) > 1e-12 || math.Abs(eventCost-wantCost) > 1e-12 || math.Abs(r.Turns[0].Totals.CostUSD-wantCost) > 1e-12 {
		t.Fatalf("cost: run %v, turn %v, events %v, tape %v", r.Totals.CostUSD, r.Turns[0].Totals.CostUSD, eventCost, wantCost)
	}

	text := e.run("log", r.Identifier, "-kind", "file", "-turn", "1")
	if !strings.Contains(text, "write spiffs/loop.cx") || strings.Contains(text, " llm ") {
		t.Fatalf("log -kind file:\n%s", text)
	}
	var one []json.RawMessage
	for _, line := range strings.Split(strings.TrimSpace(e.run("-json", "log", r.Identifier, "-after", "3")), "\n") {
		one = append(one, json.RawMessage(line))
	}
	if len(one) != len(events)-3 {
		t.Fatalf("log -after 3 gave %d of %d events", len(one), len(events))
	}
}
