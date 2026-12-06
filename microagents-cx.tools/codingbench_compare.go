package main

// codingbench -mode compare -run NAME -compare RUN1,RUN2 puts recorded
// model runs side by side. It reads RUN.metrics.tsv and RUN.run.txt of each
// and writes NAME.compare.md and NAME.compare.html, a page of one chart per
// section sized for a phone, each rendered alone when opened with #ID.

import (
	"errors"
	"fmt"
	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
	"html"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const (
	compareWidth = 1068
	compareLabel = 330
	compareBarX  = compareLabel + 10
)

// compareRun is one recorded model run and its settings.
type compareRun struct {
	runName, model string
	passes         int
	rows           []metricsRow
}

// compareRecordRounds are the round rows of the recording, with the model.
func (r compareRun) recordRounds() []metricsRow {
	var out []metricsRow
	for _, row := range r.rows {
		if row.phase == "record" && row.round != "total" {
			out = append(out, row)
		}
	}
	return out
}

func (r compareRun) recordTotals() []metricsRow {
	var out []metricsRow
	for _, row := range r.rows {
		if row.phase == "record" && row.round == "total" {
			out = append(out, row)
		}
	}
	return out
}

func compareRunsRead(c *config, names []string) ([]compareRun, error) {
	var runs []compareRun
	for _, runName := range names {
		rc := *c
		rc.run = runName
		if err := rc.runSettingsRead(); err != nil {
			return nil, err
		}
		if rc.scripted {
			return nil, fmt.Errorf("%s is scripted: a harness check, not a model run, and is not compared", runName)
		}
		rows, err := metricsRead(filepath.Join(c.runs, runName+".metrics.tsv"))
		if err != nil {
			return nil, err
		}
		run := compareRun{runName: runName, passes: rc.passes, rows: rows}
		for _, row := range rows {
			if row.phase == "record" {
				run.model = row.model
				break
			}
		}
		if run.model == "" {
			return nil, fmt.Errorf("%s.metrics.tsv has no recording rows", runName)
		}
		if err := modelbackend.PriceLoad(run.model, c.priceList); err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, nil
}

// compareRoundCostUSD prices one recorded round from its usage.
func compareRoundCostUSD(r metricsRow) float64 {
	price, found := modelbackend.PriceFind(r.model)
	if !found {
		return 0
	}
	return (float64(r.tokensIn)*price.Input + float64(r.tokensCacheRead)*price.Input*0.1 +
		float64(r.tokensCacheWrite)*price.Input*1.25 + float64(r.tokensOut)*price.Output) / 1e6
}

// comparePercentile is the nearest rank percentile of values, p in 0..100.
func comparePercentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	s := append([]float64(nil), values...)
	sort.Float64s(s)
	rank := int(p/100*float64(len(s))+0.999999) - 1
	return s[max(0, min(rank, len(s)-1))]
}

// compareSolved says per agent and task whether at least passes of the
// recorded runs solved it, with the tier and category of the task.
type compareTask struct {
	agent, task, tier, category string
	solved                      bool
}

func (r compareRun) tasks() []compareTask {
	type key struct{ agent, task string }
	count := map[key]int{}
	meta := map[key]metricsRow{}
	var order []key
	for _, row := range r.recordTotals() {
		k := key{row.agent, row.task}
		if _, found := meta[k]; !found {
			order = append(order, k)
			meta[k] = row
		}
		if row.solved == "yes" {
			count[k]++
		}
	}
	var out []compareTask
	for _, k := range order {
		out = append(out, compareTask{k.agent, k.task, meta[k].tier, meta[k].category, count[k] >= r.passes})
	}
	return out
}

func compareSVG(height int, body string) string {
	return fmt.Sprintf(`<svg width="%d" height="%d" viewBox="0 0 %d %d" role="img">%s</svg>`, compareWidth, height, compareWidth, height, body)
}

func compareLegend(b *strings.Builder, y float64, names, colors []string) float64 {
	x := 0.0
	for i, legendName := range names {
		chartRect(b, x, y-13, 16, 16, colors[i], legendName)
		chartText(b, x+22, y, "t", "start", legendName)
		x += 44 + float64(len(legendName))*9
	}
	return y + 14
}

var compareModelColors = []string{"var(--series-1)", "var(--series-2)", "var(--series-3)", "var(--series-4)"}

func compareAgentLabel(run compareRun, agent string) string {
	return run.model + " / " + agent
}

// compareModelName is the model without its vendor prefix, short enough for
// a bar label.
func compareModelName(run compareRun) string {
	return strings.TrimPrefix(run.model, "claude-")
}

// comparePassRate is the tasks solved per model and agent in each group of
// groups, "all" or a tier or category, as N of M bars.
func comparePassRate(runs []compareRun, anchorIdentifier, title string, groups []string) chartSection {
	var pgs []passGroup
	for _, g := range groups {
		pg := passGroup{label: g}
		for _, run := range runs {
			tasks := run.tasks()
			for _, agent := range agents {
				bar := passBar{label: compareModelName(run) + " / " + agent, agent: agent}
				for _, t := range tasks {
					if t.agent == agent && (g == "all" || g == t.tier || g == t.category) {
						bar.total++
						if t.solved {
							bar.solved++
						}
					}
				}
				if bar.total > 0 {
					pg.bars = append(pg.bars, bar)
				}
			}
		}
		if len(pg.bars) > 0 {
			pgs = append(pgs, pg)
		}
	}
	note := fmt.Sprintf("Each bar is the M tasks of its group, one cell per task, on one scale for the whole chart: dark the N tasks solved, light the rest. A task counts as solved when %s of its runs solved it, judged by the task checks on the files the model left.", compareRunsPasses(runs))
	svg, height := passChartSVG(title, note, pgs)
	return chartSection{anchorIdentifier: anchorIdentifier, title: title, body: svg, height: height, png: anchorIdentifier}
}

// compareTaskGrid is the runs of every task per model and agent, split by
// category into parts that stay readable on a phone.
func compareTaskGrid(runs []compareRun) []chartSection {
	var columns []gridColumn
	for _, run := range runs {
		for _, agent := range agents {
			columns = append(columns, gridColumn{heading: compareModelName(run), agent: agent})
		}
	}
	type key struct{ agent, task string }
	outcomes := make([]map[key][]bool, len(runs))
	solved := make([]map[key]bool, len(runs))
	meta := map[string]compareTask{}
	for i, run := range runs {
		totals := run.recordTotals()
		sort.SliceStable(totals, func(a, b int) bool { return totals[a].repeat < totals[b].repeat })
		outcomes[i] = map[key][]bool{}
		for _, r := range totals {
			k := key{r.agent, r.task}
			outcomes[i][k] = append(outcomes[i][k], r.solved == "yes")
		}
		solved[i] = map[key]bool{}
		for _, t := range run.tasks() {
			solved[i][key{t.agent, t.task}] = t.solved
			meta[t.task] = t
		}
	}
	var names []string
	for taskName := range meta {
		names = append(names, taskName)
	}
	sort.Strings(names)
	var rows []gridRow
	for _, taskName := range names {
		r := gridRow{task: taskName, category: meta[taskName].category, tier: meta[taskName].tier}
		for i := range runs {
			for _, agent := range agents {
				k := key{agent, taskName}
				r.runs = append(r.runs, outcomes[i][k])
				r.solved = append(r.solved, solved[i][k])
			}
		}
		rows = append(rows, r)
	}
	note := fmt.Sprintf("One row per task, grouped by category, with its tier. Each square is one run of the task, filled when the run solved it and outlined when it failed. ✓ marks a task solved, when %s of its runs solved it.", compareRunsPasses(runs))
	pages := gridPages(rows, 16)
	var sections []chartSection
	for i, page := range pages {
		title := "Runs per task, model and agent"
		if len(pages) > 1 {
			title += fmt.Sprintf(", part %d of %d", i+1, len(pages))
		}
		svg, height := taskGridSVG(title, note, columns, page)
		anchorIdentifier := fmt.Sprintf("tasks-%d", i+1)
		sections = append(sections, chartSection{anchorIdentifier: anchorIdentifier, title: title, body: svg, height: height, png: anchorIdentifier})
	}
	return sections
}

func compareRunsPasses(runs []compareRun) string {
	seen := map[string]bool{}
	var parts []string
	for _, run := range runs {
		repeats := 0
		for _, row := range run.recordTotals() {
			if row.repeat > repeats {
				repeats = row.repeat
			}
		}
		s := fmt.Sprintf("%d of %d", run.passes, repeats)
		if !seen[s] {
			seen[s] = true
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, " or ")
}

// compareLatency is the median and 90th percentile time of a model round
// trip per model and agent, from the recording.
func compareLatency(runs []compareRun) chartSection {
	var b strings.Builder
	y := compareLegend(&b, 20, []string{"median", "90th percentile"}, []string{"var(--series-1)", "var(--series-4)"}) + 10
	type line struct {
		label       string
		p50, p90    float64
		roundsCount int
	}
	var lines []line
	maxValue := 0.001
	for _, run := range runs {
		for _, agent := range agents {
			var values []float64
			for _, r := range run.recordRounds() {
				if r.agent == agent {
					values = append(values, float64(r.networkTime)/1e6)
				}
			}
			if len(values) == 0 {
				continue
			}
			l := line{compareAgentLabel(run, agent), comparePercentile(values, 50), comparePercentile(values, 90), len(values)}
			maxValue = max(maxValue, l.p90)
			lines = append(lines, l)
		}
	}
	barWidth := float64(compareWidth - compareBarX - 110)
	for _, l := range lines {
		y += 30
		chartText(&b, 0, y+12, "t", "start", l.label)
		chartText(&b, 0, y+32, "m", "start", fmt.Sprintf("%d rounds", l.roundsCount))
		chartRect(&b, compareBarX, y-4, barWidth*l.p50/maxValue, 20, "var(--series-1)", fmt.Sprintf("median %.2f s", l.p50))
		chartText(&b, float64(compareBarX)+barWidth*l.p50/maxValue+8, y+12, "t", "start", fmt.Sprintf("%.2f s", l.p50))
		chartRect(&b, compareBarX, y+20, barWidth*l.p90/maxValue, 20, "var(--series-4)", fmt.Sprintf("90th percentile %.2f s", l.p90))
		chartText(&b, float64(compareBarX)+barWidth*l.p90/maxValue+8, y+36, "t", "start", fmt.Sprintf("%.2f s", l.p90))
		y += 34
	}
	height := int(y) + 30
	return chartSection{anchorIdentifier: "latency", title: "Model time per round",
		note: "The network time of each round in the recording: the port's request through backendstore post and the serve on 127.0.0.1 to the API and back, so it holds the start of that process and the loopback hops as well as the API round trip.",
		body: compareSVG(height, b.String()), height: height}
}

// compareTokens is the mean tokens per run of each task and model, prompt
// tokens with the cache counted (in) or output tokens (out).
func compareTokens(runs []compareRun, out bool) chartSection {
	var b strings.Builder
	var names, colors []string
	for i, run := range runs {
		names = append(names, run.model)
		colors = append(colors, compareModelColors[i])
	}
	y := compareLegend(&b, 20, names, colors) + 6
	tokenCount := func(r metricsRow) int {
		if out {
			return r.tokensOut
		}
		return r.tokensIn + r.tokensCacheWrite + r.tokensCacheRead
	}
	type key struct {
		run  int
		task string
	}
	sum, count := map[key]int{}, map[key]int{}
	taskSet := map[string]bool{}
	for i, run := range runs {
		for _, r := range run.recordTotals() {
			k := key{i, r.task}
			sum[k] += tokenCount(r)
			count[k]++
			taskSet[r.task] = true
		}
	}
	var tasks []string
	for t := range taskSet {
		tasks = append(tasks, t)
	}
	sort.Strings(tasks)
	mean := func(k key) float64 {
		if count[k] == 0 {
			return 0
		}
		return float64(sum[k]) / float64(count[k])
	}
	maxValue := 1.0
	for k := range sum {
		maxValue = max(maxValue, mean(k))
	}
	barWidth := float64(compareWidth - compareBarX - 90)
	for _, task := range tasks {
		y += 16
		chartText(&b, 0, y+16, "t", "start", task)
		for i := range runs {
			v := mean(key{i, task})
			chartRect(&b, compareBarX, y+float64(i)*16, barWidth*v/maxValue, 14, compareModelColors[i], fmt.Sprintf("%s %s %.0f", runs[i].model, task, v))
			chartText(&b, float64(compareBarX)+barWidth*v/maxValue+6, y+float64(i)*16+13, "s", "start", compareTokenCount(v))
		}
		y += float64(len(runs)) * 16
	}
	height := int(y) + 20
	if out {
		return chartSection{anchorIdentifier: "tokens-out", title: "Output tokens per task",
			note: "The mean output_tokens per run of a task, over both agents and every run, from the usage field of each reply.",
			body: compareSVG(height, b.String()), height: height}
	}
	return chartSection{anchorIdentifier: "tokens-in", title: "Prompt tokens per task",
		note: "The mean prompt tokens per run of a task, over both agents and every run: input_tokens plus cache_creation_input_tokens plus cache_read_input_tokens from the usage field of each reply.",
		body: compareSVG(height, b.String()), height: height}
}

func compareTokenCount(v float64) string {
	if v >= 10000 {
		return strconv.FormatFloat(v/1000, 'f', 0, 64) + "k"
	}
	if v >= 1000 {
		return strconv.FormatFloat(v/1000, 'f', 1, 64) + "k"
	}
	return strconv.FormatFloat(v, 'f', 0, 64)
}

// compareCost is the cost in dollars per model and agent.
func compareCost(runs []compareRun) chartSection {
	var b strings.Builder
	type line struct {
		label string
		color string
		cost  float64
	}
	var lines []line
	maxValue := 1e-9
	for i, run := range runs {
		for _, agent := range agents {
			cost := 0.0
			for _, r := range run.recordRounds() {
				if r.agent == agent {
					cost += compareRoundCostUSD(r)
				}
			}
			lines = append(lines, line{compareAgentLabel(run, agent), compareModelColors[i], cost})
			maxValue = max(maxValue, cost)
		}
	}
	y := 10.0
	barWidth := float64(compareWidth - compareBarX - 100)
	for _, l := range lines {
		y += 44
		chartText(&b, 0, y, "t", "start", l.label)
		chartRect(&b, compareBarX, y-19, barWidth*l.cost/maxValue, 26, l.color, fmt.Sprintf("%s $%.4f", l.label, l.cost))
		chartText(&b, float64(compareBarX)+barWidth*l.cost/maxValue+8, y, "t", "start", fmt.Sprintf("$%.4f", l.cost))
	}
	height := int(y) + 24
	return chartSection{anchorIdentifier: "cost", title: "Cost per model and agent",
		note: "US dollars for every run of every task, from the tokens of each reply's usage at the list price per million tokens: input, output, cache writes at 125 percent and cache reads at 10 percent of input.",
		body: compareSVG(height, b.String()), height: height}
}

// compareHarness is the local work per round of each harness replaying the
// recorded traffic: encode, decode and other, with no network or model time.
func compareHarness(runs []compareRun) chartSection {
	var b strings.Builder
	parts := []chartTimePart{chartTimeParts[0], chartTimeParts[1], chartTimeParts[3]}
	var names, colors []string
	for _, p := range parts {
		names = append(names, p.partName)
		colors = append(colors, p.color)
	}
	y := compareLegend(&b, 20, names, colors) + 6
	type line struct {
		label  string
		values []float64
		rounds int
	}
	var groups [][]line
	var headings []string
	maxValue := 1e-9
	for _, run := range runs {
		for _, agent := range agents {
			var group []line
			for _, h := range harnessOrder {
				l := line{label: h, values: make([]float64, len(parts))}
				for _, r := range run.rows {
					if r.phase != "replay" || r.round == "total" || r.agent != agent || r.harness != h {
						continue
					}
					l.rounds++
					for i, p := range parts {
						l.values[i] += float64(p.partValue(r))
					}
				}
				if l.rounds == 0 {
					continue
				}
				total := 0.0
				for i := range l.values {
					l.values[i] /= float64(l.rounds) * 1000
					total += l.values[i]
				}
				maxValue = max(maxValue, total)
				group = append(group, l)
			}
			if len(group) > 0 {
				groups = append(groups, group)
				headings = append(headings, compareAgentLabel(run, agent))
			}
		}
	}
	barWidth := float64(compareWidth - compareBarX - 110)
	for g, group := range groups {
		y += 40
		chartText(&b, 0, y, "h", "start", headings[g])
		for _, l := range group {
			y += 32
			chartText(&b, 20, y, "t", "start", l.label)
			x := float64(compareBarX)
			total := 0.0
			for i, p := range parts {
				w := barWidth * l.values[i] / maxValue
				chartRect(&b, x, y-18, w, 24, p.color, fmt.Sprintf("%s %s %.3f ms per round over %d rounds", l.label, p.partName, l.values[i], l.rounds))
				x += w
				total += l.values[i]
			}
			chartText(&b, x+8, y, "t", "start", fmt.Sprintf("%.2f ms", total))
		}
	}
	height := int(y) + 24
	return chartSection{anchorIdentifier: "harness", title: "Local work per round in each harness",
		note: "Each harness replays the recorded model traffic. Mean milliseconds per round of encode (build the request), decode (parse the reply) and other (tools, files and agent logic). Network and model time are left out. cx-wasm reads a 1 ms clock.",
		body: compareSVG(height, b.String()), height: height}
}

// compareModelRuns writes NAME.compare.md and NAME.compare.html for the runs of
// -compare.
func compareModelRuns(c *config) error {
	if c.run == "" || strings.ContainsAny(c.run, "./") || len(c.compareRuns) < 1 {
		return errors.New("-run NAME without a dot or slash and -compare RUN,RUN are required")
	}
	if c.runs == "" {
		c.runs = c.runsFolderDefault(false, append([]string{c.run}, c.compareRuns...)...)
	}
	runs, err := compareRunsRead(c, c.compareRuns)
	if err != nil {
		return err
	}
	sections := []chartSection{
		comparePassRate(runs, "pass-rate-tier", "Tasks solved per model and agent, by tier", append([]string{"all"}, taskTiers...)),
		comparePassRate(runs, "pass-rate-category", "Tasks solved per model and agent, by category", taskCategories),
	}
	sections = append(sections, compareTaskGrid(runs)...)
	sections = append(sections, compareLatency(runs), compareTokens(runs, false), compareTokens(runs, true), compareCost(runs), compareHarness(runs))
	var page strings.Builder
	title := "Coding benchmark " + c.run
	fmt.Fprintf(&page, comparePageHead, html.EscapeString(title))
	fmt.Fprintf(&page, "<h1>%s</h1>\n<p class=\"lead\">The model runs %s side by side, from their metrics.tsv files. Every number is measured on real model replies. The scripted stub runs are a harness check with scripted answers and are not here.</p>\n<nav>", html.EscapeString(title), html.EscapeString(strings.Join(c.compareRuns, ", ")))
	for _, s := range sections {
		fmt.Fprintf(&page, `<a href="#%s">%s</a> `, s.anchorIdentifier, html.EscapeString(s.title))
	}
	page.WriteString("</nav>\n")
	for _, s := range sections {
		if s.png != "" {
			fmt.Fprintf(&page, "<section id=\"%s\">%s</section>\n", s.anchorIdentifier, s.body)
			continue
		}
		fmt.Fprintf(&page, "<section id=\"%s\"><h2>%s</h2><p>%s</p>%s</section>\n", s.anchorIdentifier, html.EscapeString(s.title), html.EscapeString(s.note), s.body)
	}
	page.WriteString(chartPageTail)
	htmlPath := filepath.Join(c.runs, c.run+".compare.html")
	if err := os.WriteFile(htmlPath, []byte(page.String()), 0o644); err != nil {
		return err
	}
	md := compareMarkdown(c.run, runs) + "\n## Charts\n\n"
	for _, s := range sections {
		if s.png == "" {
			continue
		}
		pngPath := filepath.Join(c.runs, c.run+".compare-"+s.png+".png")
		if err := figurePNGWrite(c.browser, s.body, s.height, pngPath); err != nil {
			return err
		}
		md += fmt.Sprintf("![%s](%s)\n\n", s.title, filepath.Base(pngPath))
	}
	mdPath := filepath.Join(c.runs, c.run+".compare.md")
	if err := os.WriteFile(mdPath, []byte(md), 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %s and %s\n", mdPath, htmlPath)
	for _, s := range sections {
		if s.png == "" {
			fmt.Printf("section %s %dx%d\n", s.anchorIdentifier, compareWidth+32, s.height+150)
		}
	}
	return nil
}

// compareMarkdown holds the numbers of the charts as tables.
func compareMarkdown(compareName string, runs []compareRun) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Coding benchmark %s\n\nThis file puts the model runs side by side. `codingbench -mode compare` writes it and [%s.compare.html](%s.compare.html) from the metrics.tsv of each run. Every number is measured on real model replies. The scripted stub run is a harness check with scripted answers and is kept out.\n\n", compareName, compareName, compareName)
	var categories []string
	for _, cat := range taskCategories {
		for _, run := range runs {
			if slices.ContainsFunc(run.tasks(), func(t compareTask) bool { return t.category == cat }) {
				categories = append(categories, cat)
				break
			}
		}
	}
	b.WriteString("## Tasks solved\n\n| Model | Agent | Run | All | easy | medium | hard |")
	for _, cat := range categories {
		b.WriteString(" " + cat + " |")
	}
	b.WriteString("\n|---|---|---|---|---|---|---|" + strings.Repeat("---|", len(categories)) + "\n")
	for _, run := range runs {
		tasks := run.tasks()
		for _, agent := range agents {
			count := func(f func(compareTask) bool) string {
				solved, total := 0, 0
				for _, t := range tasks {
					if t.agent == agent && f(t) {
						total++
						if t.solved {
							solved++
						}
					}
				}
				return fmt.Sprintf("%d of %d", solved, total)
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s |", run.model, agent, run.runName, count(func(compareTask) bool { return true }))
			for _, tier := range taskTiers {
				fmt.Fprintf(&b, " %s |", count(func(t compareTask) bool { return t.tier == tier }))
			}
			for _, cat := range categories {
				fmt.Fprintf(&b, " %s |", count(func(t compareTask) bool { return t.category == cat }))
			}
			b.WriteString("\n")
		}
	}
	fmt.Fprintf(&b, "\nA task counts as solved when %s of its runs solved it.\n\n", compareRunsPasses(runs))
	b.WriteString("## Model rounds, tokens and cost\n\nRound time is the network time of a round in the recording, the request through `backendstore post` and the local serve to the API and back. Cost is the usage of each reply at the list price.\n\n")
	b.WriteString("| Model | Agent | Runs | Rounds | Median round s | 90th percentile round s | Input tokens | Cache write tokens | Cache read tokens | Output tokens | Cost USD |\n|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, run := range runs {
		for _, agent := range agents {
			var values []float64
			var sum metricsRow
			cost := 0.0
			for _, r := range run.recordRounds() {
				if r.agent != agent {
					continue
				}
				values = append(values, float64(r.networkTime)/1e6)
				sum.tokensIn += r.tokensIn
				sum.tokensCacheWrite += r.tokensCacheWrite
				sum.tokensCacheRead += r.tokensCacheRead
				sum.tokensOut += r.tokensOut
				cost += compareRoundCostUSD(r)
			}
			runCount := 0
			for _, r := range run.recordTotals() {
				if r.agent == agent {
					runCount++
				}
			}
			fmt.Fprintf(&b, "| %s | %s | %d | %d | %.2f | %.2f | %d | %d | %d | %d | %.4f |\n", run.model, agent, runCount, len(values),
				comparePercentile(values, 50), comparePercentile(values, 90), sum.tokensIn, sum.tokensCacheWrite, sum.tokensCacheRead, sum.tokensOut, cost)
		}
	}
	b.WriteString("\n## Local work per round in each harness\n\nEach harness replays the recorded traffic. Mean milliseconds per round, network and model time left out.\n\n")
	b.WriteString("| Model | Agent | Harness | Rounds | Encode ms | Decode ms | Other ms |\n|---|---|---|---|---|---|---|\n")
	for _, run := range runs {
		for _, agent := range agents {
			for _, h := range harnessOrder {
				var sum metricsRow
				rounds := 0
				for _, r := range run.rows {
					if r.phase == "replay" && r.round != "total" && r.agent == agent && r.harness == h {
						rounds++
						sum.encode += r.encode
						sum.decode += r.decode
						sum.other += r.other
					}
				}
				if rounds == 0 {
					continue
				}
				per := func(us int64) string { return strconv.FormatFloat(float64(us)/1000/float64(rounds), 'f', 3, 64) }
				fmt.Fprintf(&b, "| %s | %s | %s | %d | %s | %s | %s |\n", run.model, agent, h, rounds, per(sum.encode), per(sum.decode), per(sum.other))
			}
		}
	}
	return b.String()
}

const comparePageHead = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>%s</title>
<style>
:root { color-scheme: light; --surface: #fcfcfb; --text: #0b0b0b; --muted: #52514e; --grid: #e4e3df; --on-bar: #ffffff;
  --series-1: #2a78d6; --series-2: #eb6834; --series-3: #1baf7a; --series-4: #eda100; }
@media (prefers-color-scheme: dark) { :root:not([data-theme="light"]) { color-scheme: dark; --surface: #1a1a19; --text: #f0efec; --muted: #c3c2b7; --grid: #33332f;
  --series-1: #3987e5; --series-2: #d95926; --series-3: #199e70; --series-4: #c98500; } }
:root[data-theme="dark"] { color-scheme: dark; --surface: #1a1a19; --text: #f0efec; --muted: #c3c2b7; --grid: #33332f;
  --series-1: #3987e5; --series-2: #d95926; --series-3: #199e70; --series-4: #c98500; }
body { margin: 0; padding: 16px; background: var(--surface); color: var(--text); font: 17px/1.45 system-ui, sans-serif; }
h1 { font-size: 26px; margin: 0 0 6px; } h2 { font-size: 24px; margin: 0 0 6px; }
p { color: var(--muted); margin: 0 0 12px; max-width: 1068px; } nav a { color: var(--series-1); margin-right: 14px; }
section { margin: 28px 0; overflow-x: auto; }
svg text { font: 17px system-ui, sans-serif; } svg .t { fill: var(--text); } svg .m { fill: var(--muted); font-size: 15px; }
svg .s { fill: var(--text); font-size: 14px; } svg .h { fill: var(--text); font-weight: 600; font-size: 18px; }
svg .w { fill: var(--on-bar); font-weight: 600; font-size: 16px; }
body.solo h1, body.solo .lead, body.solo nav { display: none; } body.solo section { display: none; margin: 0; } body.solo section.shown { display: block; }
</style></head><body>
`
