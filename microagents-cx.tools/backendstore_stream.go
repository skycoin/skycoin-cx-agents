package main

// Serve support for an agent that is not a CX port, such as pi: such a
// client writes no tape and no round times, and asks for a streamed reply.
// serve -tape and -metrics write both for it, and a request with "stream":
// true is forwarded and stored without streaming, then sent to the client
// as Anthropic server-sent events.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"sync"
	"time"

	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
)

// requestStreamStrip removes "stream": true from a request and says whether
// it was there. Any other request comes back with its bytes unchanged.
func requestStreamStrip(body []byte) ([]byte, bool, error) {
	if !bytes.Contains(body, []byte(`"stream"`)) {
		return body, false, nil
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil {
		return body, false, nil
	}
	if string(fields["stream"]) != "true" {
		return body, false, nil
	}
	delete(fields, "stream")
	stripped, err := json.Marshal(fields)
	return stripped, true, err
}

// anthropicReplyEventsWrite writes a Messages reply as the server-sent events
// a streaming request receives, one delta per content block.
func anthropicReplyEventsWrite(w io.Writer, reply []byte) error {
	var replyFields map[string]json.RawMessage
	if err := json.Unmarshal(reply, &replyFields); err != nil {
		return err
	}
	var blocks []map[string]json.RawMessage
	if err := json.Unmarshal(replyFields["content"], &blocks); err != nil {
		return err
	}
	start := map[string]json.RawMessage{}
	for k, v := range replyFields {
		start[k] = v
	}
	start["content"] = json.RawMessage("[]")
	start["stop_reason"] = json.RawMessage("null")
	events := []any{map[string]any{"type": "message_start", "message": start}}
	for i, block := range blocks {
		var kind string
		json.Unmarshal(block["type"], &kind)
		opening := map[string]json.RawMessage{"type": block["type"]}
		var delta map[string]any
		switch kind {
		case "text":
			var text string
			json.Unmarshal(block["text"], &text)
			opening["text"] = json.RawMessage(`""`)
			delta = map[string]any{"type": "text_delta", "text": text}
		case "tool_use":
			opening["id"], opening["name"], opening["input"] = block["id"], block["name"], json.RawMessage("{}")
			delta = map[string]any{"type": "input_json_delta", "partial_json": string(block["input"])}
		default:
			opening = block
		}
		events = append(events, map[string]any{"type": "content_block_start", "index": i, "content_block": opening})
		if delta != nil {
			events = append(events, map[string]any{"type": "content_block_delta", "index": i, "delta": delta})
		}
		events = append(events, map[string]any{"type": "content_block_stop", "index": i})
	}
	usage := replyFields["usage"]
	if usage == nil {
		usage = json.RawMessage("{}")
	}
	stopReason := replyFields["stop_reason"]
	if stopReason == nil {
		stopReason = json.RawMessage("null")
	}
	events = append(events,
		map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": stopReason, "stop_sequence": nil}, "usage": usage},
		map[string]any{"type": "message_stop"})
	for _, event := range events {
		eventJSONBytes, err := json.Marshal(event)
		if err != nil {
			return err
		}
		var kind struct {
			Type string `json:"type"`
		}
		json.Unmarshal(eventJSONBytes, &kind)
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind.Type, eventJSONBytes); err != nil {
			return err
		}
	}
	return nil
}

// serveLog writes the tape records and round times of serve -tape and
// -metrics. A nil serveLog writes nothing. Network is the time serve took
// to answer a request, and before the time from the previous reply, or from
// the start, to the request: the client's own work between rounds.
type serveLog struct {
	mu          sync.Mutex
	tapePath    string
	metricsPath string
	start       time.Time
	lastEnd     time.Time
	rounds      int
	pending     time.Time
	err         error
}

func serveLogStart(tapePath, metricsPath string) *serveLog {
	if tapePath == "" && metricsPath == "" {
		return nil
	}
	now := time.Now()
	l := &serveLog{tapePath: tapePath, metricsPath: metricsPath, start: now, lastEnd: now}
	for _, path := range []string{tapePath, metricsPath} {
		if path != "" && l.err == nil {
			l.err = os.WriteFile(path, nil, 0o644)
		}
	}
	return l
}

func (l *serveLog) roundWrite(url string, request []byte, status int, reply []byte, arrival time.Time) error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	if l.err == nil && l.tapePath != "" {
		record := "net-request\t" + agenttrace.TapeEscape(url) + "\t" + agenttrace.TapeEscape(string(request)) + "\n" +
			"net-reply\t" + strconv.Itoa(status) + "\t" + agenttrace.TapeEscape(string(reply)) + "\n"
		l.err = fileAppend(l.tapePath, record)
	}
	if l.err != nil {
		l.mu.Unlock()
		return l.err
	}
	l.pending = arrival
	return nil
}

// replyEnd closes the round roundWrite opened, once the reply is sent.
func (l *serveLog) replyEnd(sendErr error) {
	if l == nil {
		return
	}
	defer l.mu.Unlock()
	now := time.Now()
	l.rounds++
	if l.metricsPath != "" && l.err == nil {
		line := fmt.Sprintf("round\t%d\t0\t%d\t0\t%d\n", l.rounds, now.Sub(l.pending).Nanoseconds(), l.pending.Sub(l.lastEnd).Nanoseconds())
		l.err = fileAppend(l.metricsPath, line)
	}
	if l.err == nil {
		l.err = sendErr
	}
	l.lastEnd = now
}

// finish writes the total line of the round times when serve stops.
func (l *serveLog) finish() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.metricsPath != "" && l.err == nil {
		now := time.Now()
		l.err = fileAppend(l.metricsPath, fmt.Sprintf("total\t%d\t%d\n", now.Sub(l.start).Nanoseconds(), now.Sub(l.lastEnd).Nanoseconds()))
	}
	return l.err
}

func fileAppend(path, text string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
