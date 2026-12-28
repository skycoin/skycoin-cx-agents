package main

import (
	"bytes"
	"encoding/json"
	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
	modelstub "github.com/skycoin/skycoin-cx-agents/modelstub-go"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	bolt "go.etcd.io/bbolt"
)

// providerTestRequest has every part the ports send: a system prompt, tools,
// a text message, an assistant turn with a tool call and a tool result.
const providerTestRequest = `{"model":"claude-opus-4-5","max_tokens":4096,"system":"You are terse.",` +
	`"messages":[{"role":"user","content":"read /spiffs/a.md"},` +
	`{"role":"assistant","content":[{"type":"text","text":"Let me check."},{"type":"tool_use","id":"toolu_1","name":"read_file","input":{"path":"/spiffs/a.md"}}]},` +
	`{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_1","content":"hello"}]}],` +
	`"tools":[{"name":"read_file","description":"Read a file.","input_schema":{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}}]}`

func upstreamCounting(t *testing.T, format string, count *int64, seen *[]byte) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(count, 1)
		body, _ := io.ReadAll(r.Body)
		if seen != nil {
			*seen = body
		}
		reply, err := modelbackend.StubReplyInFormat(format, body, 1)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(reply.Status)
		w.Write(reply.Body)
	}))
	t.Cleanup(server.Close)
	return server
}

