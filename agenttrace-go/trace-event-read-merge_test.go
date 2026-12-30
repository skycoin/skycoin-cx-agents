package agenttrace

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFunctionalDeltaUnified(t *testing.T) {
	cases := []struct{ name, before, after, want string }{
		{"equal", "a\n", "a\n", ""},
		{"new file", "", "a\nb\n", "@@ -0,0 +1,2 @@\n+a\n+b\n"},
		{"deleted", "a\n", "", "@@ -1 +0,0 @@\n-a\n"},
		{"changed line", "one\ntwo\nthree\n", "one\n2\nthree\nfour\n", "@@ -1,3 +1,4 @@\n one\n-two\n+2\n three\n+four\n"},
		{"no newline at end", "a\nb", "a\nc", "@@ -1,2 +1,2 @@\n a\n-b\n\\ No newline at end of file\n+c\n\\ No newline at end of file\n"},
		{"two hunks", "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n", "x\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\ny\n", "@@ -1,4 +1,4 @@\n-1\n+x\n 2\n 3\n 4\n@@ -9,4 +9,4 @@\n 9\n 10\n 11\n-12\n+y\n"},
	}
	for _, c := range cases {
		if got := Delta(c.before, c.after); got != c.want {
			t.Errorf("%s: delta\n%s\nwant\n%s", c.name, got, c.want)
		}
	}
}

func TestFunctionalExchangeEventsPairToolUseWithResult(t *testing.T) {
	tracer := ExchangeTracerMake(SourceModel)
	first := tracer.ExchangeEvents(Exchange{
		URL:       "http://127.0.0.1:18080/v1/messages",
		Request:   []byte(`{"model":"m1","messages":[{"role":"user","content":"read it"}]}`),
		Status:    200,
		Reply:     []byte(`{"model":"m1","content":[{"type":"text","text":"ok"},{"type":"tool_use","id":"t1","name":"read_file","input":{"path":"/spiffs/a"}}],"usage":{"input_tokens":12,"output_tokens":3}}`),
		StartNano: 100, EndNano: 150,
	})
	if len(first) != 1 || first[0].Kind != KindLLM || first[0].Model != "m1" || first[0].TokensIn != 12 || first[0].TokensOut != 3 || first[0].DurationNano != 50 {
		t.Fatalf("first exchange gave %+v", first)
	}
	second := tracer.ExchangeEvents(Exchange{
		Request:   []byte(`{"model":"m1","messages":[{"role":"user","content":"read it"},{"role":"assistant","content":[]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":"hello"}]}]}`),
		Status:    200,
		Reply:     []byte(`{"content":[{"type":"text","text":"done"}],"usage":{"input_tokens":20,"output_tokens":1}}`),
		StartNano: 170, EndNano: 200,
	})
	if len(second) != 2 || second[0].Kind != KindTool || second[1].Kind != KindLLM {
		t.Fatalf("second exchange gave %+v", second)
	}
	tool := second[0]
	if tool.ToolName != "read_file" || tool.ToolCallIdentifier != "t1" || string(tool.ToolInput) != `{"path":"/spiffs/a"}` || tool.ToolResult != "hello" || tool.StartNano != 150 || tool.DurationNano != 20 {
		t.Errorf("tool event %+v", tool)
	}
	if rest := tracer.ExchangeFinish(); len(rest) != 0 {
		t.Errorf("tools left after a reply without tool_use: %+v", rest)
	}
}

