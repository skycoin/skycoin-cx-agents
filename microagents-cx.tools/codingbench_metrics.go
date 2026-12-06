package main

// The metrics of a coding benchmark run. Each harness writes the times of
// its model rounds to a file (++round-timings-file=FILE for the CX ports, a fourth
// argument for the C references): one line "round N ENCODE NETWORK DECODE
// BEFORE" per model request, in nanoseconds, and a last line "total TOTAL
// TAIL". Encode builds the request body, network runs from sending the
// request until the reply is read, decode parses the reply, and before is
// the time since the previous round ended (tools, files and agent logic).
// Tokens, bytes and tool calls come from the tape, which every harness of a
// task shares. The metrics go to NAME.metrics.tsv and never into a file
// that replay compares, since times differ from run to run.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
)

// Harness names, in the order the reports list them.
const (
	harnessCReference = "c-reference"
	harnessCXOldLoop  = "cx-old-loop"
	harnessCXWasm     = "cx-wasm"
)

var harnessOrder = []string{harnessCReference, harnessCXOldLoop, harnessCXWasm}

// harnessRound is one model round as a harness measured it.
type harnessRound struct {
	encode, network, decode, before time.Duration
}

// harnessRun is what one harness measured on one agent and task.
type harnessRun struct {
	harness, phase, networkSource, solved string
	// agentWithoutMetrics is set for zclaw, which writes no ++round-timings-file file.
	agentWithoutMetrics bool
	rounds              []harnessRound
	total, tail, wall   time.Duration
}

// tapeRound is one model round as the tape holds it.
type tapeRound struct {
	sent, received, calls, tokensIn, tokensOut int
	tokensCacheWrite, tokensCacheRead          int
	usage                                      bool
	model                                      string
}

// tapeRounds reads the model rounds of a tape: request and reply bytes, the
// tool calls the reply asks for, and the usage and model of the reply.
func tapeRounds(tape []byte) []tapeRound {
	var rounds []tapeRound
	for _, line := range strings.Split(string(tape), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 {
			continue
		}
		switch fields[0] {
		case "net-request":
			rounds = append(rounds, tapeRound{sent: len(agenttrace.TapeUnescape(fields[2]))})
		case "net-reply":
			if len(rounds) == 0 {
				continue
			}
			r := &rounds[len(rounds)-1]
			body := agenttrace.TapeUnescape(fields[2])
			r.received = len(body)
			var reply struct {
				Model   string `json:"model"`
				Content []struct {
					Type string `json:"type"`
				} `json:"content"`
				Usage *struct {
					InputTokens              int `json:"input_tokens"`
					OutputTokens             int `json:"output_tokens"`
					CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
					CacheReadInputTokens     int `json:"cache_read_input_tokens"`
				} `json:"usage"`
			}
			if json.Unmarshal([]byte(body), &reply) == nil {
				r.model = reply.Model
				for _, block := range reply.Content {
					if block.Type == "tool_use" {
						r.calls++
					}
				}
				if reply.Usage != nil {
					r.usage, r.tokensIn, r.tokensOut = true, reply.Usage.InputTokens, reply.Usage.OutputTokens
					r.tokensCacheWrite, r.tokensCacheRead = reply.Usage.CacheCreationInputTokens, reply.Usage.CacheReadInputTokens
				}
			}
		}
	}
	return rounds
}