func memoServerPost(t *testing.T, s *memoServer, body string) (int, []byte) {
	server := httptest.NewServer(s)
	defer server.Close()
	resp, err := http.Post(server.URL+"/v1/messages", "application/json", bytes.NewReader([]byte(body)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	reply, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, reply
}

// TestIntegrationServeRecordReplayPerProvider records a request through the stub of
// each provider format, checks the port gets an Anthropic reply with the
// tool call, and replays it from the store with no upstream.
func TestIntegrationServeRecordReplayPerProvider(t *testing.T) {
	request := `{"model":"claude-opus-4-5","max_tokens":1024,"system":"s","messages":[{"role":"user","content":"go [[tool read_file {\"path\":\"/spiffs/a.md\"}]]"}],` +
		`"tools":[{"name":"read_file","description":"Read a file.","input_schema":{"type":"object"}}]}`
	for _, provider := range []string{modelbackend.ProviderAnthropic, modelbackend.ProviderOpenAI, modelbackend.ProviderOpenRouter} {
		t.Run(provider, func(t *testing.T) {
			var count int64
			upstream := upstreamCounting(t, provider, &count, nil)
			path := filepath.Join(t.TempDir(), "store.bolt")
			db, err := bolt.Open(path, 0o644, &bolt.Options{Timeout: time.Second})
			if err != nil {
				t.Fatal(err)
			}
			recorder := &memoServer{db: db, memo: true, provider: provider, upstream: upstream.URL}
			status, recorded := memoServerPost(t, recorder, request)
			db.Close()
			var reply modelstub.Reply
			if err := json.Unmarshal(recorded, &reply); err != nil || status != 200 {
				t.Fatalf("record: %d %s %v", status, recorded, err)
			}
			if reply.StopReason != "tool_use" || len(reply.Content) != 2 || reply.Content[1].ToolName != "read_file" || string(reply.Content[1].Input) != `{"path":"/spiffs/a.md"}` {
				t.Fatalf("record: not the tool call: %s", recorded)
			}
			db, err = bolt.Open(path, 0o644, &bolt.Options{Timeout: time.Second, ReadOnly: true})
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			replayer := &memoServer{db: db, memo: true, replay: true, provider: provider}
			status, replayed := memoServerPost(t, replayer, request)
			if status != 200 || !bytes.Equal(replayed, recorded) || count != 1 {
				t.Fatalf("replay: %d, %d upstream requests, %s", status, count, replayed)
			}
			other := &memoServer{db: db, memo: true, replay: true, provider: modelbackend.ProviderAnthropic, model: "other-model"}
			if status, _ := memoServerPost(t, other, request); status != http.StatusBadGateway {
				t.Fatalf("a replay with another model found the reply: %d", status)
			}
		})
	}
}

func TestIntegrationServeMemoOffForwardsEveryRequest(t *testing.T) {
	var count int64
	var seen []byte
	upstream := upstreamCounting(t, modelbackend.ProviderAnthropic, &count, &seen)
	s := &memoServer{memo: false, provider: modelbackend.ProviderAnthropic, model: "claude-haiku-5-5", upstream: upstream.URL}
	request := `{"model":"claude-opus-4-5","messages":[{"role":"user","content":"hi"}]}`
	for i := 0; i < 2; i++ {
		if status, _ := memoServerPost(t, s, request); status != 200 {
			t.Fatalf("status %d", status)
		}
	}
	if count != 2 {
		t.Fatalf("%d upstream requests, want 2", count)
	}
	if modelbackend.RequestModel(seen) != "claude-haiku-5-5" {
		t.Fatalf("upstream got model %q, want the -model one", modelbackend.RequestModel(seen))
	}
}

func TestIntegrationServeCacheMarksOnlyTheUpstreamCopy(t *testing.T) {
	var count int64
	var seen []byte
	upstream := upstreamCounting(t, modelbackend.ProviderAnthropic, &count, &seen)
	db, err := bolt.Open(filepath.Join(t.TempDir(), "store.bolt"), 0o644, &bolt.Options{Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := &memoServer{db: db, memo: true, provider: modelbackend.ProviderAnthropic, model: "claude-haiku-5-5", cache: true, upstream: upstream.URL}
	if status, _ := memoServerPost(t, s, providerTestRequest); status != 200 {
		t.Fatalf("status %d", status)
	}
	var sent struct {
		Model  string `json:"model"`
		System []struct {
			Text         string          `json:"text"`
			CacheControl json.RawMessage `json:"cache_control"`
		} `json:"system"`
	}
	if err := json.Unmarshal(seen, &sent); err != nil || sent.Model != "claude-haiku-5-5" || len(sent.System) != 1 ||
		sent.System[0].Text != "You are terse." || string(sent.System[0].CacheControl) != `{"type":"ephemeral"}` {
		t.Fatalf("upstream got %s (%v)", seen, err)
	}
	var stored []byte
	db.View(func(tx *bolt.Tx) error {
		stored = append(stored, tx.Bucket(requestsBucket).Get([]byte(s.keyOf([]byte(providerTestRequest))))...)
		return nil
	})
	if string(stored) != providerTestRequest {
		t.Fatalf("the store holds %s, want the port's request", stored)
	}
}

// TestIntegrationServeRecordRepeatedRequest sends the same request twice to a
// stub that is overloaded once. The store must not answer the repeat with the
// error, and Retry-After must reach the agent.
func TestIntegrationServeRecordRepeatedRequest(t *testing.T) {
	stub := httptest.NewServer(&stubServer{format: modelbackend.ProviderAnthropic, stopChannel: make(chan struct{})})
	defer stub.Close()
	db, err := bolt.Open(filepath.Join(t.TempDir(), "store.bolt"), 0o600, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	serve := httptest.NewServer(&memoServer{db: db, memo: true, provider: modelbackend.ProviderAnthropic, upstream: stub.URL})
	defer serve.Close()
	request := `{"model":"m","messages":[{"role":"user","content":"[[status 529 retry-after 3]] [[next attempt]] [[say done]]"}]}`
	for _, want := range []struct {
		status     int
		retryAfter string
	}{{529, "3"}, {200, ""}, {200, ""}} {
		resp, err := http.Post(serve.URL, "application/json", strings.NewReader(request))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want.status || resp.Header.Get("Retry-After") != want.retryAfter {
			t.Fatalf("status %d, Retry-After %q, want %+v", resp.StatusCode, resp.Header.Get("Retry-After"), want)
		}
	}
}
