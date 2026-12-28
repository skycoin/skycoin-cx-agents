//go:build js && wasm

package main

import (
	"bufio"
	"fmt"
	"strings"
	"syscall/js"
	"time"

	"github.com/skycoin/skycoin-cx-agents/jsoncodec-go"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
)

// eventSummary says what an event did on one line.
func eventSummary(e agenttrace.Event) string {
	switch e.Kind {
	case agenttrace.KindLLM:
		cost := money(e.CostUSD)
		if e.Cache == "hit" {
			cost = "saved " + money(e.CostSavedUSD)
		}
		tokens := api.Totals{TokensIn: int64(e.TokensIn), TokensOut: int64(e.TokensOut), CacheRead: int64(e.TokensCacheRead), CacheWrite: int64(e.TokensCacheWrite),
			CacheReadReported: e.TokensCacheReadReported, CacheWriteReported: e.TokensCacheWriteReported}
		return fmt.Sprintf("%s %d · %s · cache %s · %s · %s", e.Model, e.Status, tokens.TokenCountsText(), e.Cache, cost, time.Duration(e.DurationNano).Round(time.Millisecond))
	case agenttrace.KindTool:
		text := e.ToolName + " " + short(string(e.ToolInput), 140)
		if e.ToolFailed {
			text += " FAILED"
		}
		if e.ToolResult != "" {
			text += " → " + short(e.ToolResult, 120)
		}
		return text
	case agenttrace.KindFile:
		text := fmt.Sprintf("%s %s %d bytes", e.Operation, strings.TrimPrefix(e.Path, "spiffs/"), e.Bytes)
		if e.Code != 0 {
			text += fmt.Sprintf(" (code %d)", e.Code)
		}
		return text
	case agenttrace.KindProc:
		return fmt.Sprintf("%s → exit %d %s", short(e.Command, 80), e.ExitCode, short(e.Output, 100))
	case agenttrace.KindState:
		return e.State + " " + e.Output
	}
	return e.Kind
}

// eventRow is one event of a log, with its delta under a file write.
func eventRow(e agenttrace.Event) js.Value {
	what := elementCreate("div", attrs{"class": "what"}, eventSummary(e))
	if e.Kind == agenttrace.KindFile && e.Delta != "" {
		childrenAdd(what, elementCreate("details", nil, elementCreate("summary", attrs{"class": "small muted"}, "delta"), diffView(e.Delta)))
	}
	return elementCreate("div", attrs{"class": "event", "data-test": "event", "data-kind": e.Kind},
		elementCreate("span", attrs{"class": "seq"}, fmt.Sprint(e.Sequence)),
		elementCreate("span", attrs{"class": "kind " + e.Kind}, fmt.Sprintf("t%d %s", e.Turn, e.Kind)),
		what)
}

// eventsFollow reads the log of a run from after, calling each for every
// event, until the run is done or the page closes. It returns the last
// sequence number seen.
func (p *page) eventsFollow(run string, after int, each func(agenttrace.Event)) int {
	for p.ctx.Err() == nil {
		followClient := *client
		followClient.Context = p.ctx
		body, err := followClient.RunEvents(run, api.EventsFilter{After: after}, true)
		if err != nil {
			return after
		}
		scanner := bufio.NewScanner(body)
		scanner.Buffer(make([]byte, 0, 1<<16), 1<<28)
		for scanner.Scan() {
			var e agenttrace.Event
			if jsoncodec.Decode(scanner.Bytes(), &e) != nil {
				continue
			}
			after = e.Sequence
			each(e)
		}
		body.Close()
		shown, err := client.RunShow(run)
		if err != nil || !api.RunActive(shown.State) {
			return after
		}
	}
	return after
}