// harnessMetricsRead reads the round times a harness wrote to path.
func harnessMetricsRead(path string) ([]harnessRound, time.Duration, time.Duration, error) {
	metricsFileBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("metrics: %w", err)
	}
	var rounds []harnessRound
	for _, line := range strings.Split(strings.TrimRight(string(metricsFileBytes), "\n"), "\n") {
		fields := strings.Split(line, "\t")
		numbers := make([]time.Duration, len(fields))
		for i := 1; i < len(fields); i++ {
			n, err := strconv.ParseInt(fields[i], 10, 64)
			if err != nil {
				return nil, 0, 0, fmt.Errorf("metrics %s: %q", filepath.Base(path), line)
			}
			numbers[i] = time.Duration(n)
		}
		switch {
		case fields[0] == "round" && len(fields) == 6:
			rounds = append(rounds, harnessRound{encode: numbers[2], network: numbers[3], decode: numbers[4], before: numbers[5]})
		case fields[0] == "total" && len(fields) == 3:
			return rounds, numbers[1], numbers[2], nil
		default:
			return nil, 0, 0, fmt.Errorf("metrics %s: %q", filepath.Base(path), line)
		}
	}
	return nil, 0, 0, fmt.Errorf("metrics %s: no total line", filepath.Base(path))
}

// harnessRunRead fills run with the round times in path, and checks that
// the harness made as many model requests as the tape holds.
func harnessRunRead(run *harnessRun, path string, tape []byte) error {
	rounds, total, tail, err := harnessMetricsRead(path)
	if errors.Is(err, fs.ErrNotExist) && run.agentWithoutMetrics {
		// zclaw writes no ++round-timings-file, so its rounds have no times.
		rounds, err = make([]harnessRound, len(tapeRounds(tape))), nil
	}
	if err != nil {
		return err
	}
	if want := len(tapeRounds(tape)); len(rounds) != want {
		return fmt.Errorf("%s made %d model requests, the tape holds %d", run.harness, len(rounds), want)
	}
	run.rounds, run.total, run.tail = rounds, total, tail
	return nil
}

// metricsRow is one line of NAME.metrics.tsv: one round, or with round
// "total" the whole run, of one harness on one agent and task.
type metricsRow struct {
	run, model, tokens, agent, harness, phase, networkSource string
	task, tier, category, network, solved, round             string
	calls, sent, received, tokensIn, tokensOut               int
	tokensCacheWrite, tokensCacheRead                        int
	encode, networkTime, decode, other, nonNetwork, total    int64
	wall                                                     int64
	turns                                                    int
	repeat                                                   int
}

var metricsColumns = []string{"run", "model", "tokens", "agent", "harness", "phase", "network_source",
	"task", "tier", "category", "network", "solved", "round", "repeat", "tool_calls", "bytes_sent", "bytes_received",
	"tokens_in", "tokens_out", "tokens_cache_write", "tokens_cache_read", "encode_us", "network_us", "decode_us", "other_us", "non_network_us", "total_us", "wall_us"}

// metricsModel names the model of a run: the scripted stub, the model the
// first reply names, or the model the run was told to use.
func metricsModel(c *config, rounds []tapeRound) string {
	if c.scripted {
		return "scripted-stub"
	}
	for _, r := range rounds {
		if r.model != "" {
			return r.model
		}
	}
	if c.model != "" {
		return c.model
	}
	return "unknown"
}

// metricsTokenSource says where the token counts come from: "estimated" by
// the scripted stub, "reply" from the usage of every reply, or "missing".
func metricsTokenSource(c *config, rounds []tapeRound) string {
	if c.scripted {
		return "estimated"
	}
	for _, r := range rounds {
		if !r.usage {
			return "missing"
		}
	}
	return "reply"
}

