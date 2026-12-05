package main

// codingbench -mode agents -run NAME compares the agents of one recorded
// run, which all used the same model: tasks solved per category and tier,
// model rounds, tokens from the usage of the replies, time and cost. It
// reads NAME.metrics.tsv and NAME.run.txt, and writes NAME.agents.md and one
// PNG chart per measure, NAME.agents-MEASURE.png, drawn as SVG here and
// rendered by the headless browser of -browser.

import (
	"errors"
	"fmt"
	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
	"html"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// agentRun is one recorded run of an agent on a task.
type agentRun struct {
	task                                   task
	solved                                 bool
	rounds, calls                          int
	tokensIn, tokensOut, cacheRead, cacheW int
	wallSeconds, costUSD                   float64
}

func compareAgents(c *config) error {
	if c.run == "" || strings.ContainsAny(c.run, "./") {
		return errors.New("-run NAME without a dot or slash is required")
	}
	if c.runs == "" {
		c.runs = c.runsFolderDefault(false, c.run)
	}
	if err := c.runSettingsRead(); err != nil {
		return err
	}
	rows, err := metricsRead(filepath.Join(c.runs, c.run+".metrics.tsv"))
	if err != nil {
		return err
	}
	type runKey struct {
		agent, task string
		repeat      int
	}
	runs := map[runKey]*agentRun{}
	var keys []runKey
	model := ""
	for _, r := range rows {
		if r.phase != "record" {
			continue
		}
		k := runKey{r.agent, r.task, r.repeat}
		ar := runs[k]
		if ar == nil {
			ar = &agentRun{task: task{taskName: r.task, tier: r.tier, category: r.category}}
			runs[k] = ar
			keys = append(keys, k)
		}
		if r.round != "total" {
			ar.rounds++
			continue
		}
		if model != r.model {
			if err := modelbackend.PriceLoad(r.model, c.priceList); err != nil {
				return err
			}
		}
		model = r.model
		ar.solved = r.solved == "yes"
		ar.calls, ar.tokensIn, ar.tokensOut, ar.cacheRead, ar.cacheW = r.calls, r.tokensIn, r.tokensOut, r.tokensCacheRead, r.tokensCacheWrite
		ar.wallSeconds = float64(r.wall) / 1e6
		round := tapeRound{usage: true, model: r.model, tokensIn: r.tokensIn, tokensOut: r.tokensOut, tokensCacheRead: r.tokensCacheRead, tokensCacheWrite: r.tokensCacheWrite}
		if r.tokens == "reply" {
			ar.costUSD, _ = tapeCostUSD([]tapeRound{round}, r.model)
		}
	}
	agents := []string{}
	for _, a := range c.agents {
		if a != "" {
			agents = append(agents, a)
		}
	}
	if err := agentsHaveColors(agents); err != nil {
		return err
	}
	byAgent := map[string][]*agentRun{}
	tasksOf := map[string]map[string]bool{}
	for _, k := range keys {
		byAgent[k.agent] = append(byAgent[k.agent], runs[k])
		if tasksOf[k.agent] == nil {
			tasksOf[k.agent] = map[string]bool{}
		}
		tasksOf[k.agent][k.task] = true
	}
	sort.SliceStable(keys, func(i, j int) bool { return keys[i].repeat < keys[j].repeat })
	runsOf := map[string]map[string][]bool{}
	for _, k := range keys {
		if runsOf[k.agent] == nil {
			runsOf[k.agent] = map[string][]bool{}
		}
		runsOf[k.agent][k.task] = append(runsOf[k.agent][k.task], runs[k].solved)
	}
	// Only tasks every agent ran are compared, so a cost stop or a skip
	// leaves no agent with an easier set.
	common := map[string]task{}
	for _, k := range keys {
		all := true
		for _, a := range agents {
			all = all && tasksOf[a][k.task]
		}
		if all {
			common[k.task] = runs[k].task
		}
	}
	if len(common) == 0 {
		return fmt.Errorf("%s: no task was recorded for every agent of %s", c.run, strings.Join(agents, ", "))
	}
	for _, a := range agents {
		kept := byAgent[a][:0]
		for _, ar := range byAgent[a] {
			if _, found := common[ar.task.taskName]; found {
				kept = append(kept, ar)
			}
		}
		byAgent[a] = kept
	}
	groups := append(append([]string{"all"}, taskTiers...), taskCategories...)
	solved := func(agent, group string) (int, int) {
		passes := map[string]int{}
		for _, ar := range byAgent[agent] {
			if ar.solved {
				passes[ar.task.taskName]++
			}
		}
		k, n := 0, 0
		for taskName, t := range common {
			if group != "all" && group != t.tier && group != t.category {
				continue
			}
			n++
			if passes[taskName] >= c.passes {
				k++
			}
		}
		return k, n
	}

	var md strings.Builder
	fmt.Fprintf(&md, "# Agent harnesses on one model, run %s\n\n", c.run)
	measured := "All numbers are measured: tokens come from the usage of the replies on the tapes, time is the wall time of each run, and cost is priced from those tokens."
	if model == "scripted-stub" {
		model = "scripted-stub (harness check, scripted answers)"
		measured = "This is a harness check with scripted answers, not a model result. Its token counts are the stub's estimates, ceil(bytes / 4), and it costs nothing. Rounds and time are measured."
	}
	fmt.Fprintf(&md, "Model: %s. Every agent ran each of the %d tasks %d times, one-shot, and a task counts as solved when %d of its runs solved it. pi is the external CLI agent harness (pi --mode json -p), femtoclaw and mimiclaw are the CX ports run with ++task. %s\n\n",
		model, len(common), c.repeats, c.passes, measured)
	md.WriteString("## Tasks solved\n\n| Agent | " + strings.Join(groups, " | ") + " |\n|---|" + strings.Repeat("---|", len(groups)) + "\n")
	for _, a := range agents {
		var cells []string
		for _, g := range groups {
			k, n := solved(a, g)
			if n > 0 {
				cells = append(cells, fmt.Sprintf("%d of %d", k, n))
			} else {
				cells = append(cells, "-")
			}
		}
		fmt.Fprintf(&md, "| %s | %s |\n", a, strings.Join(cells, " | "))
	}
	md.WriteString("\n## Per run\n\nMeans over every run, medians and 90th percentiles in brackets. Input tokens are the uncached input.\n\n")
	md.WriteString("| Agent | Runs | Runs solved | Model rounds, mean (median) | Tool calls, mean | Input tokens, mean | Cache read, mean | Cache write, mean | Output tokens, mean | Wall time s, median (p90) | Cost, all runs |\n|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, a := range agents {
		rs := byAgent[a]
		mean := func(f func(*agentRun) float64) float64 {
			total := 0.0
			for _, ar := range rs {
				total += f(ar)
			}
			return total / float64(len(rs))
		}
		values := func(f func(*agentRun) float64) []float64 {
			var v []float64
			for _, ar := range rs {
				v = append(v, f(ar))
			}
			sort.Float64s(v)
			return v
		}
		solvedRuns, cost := 0, 0.0
		for _, ar := range rs {
			if ar.solved {
				solvedRuns++
			}
			cost += ar.costUSD
		}
		rounds := values(func(ar *agentRun) float64 { return float64(ar.rounds) })
		walls := values(func(ar *agentRun) float64 { return ar.wallSeconds })
		fmt.Fprintf(&md, "| %s | %d | %d | %.2f (%.0f) | %.2f | %.0f | %.0f | %.0f | %.0f | %.1f (%.1f) | $%.4f |\n", a, len(rs), solvedRuns,
			mean(func(ar *agentRun) float64 { return float64(ar.rounds) }), comparePercentile(rounds, 50),
			mean(func(ar *agentRun) float64 { return float64(ar.calls) }),
			mean(func(ar *agentRun) float64 { return float64(ar.tokensIn) }),
			mean(func(ar *agentRun) float64 { return float64(ar.cacheRead) }),
			mean(func(ar *agentRun) float64 { return float64(ar.cacheW) }),
			mean(func(ar *agentRun) float64 { return float64(ar.tokensOut) }),
			comparePercentile(walls, 50), comparePercentile(walls, 90), cost)
	}

	categoryGroups := append([]string{"all"}, taskCategories...)
	type figure struct {
		file, title, svg string
		height           int
	}
	var figures []figure
	passNote := fmt.Sprintf("Each bar is the M tasks of its group, one cell per task, on one scale for the whole chart: dark the N tasks solved, light the rest. A task counts as solved when %d of its %d runs solved it.", c.passes, c.repeats)
	passChart := func(title, file string, gs []string) {
		var groups []passGroup
		for _, g := range gs {
			pg := passGroup{label: g}
			for _, a := range agents {
				if k, n := solved(a, g); n > 0 {
					pg.bars = append(pg.bars, passBar{label: a, agent: a, solved: k, total: n})
				}
			}
			if len(pg.bars) == len(agents) {
				groups = append(groups, pg)
			}
		}
		svg, height := passChartSVG(title, passNote, groups)
		figures = append(figures, figure{file, title, svg, height})
	}
	passChart("Tasks solved by tier, "+model, "pass-rate-tier", append([]string{"all"}, taskTiers...))
	passChart("Tasks solved by category, "+model, "pass-rate-category", taskCategories)

	var names []string
	for taskName := range common {
		names = append(names, taskName)
	}
	sort.Strings(names)
	var gridRows []gridRow
	for _, taskName := range names {
		r := gridRow{task: taskName, category: common[taskName].category, tier: common[taskName].tier}
		for _, a := range agents {
			outcomes := runsOf[a][taskName]
			k := 0
			for _, ok := range outcomes {
				if ok {
					k++
				}
			}
			r.runs = append(r.runs, outcomes)
			r.solved = append(r.solved, k >= c.passes)
		}
		gridRows = append(gridRows, r)
	}
	var columns []gridColumn
	for _, a := range agents {
		columns = append(columns, gridColumn{agent: a})
	}
	gridNote := fmt.Sprintf("One row per task, grouped by category, with its tier. Each square is one run of the task, filled when the run solved it and outlined when it failed. ✓ marks a task solved, when %d of its %d runs solved it.", c.passes, c.repeats)
	pages := gridPages(gridRows, 16)
	for i, page := range pages {
		title := "Runs per task, " + model
		if len(pages) > 1 {
			title += fmt.Sprintf(", part %d of %d", i+1, len(pages))
		}
		svg, height := taskGridSVG(title, gridNote, columns, page)
		figures = append(figures, figure{fmt.Sprintf("tasks-%d", i+1), title, svg, height})
	}

	perCategory := func(title, file, unit string, f func([]*agentRun) float64, format string) {
		ch := agentChart{title: title, file: file, unit: unit}
		for _, g := range categoryGroups {
			cg := agentChartGroup{label: g}
			for _, a := range agents {
				var in []*agentRun
				for _, ar := range byAgent[a] {
					if g == "all" || ar.task.category == g {
						in = append(in, ar)
					}
				}
				if len(in) == 0 {
					continue
				}
				v := f(in)
				cg.values = append(cg.values, v)
				cg.labels = append(cg.labels, fmt.Sprintf(format, v))
			}
			if len(cg.values) == len(agents) {
				ch.groups = append(ch.groups, cg)
			}
		}
		svg, height := ch.svg(agents)
		figures = append(figures, figure{file, title, svg, height})
	}
	meanOf := func(f func(*agentRun) float64) func([]*agentRun) float64 {
		return func(rs []*agentRun) float64 {
			total := 0.0
			for _, ar := range rs {
				total += f(ar)
			}
			return total / float64(len(rs))
		}
	}
	medianWall := func(rs []*agentRun) float64 {
		var v []float64
		for _, ar := range rs {
			v = append(v, ar.wallSeconds)
		}
		sort.Float64s(v)
		return comparePercentile(v, 50)
	}
	perCategory("Model rounds per run, mean, "+model, "rounds", "", meanOf(func(ar *agentRun) float64 { return float64(ar.rounds) }), "%.1f")
	perCategory("Tokens per run, mean, "+model, "tokens", "", meanOf(func(ar *agentRun) float64 {
		return float64(ar.tokensIn + ar.tokensOut + ar.cacheRead + ar.cacheW)
	}), "%.0f")
	perCategory("Wall time per run, median, "+model, "time", "s", medianWall, "%.1f")

	md.WriteString("\n## Charts\n\n")
	for _, f := range figures {
		pngPath := filepath.Join(c.runs, c.run+".agents-"+f.file+".png")
		if err := figurePNGWrite(c.browser, f.svg, f.height, pngPath); err != nil {
			return err
		}
		fmt.Fprintf(&md, "![%s](%s)\n\n", f.title, filepath.Base(pngPath))
	}
	return os.WriteFile(filepath.Join(c.runs, c.run+".agents.md"), []byte(md.String()), 0o644)
}

type agentChartGroup struct {
	label  string
	values []float64
	labels []string
}

// agentChart is a horizontal grouped bar chart, one group per category and
// one bar per agent, each bar labeled with its value.
type agentChart struct {
	title, file, unit string
	maximum           float64
	groups            []agentChartGroup
}

func (ch agentChart) svg(agents []string) (string, int) {
	const width, labelWidth, valueWidth, barHeight, barGap, groupGap, top = 1100, 210, 110, 22, 2, 18, 104
	maximum := ch.maximum
	for _, g := range ch.groups {
		for _, v := range g.values {
			maximum = max(maximum, v)
		}
	}
	if maximum == 0 {
		maximum = 1
	}
	groupHeight := len(agents)*(barHeight+barGap) - barGap
	height := top + len(ch.groups)*(groupHeight+groupGap) + 20
	plot := float64(width - labelWidth - valueWidth - 20)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" font-family="DejaVu Sans, sans-serif">`, width, height, width, height)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#fcfcfb"/>`, width, height)
	fmt.Fprintf(&b, `<text x="20" y="38" font-size="24" font-weight="bold" fill="#0b0b0b">%s</text>`, html.EscapeString(ch.title))
	x := 20.0
	for _, a := range agents {
		fmt.Fprintf(&b, `<rect x="%.0f" y="58" width="18" height="18" rx="3" fill="%s"/><text x="%.0f" y="73" font-size="18" fill="#52514e">%s</text>`, x, chartShadeOf(a).solved, x+26, html.EscapeString(a))
		x += 26 + float64(len(a))*11 + 34
	}
	y := top
	for _, g := range ch.groups {
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-size="18" fill="#0b0b0b" text-anchor="end">%s</text>`, labelWidth-12, y+groupHeight/2+6, html.EscapeString(g.label))
		for i, v := range g.values {
			by := y + i*(barHeight+barGap)
			w := plot * v / maximum
			if v > 0 && w < 4 {
				w = 4
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%.1f" height="%d" rx="4" fill="%s"/>`, labelWidth, by, w, barHeight, chartShadeOf(agents[i]).solved)
			fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-size="16" fill="#52514e">%s</text>`, float64(labelWidth)+w+8, by+barHeight-5, html.EscapeString(g.labels[i]+ch.unitSuffix()))
		}
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#d6d5d0" stroke-width="1"/>`, labelWidth, y-4, labelWidth, y+groupHeight+4)
		y += groupHeight + groupGap
	}
	b.WriteString("</svg>\n")
	return b.String(), height
}

func (ch agentChart) unitSuffix() string {
	if ch.unit == "s" {
		return " s"
	}
	return ""
}

// agentsHaveColors checks that every agent of a comparison has a color.
func agentsHaveColors(agents []string) error {
	for _, a := range agents {
		if _, found := chartShades[a]; !found {
			return fmt.Errorf("agent %s has no chart color", a)
		}
	}
	if len(agents) > len(chartShades) || slices.Contains(agents, "") {
		return errors.New("the agents of the run cannot be charted")
	}
	return nil
}