func TestFunctionalTextEventsReadFoldsFileCommands(t *testing.T) {
	file, err := os.Open(filepath.Join("testdata", "cx-trace.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	events, err := EventsRead(file)
	if err != nil {
		t.Fatal(err)
	}
	var summary []string
	for _, event := range events {
		summary = append(summary, event.Kind+" "+event.Operation+" "+event.Path+event.Command)
	}
	want := []string{"file write notes.md", "file read notes.md", "file write notes.md", "file list .", "proc  sh -c 'echo hi; exit 3'"}
	if strings.Join(summary, "|") != strings.Join(want, "|") {
		t.Fatalf("events %q, want %q", summary, want)
	}
	if events[2].Delta != "@@ -1,3 +1,4 @@\n one\n-two\n+2\n three\n+four\n" || !events[2].BeforeFound || events[2].Bytes != 17 {
		t.Errorf("second write %+v", events[2])
	}
	if events[4].ExitCode != 3 || events[4].Output != "hi\n" {
		t.Errorf("proc event %+v", events[4])
	}
	if events[0].StartNano == 0 || events[0].DurationNano <= 0 {
		t.Errorf("the folded write has no time: %+v", events[0])
	}
}

// The events of a tape have one llm event per net-request and one tool
// event per tool_use block of the replies.
func TestFunctionalTapeEventsReadMatchesTheTape(t *testing.T) {
	path := filepath.Join("..", "codingbench-cx.test", "scripted-stub.femtoclaw.fix-bug-greeting-typo.tape.txt")
	tape, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	events, err := TapeEventsRead(bytes.NewReader(tape), "femtoclaw")
	if err != nil {
		t.Fatal(err)
	}
	requests := strings.Count(string(tape), "\nnet-request\t")
	toolUses := 0
	for _, line := range strings.Split(string(tape), "\n") {
		if strings.HasPrefix(line, "net-reply\t") {
			toolUses += strings.Count(line, `"type":"tool_use"`)
		}
	}
	counts := EventsCount(events)
	if counts[KindLLM] != requests || counts[KindTool] != toolUses || counts[KindRun] != 1 {
		t.Fatalf("counts %v, want %d llm and %d tool events", counts, requests, toolUses)
	}
	for _, event := range events {
		if event.Kind == KindTool && (event.ToolName != "edit_file" || !strings.HasPrefix(event.ToolResult, "OK: edited /spiffs/greet.cx")) {
			t.Errorf("tool event %+v", event)
		}
		if event.Kind == KindFile && event.Operation == FileOperationWrite && event.Path == "/spiffs/greet.cx" && !strings.Contains(event.Delta, "-\tstring.PrintLine(\"Helo, world\")\n+\tstring.PrintLine(\"Hello, world\")\n") {
			t.Errorf("write delta %q", event.Delta)
		}
	}
	var buffer bytes.Buffer
	if err := EventsWrite(&buffer, events); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(buffer.String(), "\n"); lines != len(events) {
		t.Errorf("%d NDJSON lines for %d events", lines, len(events))
	}
	again, err := EventsRead(&buffer)
	if err != nil || len(again) != len(events) || again[3].Request != events[3].Request {
		t.Errorf("read back %d events, %v", len(again), err)
	}
}

func TestFunctionalEventsMergeOrdersByTime(t *testing.T) {
	merged := EventsMerge([]Event{{Kind: KindLLM, StartNano: 10}, {Kind: KindLLM, StartNano: 30}}, []Event{{Kind: KindFile, StartNano: 20}})
	if merged[0].StartNano != 10 || merged[1].Kind != KindFile || merged[2].Sequence != 3 {
		t.Errorf("merged %+v", merged)
	}
}

func TestFunctionalStreamWriterNumbersLines(t *testing.T) {
	var buffer bytes.Buffer
	writer := StreamWriterMake(&buffer)
	writer.StreamEventsWrite(Event{Kind: KindRun}, Event{Kind: KindLLM})
	writer.StreamEventsWrite(Event{Kind: KindTool})
	if got := buffer.String(); got != "{\"seq\":1,\"kind\":\"run\"}\n{\"seq\":2,\"kind\":\"llm\"}\n{\"seq\":3,\"kind\":\"tool\"}\n" {
		t.Errorf("stream %q", got)
	}
}

// Every tape of the agent tests and the scripted stub runs gives one llm
// event per net-request and one tool event per tool_use of a reply. A reply
// that is not RFC 8259 JSON, which some tests send on purpose, gives its
// llm event but no tool events.
func TestFunctionalTapeEventsReadCountsEveryTape(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "*", "*.tape.txt"))
	if err != nil || len(paths) < 100 {
		t.Fatalf("%d tapes, %v", len(paths), err)
	}
	for _, path := range paths {
		tape, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		requests, toolUses := 0, 0
		for _, line := range strings.Split(string(tape), "\n") {
			switch {
			case strings.HasPrefix(line, "net-request\t"):
				requests++
			case strings.HasPrefix(line, "net-reply\t") && json.Valid([]byte(TapeUnescape(strings.SplitN(line, "\t", 3)[2]))):
				toolUses += strings.Count(line, `"type":"tool_use"`)
			}
		}
		events, err := TapeEventsRead(bytes.NewReader(tape), "")
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if counts := EventsCount(events); counts[KindLLM] != requests || counts[KindTool] != toolUses {
			t.Errorf("%s: %d llm and %d tool events, the tape has %d requests and %d tool_use blocks", path, counts[KindLLM], counts[KindTool], requests, toolUses)
		}
	}
}

// A dir-create line gives a mkdir event, which failed when it has a reason.
func TestFunctionalTapeEventsReadDirectoryCreate(t *testing.T) {
	events, err := TapeEventsRead(strings.NewReader("dir-create\t/spiffs/a\tok\ndir-create\t/spiffs/a\tfailed: File exists\n"), "")
	if err != nil {
		t.Fatal(err)
	}
	var codes []int
	for _, event := range events {
		if event.Kind == KindFile && event.Operation == FileOperationMkdir && event.Path == "/spiffs/a" {
			codes = append(codes, int(event.Code))
		}
	}
	if len(codes) != 2 || codes[0] != 0 || codes[1] != 1 {
		t.Errorf("mkdir events have the codes %v", codes)
	}
}

func TestFunctionalTextEventsReadKeepsWriteContent(t *testing.T) {
	file, err := os.Open(filepath.Join("testdata", "cx-trace.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	events, err := TextEventsRead(file)
	if err != nil {
		t.Fatal(err)
	}
	write := events[0]
	if write.Operation != FileOperationWrite || write.ContentBefore != "one\n2\nthree\nfour\n" || write.ContentAfter != "one\ntwo\nthree\n" {
		t.Fatalf("first write %+v", write)
	}
	var out bytes.Buffer
	if err := EventsWrite(&out, events[:1]); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "three\\nfour") {
		t.Fatalf("the content reached the trace: %s", out.String())
	}
}

func TestFunctionalStreamWriterGoesOnFromASequence(t *testing.T) {
	var out bytes.Buffer
	writer := StreamWriterMake(&out)
	writer.StreamSequenceSet(7)
	writer.StreamEventsWrite(Event{Kind: KindState, State: "paused"})
	if !strings.HasPrefix(out.String(), `{"seq":8,"kind":"state"`) {
		t.Fatalf("got %s", out.String())
	}
}