// metricsRows turns a harness run into its round rows and its total row.
func metricsRows(c *config, t task, agent string, repeat int, run harnessRun, tape []byte) []metricsRow {
	rounds := tapeRounds(tape)
	base := metricsRow{run: c.run, repeat: repeat, model: metricsModel(c, rounds), tokens: metricsTokenSource(c, rounds),
		agent: agent, harness: run.harness, phase: run.phase, networkSource: run.networkSource,
		task: t.taskName, tier: t.tier, category: t.category, network: t.network, solved: run.solved}
	total := base
	total.round = "total"
	var rows []metricsRow
	for i, hr := range run.rounds {
		row := base
		row.round = strconv.Itoa(i + 1)
		if i < len(rounds) {
			tr := rounds[i]
			row.calls, row.sent, row.received, row.tokensIn, row.tokensOut = tr.calls, tr.sent, tr.received, tr.tokensIn, tr.tokensOut
			row.tokensCacheWrite, row.tokensCacheRead = tr.tokensCacheWrite, tr.tokensCacheRead
		}
		row.encode, row.networkTime, row.decode, row.other = hr.encode.Microseconds(), hr.network.Microseconds(), hr.decode.Microseconds(), hr.before.Microseconds()
		row.nonNetwork = row.encode + row.decode + row.other
		row.total = row.nonNetwork + row.networkTime
		rows = append(rows, row)
		total.calls += row.calls
		total.sent += row.sent
		total.received += row.received
		total.tokensIn += row.tokensIn
		total.tokensOut += row.tokensOut
		total.tokensCacheWrite += row.tokensCacheWrite
		total.tokensCacheRead += row.tokensCacheRead
		total.encode += row.encode
		total.networkTime += row.networkTime
		total.decode += row.decode
	}
	total.total = run.total.Microseconds()
	total.other = total.total - total.encode - total.networkTime - total.decode
	total.nonNetwork = total.total - total.networkTime
	total.wall = run.wall.Microseconds()
	return append(rows, total)
}

func (r metricsRow) fields() []string {
	ints := []int64{int64(r.calls), int64(r.sent), int64(r.received), int64(r.tokensIn), int64(r.tokensOut),
		int64(r.tokensCacheWrite), int64(r.tokensCacheRead),
		r.encode, r.networkTime, r.decode, r.other, r.nonNetwork, r.total, r.wall}
	out := []string{r.run, r.model, r.tokens, r.agent, r.harness, r.phase, r.networkSource,
		r.task, r.tier, r.category, r.network, r.solved, r.round, strconv.Itoa(r.repeat)}
	for _, n := range ints {
		out = append(out, strconv.FormatInt(n, 10))
	}
	return out
}

func metricsRowParse(fields []string) (metricsRow, error) {
	if len(fields) != len(metricsColumns) {
		return metricsRow{}, fmt.Errorf("%d fields, want %d", len(fields), len(metricsColumns))
	}
	r := metricsRow{run: fields[0], model: fields[1], tokens: fields[2], agent: fields[3], harness: fields[4],
		phase: fields[5], networkSource: fields[6], task: fields[7], tier: fields[8], category: fields[9],
		network: fields[10], solved: fields[11], round: fields[12]}
	repeat, err := strconv.Atoi(fields[13])
	if err != nil {
		return r, fmt.Errorf("repeat: %w", err)
	}
	r.repeat = repeat
	var ints [14]int64
	for i := range ints {
		n, err := strconv.ParseInt(fields[14+i], 10, 64)
		if err != nil {
			return r, fmt.Errorf("%s: %w", metricsColumns[14+i], err)
		}
		ints[i] = n
	}
	r.calls, r.sent, r.received, r.tokensIn, r.tokensOut = int(ints[0]), int(ints[1]), int(ints[2]), int(ints[3]), int(ints[4])
	r.tokensCacheWrite, r.tokensCacheRead = int(ints[5]), int(ints[6])
	r.encode, r.networkTime, r.decode, r.other, r.nonNetwork, r.total, r.wall = ints[7], ints[8], ints[9], ints[10], ints[11], ints[12], ints[13]
	return r, nil
}

func metricsWrite(path string, rows []metricsRow) error {
	var b strings.Builder
	b.WriteString(strings.Join(metricsColumns, "\t") + "\n")
	for _, r := range rows {
		b.WriteString(strings.Join(r.fields(), "\t") + "\n")
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func metricsRead(path string) ([]metricsRow, error) {
	metricsFileBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimRight(string(metricsFileBytes), "\n"), "\n")
	if len(lines) == 0 || lines[0] != strings.Join(metricsColumns, "\t") {
		return nil, fmt.Errorf("%s: not a metrics file", path)
	}
	var rows []metricsRow
	for i, line := range lines[1:] {
		r, err := metricsRowParse(strings.Split(line, "\t"))
		if err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, i+2, err)
		}
		rows = append(rows, r)
	}
	return rows, nil
}

