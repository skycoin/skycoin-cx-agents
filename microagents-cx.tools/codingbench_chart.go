package main

// The charts of a coding benchmark run, one HTML page of inline SVG
// sections that codingbench -mode report writes to NAME.chart.html. A
// section alone is shown when the page is opened with #ID, which is how
// each section is rendered to its own PNG.

import (
	"errors"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const (
	chartWidth      = 1400
	chartLabelWidth = 250
	chartRowHeight  = 16
)

// chartSection is one section of the page and the height it needs.
type chartSection struct {
	anchorIdentifier, title, note, body string
	height                              int
	// png names the PNG of a figure, a body that holds its own title and note.
	png string
}

// chartTimePart is one part of a stacked time bar.
type chartTimePart struct {
	partName, color string
	partValue       func(metricsRow) int64
}

var chartTimeParts = []chartTimePart{
	{"encode", "var(--series-1)", func(r metricsRow) int64 { return r.encode }},
	{"decode", "var(--series-2)", func(r metricsRow) int64 { return r.decode }},
	{"network", "var(--series-3)", func(r metricsRow) int64 { return r.networkTime }},
	{"other", "var(--series-4)", func(r metricsRow) int64 { return r.other }},
}

var chartHarnessColors = map[string]string{
	harnessCReference: "var(--series-1)",
	harnessCXOldLoop:  "var(--series-2)",
	harnessCXWasm:     "var(--series-3)",
	harnessPiCLI:      "var(--series-4)",
}

var chartAgentColors = map[string]string{"femtoclaw": "var(--series-1)", "mimiclaw": "var(--series-2)"}

// chartMetric is one metric of the per agent and agent against agent charts.
type chartMetric struct {
	metricName, unit string
	time             bool
	metricValue      func(metricsRow) float64
}

func chartMetrics(rows []metricsRow) []chartMetric {
	in, out := tokenHeader(rows, "tokens in"), tokenHeader(rows, "tokens out")
	return []chartMetric{
		{"turns", "", false, func(r metricsRow) float64 { return float64(r.turns) }},
		{in, "", false, func(r metricsRow) float64 { return float64(r.tokensIn) }},
		{out, "", false, func(r metricsRow) float64 { return float64(r.tokensOut) }},
		{"tool calls", "", false, func(r metricsRow) float64 { return float64(r.calls) }},
		{"bytes sent", "", false, func(r metricsRow) float64 { return float64(r.sent) }},
		{"bytes received", "", false, func(r metricsRow) float64 { return float64(r.received) }},
		{"encode", "ms", true, func(r metricsRow) float64 { return float64(r.encode) / 1000 }},
		{"decode", "ms", true, func(r metricsRow) float64 { return float64(r.decode) / 1000 }},
		{"network", "ms", true, func(r metricsRow) float64 { return float64(r.networkTime) / 1000 }},
		{"other", "ms", true, func(r metricsRow) float64 { return float64(r.other) / 1000 }},
	}
}

func chartNumber(v float64, unit string) string {
	if unit == "ms" {
		return strconv.FormatFloat(v, 'f', 3, 64) + " ms"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func chartRect(b *strings.Builder, x, y, w, h float64, color, title string) {
	if w < 1 {
		w = 1
	}
	fmt.Fprintf(b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="1.5" fill="%s"><title>%s</title></rect>`, x, y, w, h, color, html.EscapeString(title))
}

func chartText(b *strings.Builder, x, y float64, class, anchor, text string) {
	fmt.Fprintf(b, `<text x="%.1f" y="%.1f" class="%s" text-anchor="%s">%s</text>`, x, y, class, anchor, html.EscapeString(text))
}

// chartLegend writes the legend row at the top left of a chart and returns
// the y below it.
func chartLegend(b *strings.Builder, names, colors []string) float64 {
	x, y := 0.0, 16.0
	for i, legendName := range names {
		chartRect(b, x, y-9, 10, 10, colors[i], legendName)
		chartText(b, x+14, y, "t", "start", legendName)
		x += 24 + float64(len(legendName))*7
	}
	return y + 14
}

func chartSVG(height int, body string) string {
	return fmt.Sprintf(`<svg width="%d" height="%d" viewBox="0 0 %d %d" role="img">%s</svg>`, chartWidth, height, chartWidth, height, body)
}

// chartTasks lists the tasks of rows with their network tag, sorted.
func chartTasks(totals []metricsRow) (names []string, network map[string]string) {
	network = map[string]string{}
	for _, r := range totals {
		if _, found := network[r.task]; !found {
			names = append(names, r.task)
		}
		network[r.task] = r.network
	}
	sort.Strings(names)
	return names, network
}

// chartFind is the total row of a task, agent and harness label.
func chartFind(totals []metricsRow, task, agent, harness string) (metricsRow, bool) {
	for _, r := range totals {
		if r.task == task && r.agent == agent && harnessLabel(r) == harness {
			return r, true
		}
	}
	return metricsRow{}, false
}

// chartPassRate is the tasks solved per model, agent and harness, all tasks
// and per tier, as N of M bars.
func chartPassRate(totals []metricsRow, passes int) chartSection {
	rates := passRates(totals, passes)
	var groups []passGroup
	var models []string
	for _, p := range rates {
		if !slices.Contains(models, p.model) {
			models = append(models, p.model)
		}
	}
	for _, model := range models {
		for _, g := range append([]string{"all"}, taskTiers...) {
			pg := passGroup{label: model + ", " + g}
			for _, p := range rates {
				if p.model != model {
					continue
				}
				bar := passBar{label: p.agent + " / " + p.harness, agent: p.agent, solved: p.solved, total: p.total}
				if g != "all" {
					bar.solved, bar.total = p.tierSolved[g], p.tierTotal[g]
				}
				if bar.total > 0 {
					pg.bars = append(pg.bars, bar)
				}
			}
			if len(pg.bars) > 0 {
				groups = append(groups, pg)
			}
		}
	}
	title := "Tasks solved per model, agent and harness"
	if strings.Contains(strings.Join(models, ","), "scripted-stub") {
		title += " (harness check, scripted answers)"
	}
	note := fmt.Sprintf("Each bar is the M tasks of its group, one cell per task, on one scale for the whole chart: dark the N tasks solved, light the rest. A task counts as solved when %d of its runs solved it.", max(passes, 1))
	svg, height := passChartSVG(title, note, groups)
	return chartSection{anchorIdentifier: "pass-rate", title: title, body: svg, height: height, png: "pass-rate"}
}

// chartHarness compares the harnesses of one agent per task: the rounds and
// the stacked encode, decode, network and other time of each harness, with
// network and non-network tasks apart.
func chartHarness(rows, totals []metricsRow, agent string) chartSection {
	tasks, network := chartTasks(totals)
	labels := harnessLabels(totals)
	var maxTotal int64 = 1
	for _, r := range totals {
		if r.agent == agent && r.total > maxTotal {
			maxTotal = r.total
		}
	}
	barX, barWidth := float64(chartLabelWidth+200), float64(chartWidth-chartLabelWidth-200-110)
	var b strings.Builder
	names, colors := []string{}, []string{}
	for _, p := range chartTimeParts {
		names, colors = append(names, p.partName), append(colors, p.color)
	}
	y := chartLegend(&b, names, colors) + 10
	chartText(&b, chartLabelWidth+10, y, "m", "start", "harness")
	chartText(&b, chartLabelWidth+180, y, "m", "end", "rounds")
	chartText(&b, barX, y, "m", "start", "0 ms")
	chartText(&b, barX+barWidth, y, "m", "end", milliseconds(maxTotal)+" ms")
	for _, tag := range []string{"yes", "no"} {
		y += 30
		title := "Non-network tasks"
		if tag == "yes" {
			title = "Network tasks"
		}
		chartText(&b, 0, y, "h", "start", title)
		count := 0
		for _, task := range tasks {
			if network[task] != tag {
				continue
			}
			count++
			y += 8
			chartText(&b, 0, y+float64(chartRowHeight)-4, "t", "start", task)
			for _, label := range labels {
				r, found := chartFind(totals, task, agent, label)
				if !found {
					continue
				}
				y += chartRowHeight
				chartText(&b, chartLabelWidth+10, y-4, "m", "start", label)
				chartText(&b, chartLabelWidth+180, y-4, "t", "end", strconv.Itoa(roundCount(rows, r)))
				x := barX
				for _, p := range chartTimeParts {
					w := barWidth * float64(p.partValue(r)) / float64(maxTotal)
					if w > 0 {
						chartRect(&b, x, y-12, w, 10, p.color, fmt.Sprintf("%s %s %s: %s %s ms", task, label, agent, p.partName, milliseconds(p.partValue(r))))
						x += w + 1
					}
				}
				chartText(&b, x+6, y-4, "m", "start", milliseconds(r.total)+" ms")
			}
		}
		if count == 0 {
			y += 20
			chartText(&b, 0, y, "m", "start", "No task is tagged network "+tag+".")
		}
	}
	height := int(y) + 20
	return chartSection{anchorIdentifier: "harness-" + agent, title: agent + ": rounds and time per task and harness",
		note:   "One bar per harness: encode, decode, network and other time stacked, on one scale for the whole chart. The C reference and the recording send each request over HTTP to a local server. The CX ports replay, so their network time is reading the reply from the tape. cx-wasm times have a resolution of 1 ms.",
		body:   chartSVG(height, b.String()),
		height: height}
}

// chartAgent is one agent's grid: the tasks down, a column per metric, and
// for the time metrics one bar per harness.
func chartAgent(rows, totals []metricsRow, agent string) chartSection {
	tasks, _ := chartTasks(totals)
	metrics := chartMetrics(rows)
	labels := []string{}
	for _, l := range harnessLabels(totals) {
		if chartHarnessColors[l] != "" {
			labels = append(labels, l)
		}
	}
	columnWidth := float64(chartWidth-chartLabelWidth) / float64(len(metrics))
	maxima := make([]float64, len(metrics))
	for i, m := range metrics {
		for _, r := range totals {
			if r.agent == agent && chartHarnessColors[harnessLabel(r)] != "" {
				maxima[i] = max(maxima[i], m.metricValue(chartWithTurns(rows, r)))
			}
		}
		if maxima[i] == 0 {
			maxima[i] = 1
		}
	}
	var b strings.Builder
	colors := []string{}
	for _, l := range labels {
		colors = append(colors, chartHarnessColors[l])
	}
	y := chartLegend(&b, labels, colors) + 14
	for i, m := range metrics {
		x := float64(chartLabelWidth) + float64(i)*columnWidth
		metricName, estimated, _ := strings.Cut(m.metricName, " (")
		chartText(&b, x, y, "m", "start", metricName)
		if estimated != "" {
			chartText(&b, x, y+13, "m", "start", "("+estimated)
		}
		chartText(&b, x, y+26, "m", "start", "max "+chartNumber(maxima[i], m.unit))
	}
	y += 35
	rowHeight := 22.0
	for _, task := range tasks {
		chartText(&b, 0, y+14, "t", "start", task)
		reference, found := chartFind(totals, task, agent, harnessCReference)
		if !found && len(labels) > 0 {
			reference, _ = chartFind(totals, task, agent, labels[0])
		}
		reference = chartWithTurns(rows, reference)
		for i, m := range metrics {
			x := float64(chartLabelWidth) + float64(i)*columnWidth
			barMax := columnWidth - 52
			if m.time {
				for k, label := range labels {
					r, found := chartFind(totals, task, agent, label)
					if !found {
						continue
					}
					v := m.metricValue(r)
					chartRect(&b, x, y+3+float64(k)*6, (columnWidth-14)*v/maxima[i], 5, chartHarnessColors[label],
						fmt.Sprintf("%s %s %s: %s", task, label, m.metricName, chartNumber(v, m.unit)))
				}
				continue
			}
			v := m.metricValue(reference)
			chartRect(&b, x, y+6, barMax*v/maxima[i], 9, "var(--series-1)", fmt.Sprintf("%s %s: %s", task, m.metricName, chartNumber(v, m.unit)))
			chartText(&b, x+barMax*v/maxima[i]+4, y+14, "m", "start", chartNumber(v, ""))
		}
		y += rowHeight
	}
	height := int(y) + 20
	return chartSection{anchorIdentifier: "agent-" + agent, title: agent + ": metrics per task",
		note:   "Turns, tokens, tool calls and bytes come from the tape and are the same on every harness. The time columns have one bar per harness, each column on its own scale.",
		body:   chartSVG(height, b.String()),
		height: height}
}

// chartWithTurns sets the turns of a total row from its round rows.
func chartWithTurns(rows []metricsRow, r metricsRow) metricsRow {
	r.turns = roundCount(rows, r)
	return r
}

// chartAgentVersus puts the agents side by side on the same tasks, one small
// chart per metric. Times are those of the harness named by harness.
func chartAgentVersus(rows, totals []metricsRow, harness string) chartSection {
	tasks, _ := chartTasks(totals)
	metrics := chartMetrics(rows)
	const columns = 3
	panelWidth := float64(chartWidth-20*(columns-1)) / columns
	labelWidth := 230.0
	panelHeight := 40 + float64(len(tasks))*14
	var b strings.Builder
	y0 := chartLegend(&b, agents, []string{chartAgentColors[agents[0]], chartAgentColors[agents[1]]}) + 10
	for i, m := range metrics {
		px := float64(i%columns) * (panelWidth + 20)
		py := y0 + float64(i/columns)*(panelHeight+20)
		maximum := 0.0
		for _, r := range totals {
			if harnessLabel(r) == harness {
				maximum = max(maximum, m.metricValue(chartWithTurns(rows, r)))
			}
		}
		if maximum == 0 {
			maximum = 1
		}
		title := m.metricName
		if m.time {
			title += ", " + harness
		}
		chartText(&b, px, py+14, "h", "start", title)
		chartText(&b, px+panelWidth, py+14, "m", "end", "max "+chartNumber(maximum, m.unit))
		barWidth := panelWidth - labelWidth - 10
		for k, task := range tasks {
			ty := py + 30 + float64(k)*14
			chartText(&b, px, ty+9, "s", "start", task)
			for a, agent := range agents {
				r, found := chartFind(totals, task, agent, harness)
				if !found {
					continue
				}
				v := m.metricValue(chartWithTurns(rows, r))
				chartRect(&b, px+labelWidth, ty+float64(a)*6, barWidth*v/maximum, 5, chartAgentColors[agent],
					fmt.Sprintf("%s %s %s: %s", task, agent, m.metricName, chartNumber(v, m.unit)))
			}
		}
	}
	rowsOfPanels := (len(metrics) + columns - 1) / columns
	height := int(y0+float64(rowsOfPanels)*(panelHeight+20)) + 10
	return chartSection{anchorIdentifier: "agent-versus-agent", title: "femtoclaw against mimiclaw",
		note:   "The same tasks and metrics for both agents, one small chart per metric, each on its own scale. Times are those of the " + harness + " harness.",
		body:   chartSVG(height, b.String()),
		height: height}
}

// chartTokens shows the tokens per task of both agents, in and out apart.
func chartTokens(rows, totals []metricsRow) chartSection {
	tasks, network := chartTasks(totals)
	var b strings.Builder
	y := chartLegend(&b, agents, []string{chartAgentColors[agents[0]], chartAgentColors[agents[1]]}) + 10
	panelWidth := float64(chartWidth-chartLabelWidth-40) / 2
	headers := []string{tokenHeader(rows, "tokens in"), tokenHeader(rows, "tokens out")}
	tokenColumn := []func(metricsRow) int{func(r metricsRow) int { return r.tokensIn }, func(r metricsRow) int { return r.tokensOut }}
	maxima := []int{1, 1}
	for _, r := range totals {
		maxima[0], maxima[1] = max(maxima[0], r.tokensIn), max(maxima[1], r.tokensOut)
	}
	for p := range headers {
		x := float64(chartLabelWidth) + float64(p)*(panelWidth+40)
		chartText(&b, x, y, "m", "start", headers[p])
		chartText(&b, x+panelWidth, y, "m", "end", "max "+strconv.Itoa(maxima[p]))
	}
	for _, tag := range []string{"yes", "no"} {
		y += 26
		title := "Non-network tasks"
		if tag == "yes" {
			title = "Network tasks"
		}
		chartText(&b, 0, y, "h", "start", title)
		count := 0
		for _, task := range tasks {
			if network[task] != tag {
				continue
			}
			count++
			y += 16
			chartText(&b, 0, y, "t", "start", task)
			for p := range headers {
				x := float64(chartLabelWidth) + float64(p)*(panelWidth+40)
				for a, agent := range agents {
					r, found := chartFind(totals, task, agent, harnessCReference)
					if !found {
						continue
					}
					v := tokenColumn[p](r)
					chartRect(&b, x, y-10+float64(a)*6, (panelWidth-60)*float64(v)/float64(maxima[p]), 5, chartAgentColors[agent],
						fmt.Sprintf("%s %s %s: %d", task, agent, headers[p], v))
				}
			}
		}
		if count == 0 {
			y += 20
			chartText(&b, 0, y, "m", "start", "No task is tagged network "+tag+".")
		}
	}
	height := int(y) + 20
	return chartSection{anchorIdentifier: "tokens", title: "Tokens per task",
		note:   tokenNote(rows),
		body:   chartSVG(height, b.String()),
		height: height}
}

func tokenNote(rows []metricsRow) string {
	if tokensEstimated(rows) {
		return "Estimated, not real token counts: the scripted stub has no model and puts ceil(bytes / 4) of the request body and of the reply content in each reply's usage."
	}
	return "From the usage field of each model reply."
}

// chartPage is the HTML page with every section, and the sections.
func chartPage(run string, rows []metricsRow, passes int) (string, []chartSection) {
	allTotals := totalRows(rows)
	rows = chartFirstRuns(rows)
	totals := totalRows(rows)
	timeHarness := harnessCXOldLoop
	if len(harnessLabels(totals)) > 0 && !strings.Contains(strings.Join(harnessLabels(totals), ","), harnessCXOldLoop) {
		timeHarness = harnessLabels(totals)[0]
	}
	sections := []chartSection{chartPassRate(allTotals, passes)}
	for _, agent := range agents {
		sections = append(sections, chartHarness(rows, totals, agent))
	}
	sections = append(sections, chartTokens(rows, totals))
	for _, agent := range agents {
		sections = append(sections, chartAgent(rows, totals, agent))
	}
	sections = append(sections, chartAgentVersus(rows, totals, timeHarness))
	var b strings.Builder
	fmt.Fprintf(&b, chartPageHead, html.EscapeString(run))
	fmt.Fprintf(&b, "<h1>Coding benchmark %s</h1>\n<p class=\"lead\">Per task, agent and harness, from %s.metrics.tsv. Hover a bar for its value.</p>\n<nav>", html.EscapeString(run), html.EscapeString(run))
	for _, s := range sections {
		fmt.Fprintf(&b, `<a href="#%s">%s</a> `, s.anchorIdentifier, html.EscapeString(s.title))
	}
	b.WriteString("</nav>\n")
	for i, s := range sections {
		if s.png != "" {
			fmt.Fprintf(&b, "<section id=\"%s\">%s</section>\n", s.anchorIdentifier, s.body)
			sections[i].height = s.height + 32
			continue
		}
		fmt.Fprintf(&b, "<section id=\"%s\"><h2>%s</h2><p>%s</p>%s</section>\n", s.anchorIdentifier, html.EscapeString(s.title), html.EscapeString(s.note), s.body)
		sections[i].height = s.height + 110
	}
	b.WriteString(chartPageTail)
	return b.String(), sections
}

const chartPageHead = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Coding benchmark %s</title>
<style>
:root { color-scheme: light; --surface: #fcfcfb; --text: #0b0b0b; --muted: #52514e; --grid: #e4e3df;
  --series-1: #2a78d6; --series-2: #eb6834; --series-3: #1baf7a; --series-4: #eda100; }
@media (prefers-color-scheme: dark) { :root:not([data-theme="light"]) { color-scheme: dark; --surface: #1a1a19; --text: #f0efec; --muted: #c3c2b7; --grid: #33332f;
  --series-1: #3987e5; --series-2: #d95926; --series-3: #199e70; --series-4: #c98500; } }
:root[data-theme="dark"] { color-scheme: dark; --surface: #1a1a19; --text: #f0efec; --muted: #c3c2b7; --grid: #33332f;
  --series-1: #3987e5; --series-2: #d95926; --series-3: #199e70; --series-4: #c98500; }
body { margin: 0; padding: 16px 24px; background: var(--surface); color: var(--text); font: 14px/1.4 system-ui, sans-serif; }
h1 { font-size: 22px; margin: 0 0 4px; } h2 { font-size: 18px; margin: 0 0 4px; }
p { color: var(--muted); margin: 0 0 10px; max-width: 1100px; } nav a { color: var(--series-1); margin-right: 12px; }
section { margin: 28px 0; overflow-x: auto; }
svg text { font: 12px system-ui, sans-serif; } svg .t { fill: var(--text); } svg .m { fill: var(--muted); }
svg .s { fill: var(--text); font-size: 10px; } svg .h { fill: var(--text); font-weight: 600; font-size: 13px; }
body.solo h1, body.solo .lead, body.solo nav { display: none; } body.solo section { display: none; margin: 0; } body.solo section.shown { display: block; }
</style></head><body>
`

const chartPageTail = `<script>
const id = location.hash.slice(1);
const shown = id && document.getElementById(id);
if (shown) { document.body.classList.add("solo"); shown.classList.add("shown"); }
</script>
</body></html>
`

// chartFirstRuns keeps the rows of the first run of each task. The charts
// per task show that run, and the pass rate counts every run.
func chartFirstRuns(rows []metricsRow) []metricsRow {
	var out []metricsRow
	for _, r := range rows {
		if r.repeat <= 1 {
			out = append(out, r)
		}
	}
	return out
}

// chartShade is the solved and not solved shade of one agent's hue.
type chartShade struct{ solved, unsolved string }

// chartShades are slots 1 to 3 of the dataviz palette with a light step of
// the same hue. Each pair passes its validator's CVD and normal vision checks
// (OKLab deltaE 17.9 or more). The light steps are under 2:1 on the surface,
// so each bar is outlined in its dark shade and split at N by a surface gap.
// The cx-agent pair was added without the validator.
var chartShades = map[string]chartShade{
	"femtoclaw":  {"#2a78d6", "#86b6ef"},
	"mimiclaw":   {"#eb6834", "#f8bfa3"},
	agentPi:      {"#1baf7a", "#a6e1c8"},
	agentCxAgent: {"#7b5cd6", "#c9bdf2"},
}

func chartShadeOf(agent string) chartShade {
	if s, found := chartShades[agent]; found {
		return s
	}
	return chartShade{"#52514e", "#c3c2b7"}
}

// A figure is a chart drawn as one SVG with its own surface, title and note,
// 1100 pixels wide, which figurePNGWrite turns into a PNG of the same size.
const (
	figureWidth   = 1100
	figureSurface = "#fcfcfb"
	figureInk     = "#0b0b0b"
	figureMuted   = "#52514e"
	figureStripe  = "#f2f1ee"
	figureMargin  = 40
)

func figureSVG(height int, body string) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" font-family="DejaVu Sans, sans-serif"><rect width="%d" height="%d" fill="%s"/>%s</svg>`,
		figureWidth, height, figureWidth, height, figureWidth, height, figureSurface, body)
}

func figureText(b *strings.Builder, x, y float64, fontSizePixelCount int, color, weight, text string) {
	fmt.Fprintf(b, `<text x="%.1f" y="%.1f" fill="%s" style="font: %s %dpx DejaVu Sans, sans-serif" text-anchor="start">%s</text>`, x, y, color, weight, fontSizePixelCount, html.EscapeString(text))
}

// figureWrap breaks text into lines of at most limit characters.
func figureWrap(text string, limit int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		if line != "" && len(line)+1+len(word) > limit {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

// figureHead draws the title and the note and returns the y below them.
func figureHead(b *strings.Builder, title, note string) float64 {
	y := 12.0
	for _, line := range figureWrap(title, 62) {
		y += 32
		figureText(b, figureMargin, y, 24, figureInk, "bold", line)
	}
	y += 6
	for _, line := range figureWrap(note, 116) {
		y += 24
		figureText(b, figureMargin, y, 16, figureMuted, "normal", line)
	}
	return y
}

// figureSwatch draws a legend square and its label and returns the x after.
func figureSwatch(b *strings.Builder, x, y float64, fill, stroke, label string) float64 {
	fmt.Fprintf(b, `<rect x="%.1f" y="%.1f" width="18" height="18" rx="3" fill="%s" stroke="%s" stroke-width="1.5"/>`, x, y-15, fill, stroke)
	figureText(b, x+26, y, 17, figureInk, "normal", label)
	return x + 26 + float64(len([]rune(label)))*10 + 30
}

// passBar is the tasks of one group that one agent solved, N of M.
type passBar struct {
	label, agent  string
	solved, total int
}

type passGroup struct {
	label string
	bars  []passBar
}

// passChartSVG draws every bar at the length of its M tasks, on one scale
// for the whole chart: the N solved in the agent's dark shade and the rest in
// its light shade, with a cell per task, labelled N of M and the percentage.
func passChartSVG(title, note string, groups []passGroup) (string, int) {
	const barHeight, rowHeight = 24.0, 36.0
	barX := 300.0
	for _, g := range groups {
		for _, bar := range g.bars {
			barX = max(barX, figureMargin+float64(len(bar.label))*10+20)
		}
	}
	var b strings.Builder
	y := figureHead(&b, title, note) + 40
	legend := chartShadeOf("")
	if len(groups) > 0 && len(groups[0].bars) > 0 {
		legend = chartShadeOf(groups[0].bars[0].agent)
	}
	x := figureSwatch(&b, figureMargin, y, legend.solved, legend.solved, "solved")
	figureSwatch(&b, x, y, legend.unsolved, legend.solved, "not solved")
	maxTotal := 1
	for _, g := range groups {
		for _, bar := range g.bars {
			maxTotal = max(maxTotal, bar.total)
		}
	}
	unit := (figureWidth - barX - 200) / float64(maxTotal)
	for _, g := range groups {
		y += 44
		figureText(&b, figureMargin, y, 19, figureInk, "bold", g.label)
		y += 10
		for _, bar := range g.bars {
			figureText(&b, figureMargin, y+barHeight-6, 17, figureInk, "normal", bar.label)
			end := passBarDraw(&b, barX, y, unit, barHeight, bar)
			percent := 0
			if bar.total > 0 {
				percent = int(100*float64(bar.solved)/float64(bar.total) + 0.5)
			}
			figureText(&b, end+12, y+barHeight-6, 17, figureInk, "normal", fmt.Sprintf("%d of %d · %d%%", bar.solved, bar.total, percent))
			y += rowHeight
		}
	}
	height := int(y) + 14
	return figureSVG(height, b.String()), height
}

func passBarDraw(b *strings.Builder, x, y, unit, height float64, bar passBar) float64 {
	shade := chartShadeOf(bar.agent)
	w := unit * float64(bar.total)
	split := x + unit*float64(bar.solved)
	fmt.Fprintf(b, `<g><title>%s</title>`, html.EscapeString(fmt.Sprintf("%s: %d of %d solved", bar.label, bar.solved, bar.total)))
	fmt.Fprintf(b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4" fill="%s"/>`, x, y, w, height, shade.unsolved)
	if bar.solved > 0 {
		fmt.Fprintf(b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4" fill="%s"/>`, x, y, split-x, height, shade.solved)
		if bar.solved < bar.total {
			fmt.Fprintf(b, `<rect x="%.1f" y="%.1f" width="5" height="%.1f" fill="%s"/>`, split-5, y, height, shade.solved)
		}
	}
	for k := 1; k < bar.total && unit >= 6; k++ {
		fmt.Fprintf(b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="1.5"/>`, x+unit*float64(k), y, x+unit*float64(k), y+height, figureSurface)
	}
	if bar.solved > 0 && bar.solved < bar.total {
		fmt.Fprintf(b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="4"/>`, split, y, split, y+height, figureSurface)
	}
	fmt.Fprintf(b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4" fill="none" stroke="%s" stroke-width="1.5"/></g>`, x+0.75, y+0.75, max(w-1.5, 1), height-1.5, shade.solved)
	return x + w
}

// gridColumn is one agent of the task grid, heading being the model when
// the grid compares models.
type gridColumn struct{ heading, agent string }

// gridRow is one task: per column the outcome of each run in repeat order,
// and whether the task counts as solved under the passes rule.
type gridRow struct {
	task, category, tier string
	runs                 [][]bool
	solved               []bool
}

// gridPages splits rows by category into pages of at most limit rows, a
// category never split, keeping the order of taskCategories.
func gridPages(rows []gridRow, limit int) [][]gridRow {
	var pages [][]gridRow
	var page []gridRow
	for _, category := range taskCategories {
		var in []gridRow
		for _, r := range rows {
			if r.category == category {
				in = append(in, r)
			}
		}
		if len(in) == 0 {
			continue
		}
		if len(page) > 0 && len(page)+len(in) > limit {
			pages = append(pages, page)
			page = nil
		}
		page = append(page, in...)
	}
	if len(page) > 0 {
		pages = append(pages, page)
	}
	return pages
}

// taskGridSVG draws a row per task, grouped by category with its tier, and a
// column per agent. Each run is a square, filled when it solved the task and
// outlined when it failed, and a mark says whether the task counts as solved.
func taskGridSVG(title, note string, columns []gridColumn, rows []gridRow) (string, int) {
	const tierX, gridX, rowHeight, square, gap = 420.0, 520.0, 34.0, 18.0, 6.0
	var b strings.Builder
	y := figureHead(&b, title, note) + 40
	x := figureSwatch(&b, figureMargin, y, figureMuted, figureMuted, "run solved")
	x = figureSwatch(&b, x, y, figureSurface, figureMuted, "run failed")
	figureText(&b, x, y, 19, figureInk, "bold", "✓")
	x += 50 + figureSwatchText(&b, x+22, y, "task solved")
	figureText(&b, x, y, 19, figureMuted, "bold", "✗")
	figureSwatchText(&b, x+22, y, "not solved")
	columnWidth := (figureWidth - gridX - 10) / float64(len(columns))
	y += 46
	if columns[0].heading != "" {
		y += 18
	}
	figureText(&b, tierX, y, 15, figureMuted, "normal", "tier")
	for i, c := range columns {
		cx := gridX + float64(i)*columnWidth
		if c.heading != "" {
			figureText(&b, cx, y-22, 15, figureMuted, "normal", c.heading)
		}
		figureText(&b, cx, y, 17, figureInk, "bold", c.agent)
	}
	category := ""
	stripe := false
	for _, r := range rows {
		if r.category != category {
			category = r.category
			count := 0
			for _, other := range rows {
				if other.category == category {
					count++
				}
			}
			y += 46
			figureText(&b, figureMargin, y, 19, figureInk, "bold", category)
			figureText(&b, figureMargin+float64(len(category))*12.5+14, y, 15, figureMuted, "normal", fmt.Sprintf("%d tasks", count))
			y += 10
			stripe = false
		}
		if stripe {
			fmt.Fprintf(&b, `<rect x="%d" y="%.1f" width="%d" height="%.1f" fill="%s"/>`, figureMargin-10, y, figureWidth-2*figureMargin+20, rowHeight, figureStripe)
		}
		stripe = !stripe
		base := y + rowHeight/2 + 6
		figureText(&b, figureMargin, base, 17, figureInk, "normal", strings.TrimPrefix(r.task, r.category+"-"))
		figureText(&b, tierX, base, 15, figureMuted, "normal", r.tier)
		for i, c := range columns {
			shade := chartShadeOf(c.agent)
			cx := gridX + float64(i)*columnWidth
			sy := y + (rowHeight-square)/2
			if i >= len(r.runs) || len(r.runs[i]) == 0 {
				figureText(&b, cx, base, 15, figureMuted, "normal", "not run")
				continue
			}
			solvedRuns := 0
			for k, ok := range r.runs[i] {
				fill := figureSurface
				if ok {
					fill = shade.solved
					solvedRuns++
				}
				fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="3" fill="%s" stroke="%s" stroke-width="2"><title>%s</title></rect>`,
					cx+1+float64(k)*(square+gap), sy, square, square, fill, shade.solved, html.EscapeString(fmt.Sprintf("%s %s run %d: %s", c.agent, r.task, k+1, map[bool]string{true: "solved", false: "failed"}[ok])))
			}
			mark, color := "✗", figureMuted
			if r.solved[i] {
				mark, color = "✓", figureInk
			}
			mx := cx + 1 + float64(len(r.runs[i]))*(square+gap) + 4
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="%s" style="font: bold 19px DejaVu Sans, sans-serif"><title>%s</title>%s</text>`, mx, base, color,
				html.EscapeString(fmt.Sprintf("%s %s: %d of %d runs solved", c.agent, r.task, solvedRuns, len(r.runs[i]))), mark)
		}
		y += rowHeight
	}
	height := int(y) + 24
	return figureSVG(height, b.String()), height
}

func figureSwatchText(b *strings.Builder, x, y float64, label string) float64 {
	figureText(b, x, y, 17, figureInk, "normal", label)
	return float64(len(label)) * 10
}

// figurePNGWrite renders svg to pngPath with a headless Chromium browser, the
// SVG alone on a page of the image's size.
func figurePNGWrite(browser, svg string, height int, pngPath string) error {
	dir, err := os.MkdirTemp("", "codingbench-figure-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	page := filepath.Join(dir, "figure.html")
	doc := `<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;background:` + figureSurface + `}svg{display:block}</style></head><body>` + svg + "</body></html>"
	if err := os.WriteFile(page, []byte(doc), 0o644); err != nil {
		return err
	}
	out, err := filepath.Abs(pngPath)
	if err != nil {
		return err
	}
	if err := os.Remove(out); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	cmd := exec.Command(browser, "--headless=new", "--disable-gpu", "--hide-scrollbars",
		"--screenshot="+out, fmt.Sprintf("--window-size=%d,%d", figureWidth, height), "file://"+page)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %v: %s", browser, err, output)
	}
	if _, err := os.Stat(out); err != nil {
		return fmt.Errorf("%s wrote no %s", browser, out)
	}
	return nil
}
