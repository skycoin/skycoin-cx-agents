package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	modelstub "github.com/skycoin/skycoin-cx-agents/modelstub-go"
)

func TestStubUsageIsEstimated(t *testing.T) {
	body := `{"model":"m","messages":[{"role":"user","content":"hello"}]}`
	status, data, err := modelstub.ReplyFor([]byte(body))
	if err != nil || status != 200 {
		t.Fatal(status, err)
	}
	var reply struct {
		Content json.RawMessage `json:"content"`
		Usage   modelstub.Usage `json:"usage"`
	}
	if err := json.Unmarshal(data, &reply); err != nil {
		t.Fatal(err)
	}
	if want := (len(body) + 3) / 4; reply.Usage.InputTokens != want {
		t.Errorf("input_tokens %d, want %d", reply.Usage.InputTokens, want)
	}
	if want := (len(reply.Content) + 3) / 4; reply.Usage.OutputTokens != want {
		t.Errorf("output_tokens %d, want %d", reply.Usage.OutputTokens, want)
	}
}

func TestMetricsRowsSumTheRounds(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "metrics.txt")
	if err := os.WriteFile(path, []byte("round\t1\t1000\t5000\t2000\t3000\nround\t2\t1000\t5000\t2000\t1000\ntotal\t40000\t4000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reply := `{"model":"m","content":[{"type":"tool_use"}],"usage":{"input_tokens":10,"output_tokens":3}}`
	tape := []byte("net-request\tu\tabcd\nnet-reply\t200\t" + reply + "\nnet-request\tu\tabcdefgh\nnet-reply\t200\t" + reply + "\n")
	run := harnessRun{harness: harnessCReference, phase: "replay", networkSource: "http", solved: "yes"}
	if err := harnessRunRead(&run, path, tape); err != nil {
		t.Fatal(err)
	}
	c := &config{run: "r"}
	rows := metricsRows(c, task{taskName: "t", tier: "easy", category: "fix-bug", network: "no"}, "femtoclaw", 2, run, tape)
	if len(rows) != 3 {
		t.Fatalf("%d rows, want 3", len(rows))
	}
	total := rows[2]
	if total.round != "total" || total.encode != 2 || total.networkTime != 10 || total.decode != 4 || total.total != 40 || total.other != 24 || total.nonNetwork != 30 {
		t.Errorf("total row %+v", total)
	}
	if total.tokensIn != 20 || total.tokensOut != 6 || total.calls != 2 || total.sent != 12 || total.tokens != "reply" || total.model != "m" {
		t.Errorf("tape fields of the total row %+v", total)
	}
	tsv := filepath.Join(dir, "m.tsv")
	if err := metricsWrite(tsv, rows); err != nil {
		t.Fatal(err)
	}
	back, err := metricsRead(tsv)
	if err != nil || len(back) != 3 || back[2] != total {
		t.Errorf("read back %+v, %v", back, err)
	}
	if err := harnessRunRead(&run, path, tape[:strings.Index(string(tape), "\nnet-request")+1]); err == nil {
		t.Error("two rounds against a tape of one were accepted")
	}
}

func TestTapeCostUSDCountsTheCacheTokens(t *testing.T) {
	first := `{"model":"claude-haiku-5-5","content":[],"usage":{"input_tokens":1000000,"output_tokens":1000000,"cache_creation_input_tokens":1000000}}`
	second := `{"model":"claude-haiku-5-5-20261101","content":[],"usage":{"input_tokens":0,"output_tokens":0,"cache_read_input_tokens":1000000}}`
	tape := []byte("net-request\tu\ta\nnet-reply\t200\t" + first + "\nnet-request\tu\tb\nnet-reply\t200\t" + second + "\nnet-request\tu\tc\nnet-reply\t529\t{}\n")
	rounds := tapeRounds(tape)
	if rounds[0].tokensCacheWrite != 1000000 || rounds[1].tokensCacheRead != 1000000 {
		t.Fatalf("cache tokens %+v", rounds)
	}
	cost, err := tapeCostUSD(rounds, "")
	// 0.10 in, 0.50 out, 0.125 cache write, 0.01 cache read
	if want := 0.735; err != nil || cost < want-1e-9 || cost > want+1e-9 {
		t.Fatalf("cost %v %v, want %v", cost, err, want)
	}
	if _, err := tapeCostUSD(tapeRounds([]byte("net-request\tu\ta\nnet-reply\t200\t{\"model\":\"x\",\"usage\":{}}\n")), ""); err == nil {
		t.Fatal("a model with no price was accepted")
	}
}

func TestPassRatesNeedPassesRunsPerTask(t *testing.T) {
	row := func(task, solved string, repeat int) metricsRow {
		return metricsRow{model: "m", agent: "femtoclaw", harness: harnessCXOldLoop, phase: "replay", task: task, tier: "easy", solved: solved, round: "total", repeat: repeat}
	}
	totals := []metricsRow{row("a", "yes", 1), row("a", "no", 2), row("a", "yes", 3), row("b", "yes", 1), row("b", "no", 2), row("b", "no", 3)}
	rates := passRates(totals, 2)
	if len(rates) != 1 || rates[0].solved != 1 || rates[0].total != 2 || rates[0].tierSolved["easy"] != 1 || rates[0].tierTotal["easy"] != 2 {
		t.Fatalf("pass rates %+v, want 1 of 2 tasks", rates)
	}
}

func TestComparePercentileIsNearestRank(t *testing.T) {
	values := []float64{5, 1, 4, 2, 3, 6, 7, 8, 9, 10}
	if p50, p90 := comparePercentile(values, 50), comparePercentile(values, 90); p50 != 5 || p90 != 9 {
		t.Fatalf("p50 %v p90 %v, want 5 and 9", p50, p90)
	}
}
