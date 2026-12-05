package main

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"

	modelstub "github.com/skycoin/skycoin-cx-agents/modelstub-go"
)

// TestFunctionalModelPricesOpenRouterParse reads per token prices into dollars per
// million tokens, and prices a round with them.
func TestFunctionalModelPricesOpenRouterParse(t *testing.T) {
	list := `{"data":[{"id":"qwen/qwen3.8-27b","pricing":{"prompt":"0.0000002","completion":"0.0000008","input_cache_read":"0.00000005"}},{"id":"free/model","pricing":{"prompt":"0","completion":"0"}}]}`
	prices, err := modelbackend.PricesOpenRouterParse([]byte(list))
	if err != nil {
		t.Fatal(err)
	}
	p := prices["qwen/qwen3.8-27b"]
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	if !near(p.Input, 0.2) || !near(p.Output, 0.8) || !near(p.CacheRead, 0.05) || !near(p.CacheWrite, 0.2) {
		t.Errorf("price %+v", p)
	}
	if cost := modelbackend.CostUSD(p, modelbackend.Usage{TokensIn: 1000000, TokensOut: 500000, TokensCacheRead: 2000000}); !near(cost, 0.2+0.4+0.1) {
		t.Errorf("cost %v, want 0.7", cost)
	}
	if _, err := modelbackend.PricesOpenRouterParse([]byte(`{"data":[]}`)); err == nil {
		t.Error("an empty list parsed, want an error")
	}
}

// TestFunctionalStubSayAndTextBlocks checks the [[say]] directive and a user message
// of text blocks, as pi sends it, with a tool result of text blocks.
func TestFunctionalStubSayAndTextBlocks(t *testing.T) {
	first := `{"model":"m","messages":[{"role":"user","content":[{"type":"text","text":"Fix. [[tool edit {\"path\":\"/spiffs/a\"}]] [[then]] [[say CHANGED: a\nRESULT: pass]]"}]}]}`
	_, reply, err := modelstub.ReplyFor([]byte(first))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(reply, []byte(`"name":"edit"`)) {
		t.Fatalf("first reply has no edit call: %s", reply)
	}
	second := `{"model":"m","messages":[{"role":"user","content":[{"type":"text","text":"Fix. [[tool edit {\"path\":\"/spiffs/a\"}]] [[then]] [[say CHANGED: a\nRESULT: pass]]"}]},{"role":"assistant","content":[]},{"role":"user","content":[{"type":"tool_result","tool_use_id":"x","content":[{"type":"text","text":"ok"}]}]}]}`
	_, reply, err = modelstub.ReplyFor([]byte(second))
	if err != nil {
		t.Fatal(err)
	}
	var decoded modelstub.Reply
	if err := json.Unmarshal(reply, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Content) != 1 || decoded.Content[0].Text != "CHANGED: a\nRESULT: pass" || decoded.StopReason != "end_turn" {
		t.Errorf("second reply %s", reply)
	}
}

// TestIntegrationModelPriceLoad checks that a report of an OpenRouter run loads the
// price list it was recorded with, and leaves priced models alone.
func TestIntegrationModelPriceLoad(t *testing.T) {
	list := filepath.Join(t.TempDir(), "models.json")
	if err := os.WriteFile(list, []byte(`{"data":[{"id":"qwen/qwen-test-27b","pricing":{"prompt":"0.000001","completion":"0.000002"}}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	defer modelbackend.PriceDelete("qwen/qwen-test-27b")
	if err := modelbackend.PriceLoad("claude-haiku-5-5", "http://127.0.0.1:1/unused"); err != nil {
		t.Fatalf("a priced model fetched the list: %v", err)
	}
	server := httptest.NewServer(http.FileServer(http.Dir(filepath.Dir(list))))
	defer server.Close()
	if err := modelbackend.PriceLoad("qwen/qwen-test-27b", server.URL+"/models.json"); err != nil {
		t.Fatal(err)
	}
	if p, found := modelbackend.PriceFind("qwen/qwen-test-27b"); !found || p.Input != 1 || p.Output != 2 {
		t.Errorf("price %+v %v", p, found)
	}
}
