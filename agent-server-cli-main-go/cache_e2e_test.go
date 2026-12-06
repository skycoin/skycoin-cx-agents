package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// runWaitState polls run show until the run is in state.
func (e *e2e) runWaitState(id, state string) api.Run {
	e.t.Helper()
	deadline := time.Now().Add(120 * time.Second)
	for {
		var r api.Run
		e.json(&r, "run", "show", id)
		if r.State == state {
			return r
		}
		if time.Now().After(deadline) {
			e.t.Fatalf("run %s is %s after 120 s, want %s", id, r.State, state)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (e *e2e) tape(id string, n int) []byte {
	e.t.Helper()
	tape, err := os.ReadFile(filepath.Join(e.data, "runs", id, fmt.Sprintf("turn-%d.tape", n)))
	if err != nil {
		e.t.Fatal(err)
	}
	return tape
}

// TestIntegrationModelCache is the T58d acceptance.
func TestIntegrationModelCache(t *testing.T) {
	cx := cxPath(t)
	backends := filepath.Join(t.TempDir(), "backends.txt")
	os.WriteFile(backends, []byte("backend pricey\nprovider stub\nmodel stub-priced\nprice_input_usd_per_million 1000000\nprice_output_usd_per_million 1000000\n"), 0o600)
	e := e2eStart(t, cx, "-backends", backends)
	for _, name := range []string{"s1", "s2", "s3", "s4", "s5", "s6", "s7", "s8", "s9"} {
		e.run("sandbox", "create", name)
	}
	message := toolDirective("write_file", map[string]any{"path": "/spiffs/a.txt", "content": "cached"})
	common := []string{"-agent", "femtoclaw", "-message", message, "-clock", "1796225984"}

	first := e.runStartWait(append([]string{"-sandbox", "s1"}, common...)...)
	second := e.runStartWait(append([]string{"-sandbox", "s2"}, common...)...)
	if first.Totals.CacheMisses != 2 || first.Totals.CacheHits != 0 {
		t.Fatalf("first run cache %+v", first.Totals)
	}
	if second.Totals.CacheHits != 2 || second.Totals.CacheMisses != 0 || second.Totals.CostUSD != 0 {
		t.Fatalf("second run cache %+v", second.Totals)
	}
	if !bytes.Equal(e.tape(first.Identifier, 1), e.tape(second.Identifier, 1)) {
		t.Fatal("the tapes of the two runs differ")
	}
	var shown api.Cache
	e.json(&shown, "cache", "show")
	if shown.Entries != 2 || shown.Hits != 2 || shown.Misses != 2 {
		t.Fatalf("cache show %+v", shown)
	}

	failing := []string{"-agent", "femtoclaw", "-message", "[[status 500]]", "-clock", "1796225984"}
	e.runStartWait(append([]string{"-sandbox", "s3"}, failing...)...)
	again := e.runStartWait(append([]string{"-sandbox", "s4"}, failing...)...)
	if again.Totals.CacheHits != 0 || again.Totals.CacheMisses == 0 {
		t.Fatalf("a 500 reply was stored: %+v", again.Totals)
	}
	e.json(&shown, "cache", "show")
	if shown.Entries != 2 {
		t.Fatalf("entries %d after two 500 replies, want 2", shown.Entries)
	}

	otherModel := e.runStartWait(append([]string{"-sandbox", "s5", "-model", "stub-other"}, common...)...)
	otherLimit := e.runStartWait(append([]string{"-sandbox", "s6", "-max-reply-tokens", "100"}, common...)...)
	refresh := e.runStartWait(append([]string{"-sandbox", "s7", "-cache", "refresh"}, common...)...)
	off := e.runStartWait(append([]string{"-sandbox", "s8", "-cache", "off"}, common...)...)
	for name, r := range map[string]api.Run{"another model": otherModel, "another reply limit": otherLimit, "refresh": refresh} {
		if r.Totals.CacheHits != 0 || r.Totals.CacheMisses != 2 {
			t.Errorf("%s: cache %+v, want 2 misses", name, r.Totals)
		}
	}
	if off.Totals.CacheHits != 0 || off.Totals.CacheMisses != 0 || off.Totals.Rounds != 2 {
		t.Errorf("cache off: %+v", off.Totals)
	}

	var started api.Run
	e.json(&started, "run", "start", "-sandbox", "s9", "-agent", "femtoclaw", "-backend", "pricey", "-max-cost-usd", "1", "-message", message)
	paused := e.runWaitState(started.Identifier, api.RunStatePaused)
	if paused.Reason != api.ReasonCostLimit || paused.Boundary != api.BoundaryModel {
		t.Fatalf("paused %s at %s, want cost_limit at model", paused.Reason, paused.Boundary)
	}
	if out, err := e.runErr("file", "put", "s9", "x.txt", "-"); err == nil {
		t.Fatalf("a file write to the sandbox of a paused run: %s", out)
	}
	e.run("run", "resume", started.Identifier, "-max-cost-usd", "1000000")
	done := e.runWait(started.Identifier)
	if done.State != api.RunStateIdle || done.Totals.Rounds != 2 || done.Totals.CostUSD < 1 {
		t.Fatalf("after resume: %s %+v", done.State, done.Totals)
	}

	var cleared api.CacheCleared
	e.json(&cleared, "cache", "clear", "-backend", "pricey")
	if cleared.Removed != 2 {
		t.Fatalf("cache clear -backend pricey removed %d, want 2", cleared.Removed)
	}
	e.json(&cleared, "cache", "clear")
	e.json(&shown, "cache", "show")
	if shown.Entries != 0 {
		t.Fatalf("entries %d after cache clear", shown.Entries)
	}
}