// harnessLabel names a harness in the reports. The recording runs the CX
// port on the old loop against the stub over HTTP, so it is kept apart.
func harnessLabel(r metricsRow) string {
	if r.phase == "record" {
		return r.harness + " (record)"
	}
	return r.harness
}

func harnessLabelRank(label string) int {
	for i, h := range harnessOrder {
		if label == h {
			return i
		}
	}
	return len(harnessOrder)
}

// report merges the replay metrics of -metrics into NAME.metrics.tsv,
// keeping its record rows, and writes the metrics section of
// NAME.results.md and the charts in NAME.chart.html.
func report(c *config) error {
	if c.run == "" || strings.ContainsAny(c.run, "./") {
		return errors.New("-run NAME without a dot or slash is required")
	}
	if c.runs == "" {
		c.runs = c.runsFolderDefault(false, c.run)
	}
	if err := c.runSettingsRead(); err != nil {
		return err
	}
	tsv := filepath.Join(c.runs, c.run+".metrics.tsv")
	existing, err := metricsRead(tsv)
	if err != nil {
		return err
	}
	var rows []metricsRow
	for _, r := range existing {
		if r.phase == "record" {
			rows = append(rows, r)
		}
	}
	type key struct {
		harness, agent, task, round string
		repeat                      int
	}
	seen := map[key]bool{}
	for _, path := range c.metricsInputs {
		added, err := metricsRead(path)
		if err != nil {
			return err
		}
		for _, r := range added {
			k := key{harnessLabel(r), r.agent, r.task, r.round, r.repeat}
			if r.phase == "record" || seen[k] {
				continue
			}
			seen[k] = true
			rows = append(rows, r)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.task != b.task {
			return a.task < b.task
		}
		if a.agent != b.agent {
			return a.agent < b.agent
		}
		if a.repeat != b.repeat {
			return a.repeat < b.repeat
		}
		return harnessLabelRank(harnessLabel(a)) < harnessLabelRank(harnessLabel(b))
	})
	if err := metricsWrite(tsv, rows); err != nil {
		return err
	}
	resultsPath := filepath.Join(c.runs, c.run+".results.md")
	results, err := os.ReadFile(resultsPath)
	if err != nil {
		return err
	}
	text, _, _ := strings.Cut(string(results), metricsSectionMarker)
	text = strings.TrimRight(text, "\n") + "\n\n" + metricsSection(c.run, rows, c.passes)
	if err := os.WriteFile(resultsPath, []byte(text), 0o644); err != nil {
		return err
	}
	page, sections := chartPage(c.run, rows, c.passes)
	chartPath := filepath.Join(c.runs, c.run+".chart.html")
	if err := os.WriteFile(chartPath, []byte(page), 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %s, %s and %s\n", tsv, resultsPath, chartPath)
	for _, s := range sections {
		width := chartWidth
		if s.png != "" {
			width = figureWidth + 48
		}
		fmt.Printf("section %s %dx%d\n", s.anchorIdentifier, width, s.height)
	}
	return nil
}

const metricsSectionMarker = "## Metrics per harness"

// totalRows keeps the total rows, the ones a report sums.
func totalRows(rows []metricsRow) []metricsRow {
	var out []metricsRow
	for _, r := range rows {
		if r.round == "total" {
			out = append(out, r)
		}
	}
	return out
}

// harnessLabels lists the harness labels of rows in report order.
func harnessLabels(rows []metricsRow) []string {
	set := map[string]bool{}
	for _, r := range rows {
		set[harnessLabel(r)] = true
	}
	var labels []string
	for l := range set {
		labels = append(labels, l)
	}
	sort.Slice(labels, func(i, j int) bool {
		ri, rj := harnessLabelRank(labels[i]), harnessLabelRank(labels[j])
		if ri != rj {
			return ri < rj
		}
		return labels[i] < labels[j]
	})
	return labels
}

func milliseconds(us int64) string {
	return strconv.FormatFloat(float64(us)/1000, 'f', 3, 64)
}

// tokensEstimated says whether any row holds estimated token counts.
func tokensEstimated(rows []metricsRow) bool {
	for _, r := range rows {
		if r.tokens == "estimated" {
			return true
		}
	}
	return false
}

// tokenHeader marks a token column estimated when any row is.
func tokenHeader(rows []metricsRow, columnName string) string {
	if tokensEstimated(rows) {
		return columnName + " (estimated)"
	}
	return columnName
}

// metricsSection is the part of NAME.results.md made from the metrics.
func metricsSection(run string, rows []metricsRow, passes int) string {
	totals := totalRows(rows)
	var b strings.Builder
	b.WriteString(metricsSectionMarker + "\n\n")
	fmt.Fprintf(&b, "This section shows what each harness measured on each task. It is written by `codingbench -mode report`, and every row of it, per round as well, is in [%s.metrics.tsv](%s.metrics.tsv). The charts are in [%s.chart.html](%s.chart.html).\n\n", run, run, run, run)
	b.WriteString("- Encode, decode and network times are measured inside each harness, with clock_gettime in the C references and time.UnixNano in the CX ports. They differ from run to run, so nothing that replay compares holds them.\n")
	b.WriteString("- Other time is the harness total minus encode, decode and network: tools, files and agent logic. Non-network time is encode, decode and other together. The total starts when the harness starts its agent, so it leaves out the start of cx; wall time in the TSV includes it.\n")
	b.WriteString("- On cx-wasm the times have a resolution of 1 ms, since time.UnixNano on js/wasm reads the wall clock of Date. A short encode or decode there shows 0 or 1 ms per round.\n")
	b.WriteString("- Network time of the C reference and of the recording is a real HTTP request through `backendstore post` to a server on the same host, with the start of that process. The CX ports replay their tapes, so their network time is the time to take the reply from the tape. No network is used there.\n")
	if tokensEstimated(rows) {
		b.WriteString("- The scripted stub has no model. Its token counts are estimates, ceil(bytes / 4) of the request body for input and of the reply's content array for output. They are not real token counts.\n")
	}
	networkTasks := map[string]bool{}
	allTasks := map[string]bool{}
	for _, r := range totals {
		allTasks[r.task] = true
		if r.network == "yes" {
			networkTasks[r.task] = true
		}
	}
	fmt.Fprintf(&b, "- A task is tagged network yes when it needs a network tool such as web_search. %d of the %d tasks are.\n\n", len(networkTasks), len(allTasks))

	b.WriteString("### Pass rate per model, agent and harness\n\n")
	b.WriteString("| Model | Agent | Harness | Solved | Rate | easy | medium | hard |\n|---|---|---|---|---|---|---|---|\n")
	for _, p := range passRates(totals, passes) {
		fmt.Fprintf(&b, "| %s | %s | %s | %d of %d | %.0f%% |", p.model, p.agent, p.harness, p.solved, p.total, p.rate())
		for _, tier := range taskTiers {
			fmt.Fprintf(&b, " %d of %d |", p.tierSolved[tier], p.tierTotal[tier])
		}
		b.WriteString("\n")
	}

	in, out := tokenHeader(rows, "Tokens in"), tokenHeader(rows, "Tokens out")
	b.WriteString("\n### Totals per agent, harness and network tag\n\n")
	fmt.Fprintf(&b, "| Agent | Harness | Network tag | Runs | Rounds | %s | %s | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|\n", in, out)
	for _, agent := range agents {
		for _, h := range harnessLabels(totals) {
			for _, tag := range []string{"yes", "no"} {
				var sum metricsRow
				tasks, rounds := 0, 0
				for _, r := range totals {
					if r.agent != agent || harnessLabel(r) != h || r.network != tag {
						continue
					}
					tasks++
					rounds += roundCount(rows, r)
					sum.tokensIn += r.tokensIn
					sum.tokensOut += r.tokensOut
					sum.encode += r.encode
					sum.decode += r.decode
					sum.networkTime += r.networkTime
					sum.nonNetwork += r.nonNetwork
					sum.other += r.other
					sum.total += r.total
				}
				if tasks == 0 {
					fmt.Fprintf(&b, "| %s | %s | %s | 0 | | | | | | | | | |\n", agent, h, tag)
					continue
				}
				fmt.Fprintf(&b, "| %s | %s | %s | %d | %d | %d | %d | %s | %s | %s | %s | %s | %s |\n", agent, h, tag, tasks, rounds,
					sum.tokensIn, sum.tokensOut, milliseconds(sum.encode), milliseconds(sum.decode), milliseconds(sum.networkTime),
					milliseconds(sum.nonNetwork), milliseconds(sum.other), milliseconds(sum.total))
			}
		}
	}

	b.WriteString("\n### Per task, agent, run and harness\n\n")
	fmt.Fprintf(&b, "| Task | Network tag | Agent | Run | Harness | Solved | Rounds | %s | %s | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n", in, out)
	for _, r := range totals {
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %s | %s | %d | %d | %d | %s | %s | %s | %s | %s | %s |\n", r.task, r.network, r.agent, r.repeat, harnessLabel(r), r.solved,
			roundCount(rows, r), r.tokensIn, r.tokensOut, milliseconds(r.encode), milliseconds(r.decode), milliseconds(r.networkTime),
			milliseconds(r.nonNetwork), milliseconds(r.other), milliseconds(r.total))
	}
	return b.String()
}

// roundCount is the number of round rows that belong to the total row.
func roundCount(rows []metricsRow, total metricsRow) int {
	n := 0
	for _, r := range rows {
		if r.round != "total" && r.task == total.task && r.agent == total.agent && r.repeat == total.repeat && harnessLabel(r) == harnessLabel(total) {
			n++
		}
	}
	return n
}

type passRate struct {
	model, agent, harness string
	solved, total         int
	tierSolved, tierTotal map[string]int
}

func (p passRate) rate() float64 {
	if p.total == 0 {
		return 0
	}
	return 100 * float64(p.solved) / float64(p.total)
}

// passRates counts the tasks solved per model, agent and harness. A task
// counts as solved when at least passes of its runs solved it.
func passRates(totals []metricsRow, passes int) []passRate {
	type key struct{ model, agent, harness string }
	type taskKey struct {
		key
		task string
	}
	index := map[key]int{}
	solvedRuns := map[taskKey]int{}
	var out []passRate
	for _, r := range totals {
		k := key{r.model, r.agent, harnessLabel(r)}
		i, found := index[k]
		if !found {
			i = len(out)
			index[k] = i
			out = append(out, passRate{model: k.model, agent: k.agent, harness: k.harness, tierSolved: map[string]int{}, tierTotal: map[string]int{}})
		}
		tk := taskKey{k, r.task}
		if _, seen := solvedRuns[tk]; !seen {
			solvedRuns[tk] = 0
			out[i].total++
			out[i].tierTotal[r.tier]++
		}
		if r.solved != "yes" {
			continue
		}
		solvedRuns[tk]++
		if solvedRuns[tk] == max(passes, 1) {
			out[i].solved++
			out[i].tierSolved[r.tier]++
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.model != b.model {
			return a.model < b.model
		}
		if a.agent != b.agent {
			return a.agent < b.agent
		}
		return harnessLabelRank(a.harness) < harnessLabelRank(b.harness)
	})
	return out
}
