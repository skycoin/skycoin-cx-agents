package main

// codingbench -mode conditions -run NAME -compare RUN1,RUN2,... -labels L1|L2|...
// compares recorded runs of one model and the same agents that differ in
// one condition, such as the feedback the agents get. Each run is labeled
// with its condition. It writes NAME.conditions.md and one PNG per chart:
// tasks solved per tier and per category, a bar per condition counting each
// agent and task once, the runs per task with the conditions as columns,
// one grid per agent, and model rounds, tokens and wall time per condition.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

// conditionShades color the conditions, in the order of -labels.
var conditionShades = []chartShade{
	{"#52514e", "#c3c2b7"},
	{"#6d5bd0", "#cfc8f3"},
	{"#0f8a8a", "#a8dcdc"},
	{"#b7791f", "#f0d7a6"},
	{"#c0396b", "#f1bfd2"},
}

// conditionRun is one run of a condition, every task of every agent.
type conditionRun struct {
	label  string
	run    compareRun
	agents []string
	runs   map[string]map[string][]agentRun
}

func compareConditions(c *config, labelList string) error {
	if c.run == "" || strings.ContainsAny(c.run, "./") {
		return errors.New("-run NAME without a dot or slash is required")
	}
	labels := strings.Split(labelList, "|")
	if len(c.compareRuns) < 2 || len(labels) != len(c.compareRuns) || len(labels) > len(conditionShades) {
		return fmt.Errorf("-compare needs 2 to %d runs and -labels one label per run, separated by |", len(conditionShades))
	}
	if c.runs == "" {
		c.runs = c.runsFolderDefault(false, append([]string{c.run}, c.compareRuns...)...)
	}
	runs, err := compareRunsRead(c, c.compareRuns)
	if err != nil {
		return err
	}
	var conditions []conditionRun
	for i, r := range runs {
		rc := *c
		rc.run = r.runName
		if err := rc.runSettingsRead(); err != nil {
			return err
		}
		cr := conditionRun{label: labels[i], run: r, runs: map[string]map[string][]agentRun{}}
		for _, row := range r.recordTotals() {
			if cr.runs[row.agent] == nil {
				cr.runs[row.agent] = map[string][]agentRun{}
				cr.agents = append(cr.agents, row.agent)
			}
			ar := agentRun{task: task{taskName: row.task, tier: row.tier, category: row.category}, solved: row.solved == "yes",
				calls: row.calls, tokensIn: row.tokensIn, tokensOut: row.tokensOut, cacheRead: row.tokensCacheRead, cacheW: row.tokensCacheWrite,
				wallSeconds: float64(row.wall) / 1e6}
			if row.tokens == "reply" {
				ar.costUSD, _ = tapeCostUSD([]tapeRound{{usage: true, model: row.model, tokensIn: row.tokensIn, tokensOut: row.tokensOut, tokensCacheRead: row.tokensCacheRead, tokensCacheWrite: row.tokensCacheWrite}}, row.model)
			}
			cr.runs[row.agent][row.task] = append(cr.runs[row.agent][row.task], ar)
		}
		rounds := map[string]int{}
		for _, row := range r.recordRounds() {
			rounds[fmt.Sprintf("%s %s %d", row.agent, row.task, row.repeat)]++
		}
		for agent, tasks := range cr.runs {
			for taskName, ars := range tasks {
				for k := range ars {
					ars[k].rounds = rounds[fmt.Sprintf("%s %s %d", agent, taskName, k+1)]
				}
			}
		}
		conditions = append(conditions, cr)
	}
	model := conditions[0].run.model
	heading := "Feedback conditions"
	agents := conditions[0].agents
	for _, cr := range conditions[1:] {
		if (cr.run.model != model && c.conditionVary != "model") || !slices.Equal(cr.agents, agents) || (cr.run.passes != conditions[0].run.passes && c.conditionVary != "model") {
			return fmt.Errorf("%s has model %s, agents %v and passes %d, %s has %s, %v and %d: the runs differ in more than one condition",
				cr.run.runName, cr.run.model, cr.agents, cr.run.passes, conditions[0].run.runName, model, agents, conditions[0].run.passes)
		}
	}
	if c.conditionVary == "model" {
		var models []string
		for _, cr := range conditions {
			if !slices.Contains(models, cr.run.model) {
				models = append(models, cr.run.model)
			}
		}
		model, heading = strings.Join(models, " and "), "Model conditions"
	}
	// Only tasks every condition ran for every agent are compared.
	common := map[string]task{}
	for taskName, ars := range conditions[0].runs[agents[0]] {
		all := true
		for _, cr := range conditions {
			for _, a := range agents {
				all = all && len(cr.runs[a][taskName]) > 0
			}
		}
		if all {
			common[taskName] = ars[0].task
		}
	}
	var names []string
	for taskName := range common {
		names = append(names, taskName)
	}
	sort.Strings(names)
	passesText := conditionPassesText(conditions)
	solvedTask := func(cr conditionRun, agent, taskName string) bool {
		k := 0
		for _, ar := range cr.runs[agent][taskName] {
			if ar.solved {
				k++
			}
		}
		return k >= cr.run.passes
	}
	solved := func(cr conditionRun, agentList []string, group string) (int, int) {
		k, n := 0, 0
		for _, taskName := range names {
			t := common[taskName]
			if group != "all" && group != t.tier && group != t.category {
				continue
			}
			for _, a := range agentList {
				n++
				if solvedTask(cr, a, taskName) {
					k++
				}
			}
		}
		return k, n
	}
	runsOf := func(cr conditionRun, group string) []agentRun {
		var out []agentRun
		for _, a := range agents {
			for _, taskName := range names {
				if group == "all" || common[taskName].category == group {
					out = append(out, cr.runs[a][taskName]...)
				}
			}
		}
		return out
	}
	shadeKeys := map[string]chartShade{}
	for i, cr := range conditions {
		shadeKeys[cr.label] = conditionShades[i]
	}
	defer func(saved map[string]chartShade) { chartShades = saved }(chartShades)
	merged := map[string]chartShade{}
	for k, v := range chartShades {
		merged[k] = v
	}
	for k, v := range shadeKeys {
		merged[k] = v
	}
	chartShades = merged

	var md strings.Builder
	fmt.Fprintf(&md, "# %s, %s\n\n", heading, c.run)
	fmt.Fprintf(&md, "This page compares %d recorded runs of %s with the same agents (%s) and tasks. They differ only in the condition named in the first table. Each agent ran each of the %d tasks one-shot, and a task counts as solved when %s. Every number is measured: tokens come from the usage of the replies, time is the wall time of each run, and cost is priced from those tokens.\n\n",
		len(conditions), model, strings.Join(agents, ", "), len(names), passesText)
	md.WriteString("| Condition | Run |\n|---|---|\n")
	for _, cr := range conditions {
		fmt.Fprintf(&md, "| %s | [%s](%s.results.md) |\n", cr.label, cr.run.runName, cr.run.runName)
	}
	groups := append(append([]string{"all"}, taskTiers...), taskCategories...)
	md.WriteString("\n## Tasks solved\n\nEach cell counts agent and task pairs, N of M.\n\n| Condition | Agent | " + strings.Join(groups, " | ") + " |\n|---|---|" + strings.Repeat("---|", len(groups)) + "\n")
	for _, cr := range conditions {
		for _, agentList := range append([][]string{agents}, conditionAgentsEach(agents)...) {
			var cells []string
			for _, g := range groups {
				k, n := solved(cr, agentList, g)
				cells = append(cells, fmt.Sprintf("%d of %d", k, n))
			}
			label := "all agents"
			if len(agentList) == 1 {
				label = agentList[0]
			}
			fmt.Fprintf(&md, "| %s | %s | %s |\n", cr.label, label, strings.Join(cells, " | "))
		}
	}
	md.WriteString("\n## Per run\n\nMeans over every run of every agent, medians in brackets. Input tokens are the uncached input.\n\n")
	md.WriteString("| Condition | Runs | Runs solved | Model rounds, mean (median) | Tool calls, mean | Input tokens, mean | Cache read, mean | Cache write, mean | Output tokens, mean | Wall time s, median | Cost, all runs |\n|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, cr := range conditions {
		rs := runsOf(cr, "all")
		var rounds, walls []float64
		solvedRuns := 0
		var calls, in, read, write, out, cost float64
		for _, ar := range rs {
			rounds = append(rounds, float64(ar.rounds))
			walls = append(walls, ar.wallSeconds)
			if ar.solved {
				solvedRuns++
			}
			calls += float64(ar.calls)
			in += float64(ar.tokensIn)
			read += float64(ar.cacheRead)
			write += float64(ar.cacheW)
			out += float64(ar.tokensOut)
			cost += ar.costUSD
		}
		n := float64(len(rs))
		fmt.Fprintf(&md, "| %s | %d | %d | %.2f (%.0f) | %.2f | %.0f | %.0f | %.0f | %.0f | %.1f | $%.4f |\n", cr.label, len(rs), solvedRuns,
			conditionMean(rounds), comparePercentile(rounds, 50), calls/n, in/n, read/n, write/n, out/n, comparePercentile(walls, 50), cost)
	}
	md.WriteString("\n## Tasks whose outcome changed\n\nA task of an agent is listed when the conditions do not all agree on it.\n\n| Agent | Task | " + strings.Join(conditionLabels(conditions), " | ") + " |\n|---|---|" + strings.Repeat("---|", len(conditions)) + "\n")
	for _, a := range agents {
		for _, taskName := range names {
			var cells []string
			same := true
			for _, cr := range conditions {
				ok := solvedTask(cr, a, taskName)
				same = same && ok == solvedTask(conditions[0], a, taskName)
				k := 0
				for _, ar := range cr.runs[a][taskName] {
					if ar.solved {
						k++
					}
				}
				cells = append(cells, fmt.Sprintf("%s %d of %d", map[bool]string{true: "solved", false: "not solved"}[ok], k, len(cr.runs[a][taskName])))
			}
			if !same {
				fmt.Fprintf(&md, "| %s | %s | %s |\n", a, taskName, strings.Join(cells, " | "))
			}
		}
	}

	if err := conditionErrorTypesWrite(c, &md, conditions, agents, names); err != nil {
		return err
	}

	type figure struct {
		file, title, svg string
		height           int
	}
	var figures []figure
	passNote := fmt.Sprintf("One bar per condition. Each bar is the agent and task pairs of its group, %s, one cell per pair: dark the pairs solved, light the rest. A task counts as solved by an agent when %s.", strings.Join(agents, ", "), passesText)
	passChart := func(title, file string, gs []string) {
		var pgs []passGroup
		for _, g := range gs {
			pg := passGroup{label: g}
			for _, cr := range conditions {
				if k, n := solved(cr, agents, g); n > 0 {
					pg.bars = append(pg.bars, passBar{label: cr.label, agent: cr.label, solved: k, total: n})
				}
			}
			if len(pg.bars) == len(conditions) {
				pgs = append(pgs, pg)
			}
		}
		svg, height := passChartSVG(title, passNote, pgs)
		figures = append(figures, figure{file, title, svg, height})
	}
	passChart("Tasks solved by tier, "+model, "pass-rate-tier", append([]string{"all"}, taskTiers...))
	passChart("Tasks solved by category, "+model, "pass-rate-category", taskCategories)

	var columns []gridColumn
	for _, cr := range conditions {
		columns = append(columns, gridColumn{agent: cr.label})
	}
	for _, a := range agents {
		var rows []gridRow
		for _, taskName := range names {
			r := gridRow{task: taskName, category: common[taskName].category, tier: common[taskName].tier}
			for _, cr := range conditions {
				var outcomes []bool
				for _, ar := range cr.runs[a][taskName] {
					outcomes = append(outcomes, ar.solved)
				}
				r.runs = append(r.runs, outcomes)
				r.solved = append(r.solved, solvedTask(cr, a, taskName))
			}
			rows = append(rows, r)
		}
		note := fmt.Sprintf("One row per task, grouped by category, with its tier, and one column per condition. Each square is one run of %s, filled when it solved the task and outlined when it failed. ✓ marks a task solved, when %s.", a, passesText)
		pages := gridPages(rows, 16)
		for i, page := range pages {
			title := fmt.Sprintf("Runs per task, %s, %s", a, model)
			if len(pages) > 1 {
				title += fmt.Sprintf(", part %d of %d", i+1, len(pages))
			}
			svg, height := taskGridSVG(title, note, columns, page)
			figures = append(figures, figure{fmt.Sprintf("tasks-%s-%d", a, i+1), title, svg, height})
		}
	}

	labels = conditionLabels(conditions)
	perCategory := func(title, file, unit, format string, f func([]agentRun) float64) {
		ch := agentChart{title: title, file: file, unit: unit}
		for _, g := range append([]string{"all"}, taskCategories...) {
			cg := agentChartGroup{label: g}
			for _, cr := range conditions {
				rs := runsOf(cr, g)
				if len(rs) == 0 {
					continue
				}
				v := f(rs)
				cg.values = append(cg.values, v)
				cg.labels = append(cg.labels, fmt.Sprintf(format, v))
			}
			if len(cg.values) == len(conditions) {
				ch.groups = append(ch.groups, cg)
			}
		}
		svg, height := ch.svg(labels)
		figures = append(figures, figure{file, title, svg, height})
	}
	meanOf := func(f func(agentRun) float64) func([]agentRun) float64 {
		return func(rs []agentRun) float64 {
			var v []float64
			for _, ar := range rs {
				v = append(v, f(ar))
			}
			return conditionMean(v)
		}
	}
	perCategory("Model rounds per run, mean, "+model, "rounds", "", "%.1f", meanOf(func(ar agentRun) float64 { return float64(ar.rounds) }))
	perCategory("Tokens per run, mean, "+model, "tokens", "", "%.0f", meanOf(func(ar agentRun) float64 {
		return float64(ar.tokensIn + ar.tokensOut + ar.cacheRead + ar.cacheW)
	}))
	perCategory("Wall time per run, median, "+model, "time", "s", "%.1f", func(rs []agentRun) float64 {
		var v []float64
		for _, ar := range rs {
			v = append(v, ar.wallSeconds)
		}
		return comparePercentile(v, 50)
	})

	md.WriteString("\n## Charts\n\n")
	for _, f := range figures {
		pngPath := filepath.Join(c.runs, c.run+".conditions-"+f.file+".png")
		if err := figurePNGWrite(c.browser, f.svg, f.height, pngPath); err != nil {
			return err
		}
		fmt.Fprintf(&md, "![%s](%s)\n\n", f.title, filepath.Base(pngPath))
	}
	return os.WriteFile(filepath.Join(c.runs, c.run+".conditions.md"), []byte(md.String()), 0o644)
}

func conditionAgentsEach(agents []string) [][]string {
	var out [][]string
	for _, a := range agents {
		out = append(out, []string{a})
	}
	return out
}

func conditionLabels(conditions []conditionRun) []string {
	var out []string
	for _, cr := range conditions {
		out = append(out, cr.label)
	}
	return out
}

func conditionMean(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	total := 0.0
	for _, x := range v {
		total += x
	}
	return total / float64(len(v))
}

// conditionErrorTypesWrite adds the table of the tasks made for one error
// type, with the runs of each agent that failed them under each condition,
// and then every failed run with the judge's note from its results.md.
func conditionErrorTypesWrite(c *config, md *strings.Builder, conditions []conditionRun, agents, names []string) error {
	type errorTask struct{ errorType, taskName string }
	var tasks []errorTask
	for _, taskName := range names {
		t, err := c.taskMetaRead(taskName)
		if err != nil {
			return err
		}
		if t.errorType != "" {
			tasks = append(tasks, errorTask{t.errorType, taskName})
		}
	}
	if len(tasks) == 0 {
		return nil
	}
	md.WriteString("\n## Error types\n\nEach task below was made for one model error or CX deficit and is named after it. A cell lists the agents with runs that failed the task, as failed runs of all runs, or none.\n\n")
	md.WriteString("| Error type | Task | " + strings.Join(conditionLabels(conditions), " | ") + " |\n|---|---|" + strings.Repeat("---|", len(conditions)) + "\n")
	for _, et := range tasks {
		var cells []string
		for _, cr := range conditions {
			var hits []string
			for _, a := range agents {
				failed := 0
				for _, ar := range cr.runs[a][et.taskName] {
					if !ar.solved {
						failed++
					}
				}
				if failed > 0 {
					hits = append(hits, fmt.Sprintf("%s %d of %d", a, failed, len(cr.runs[a][et.taskName])))
				}
			}
			if len(hits) == 0 {
				hits = []string{"none"}
			}
			cells = append(cells, strings.Join(hits, ", "))
		}
		fmt.Fprintf(md, "| %s | %s | %s |\n", et.errorType, et.taskName, strings.Join(cells, " | "))
	}
	md.WriteString("\n## Failed runs\n\nEvery run that failed, with the first 200 bytes of the judge's note.\n\n| Condition | Agent | Task | Run | Note |\n|---|---|---|---|---|\n")
	for _, cr := range conditions {
		resultsFileBytes, err := os.ReadFile(filepath.Join(c.runs, cr.run.runName+".results.md"))
		if err != nil {
			return err
		}
		// A note that holds a newline continues the row on the next lines.
		var rows []string
		for _, line := range strings.Split(string(resultsFileBytes), "\n") {
			if n := len(rows); n > 0 && !strings.HasSuffix(rows[n-1], "|") {
				rows[n-1] += " / " + line
				continue
			}
			rows = append(rows, line)
		}
		for _, row := range rows {
			m := rejudgeRow.FindStringSubmatch(row)
			if m == nil || m[5] != "no" || !slices.Contains(names, m[2]) {
				continue
			}
			fmt.Fprintf(md, "| %s | %s | %s | %s | %s |\n", cr.label, m[3], m[2], m[4], conditionNoteCut(strings.ReplaceAll(m[7], "|", "/"), 200))
		}
	}
	return nil
}

// conditionNoteCut keeps the first limit bytes of a note on one line.
func conditionNoteCut(note string, limit int) string {
	if len(note) <= limit {
		return note
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(note[cut]) {
		cut--
	}
	return note[:cut] + " ..."
}

// conditionPassesText says how many runs must solve a task, per condition
// when the runs of -vary model recorded different numbers of runs.
func conditionPassesText(conditions []conditionRun) string {
	same := true
	for _, cr := range conditions {
		same = same && cr.run.passes == conditions[0].run.passes
	}
	if same {
		return fmt.Sprintf("%d of its runs solved it", conditions[0].run.passes)
	}
	var parts []string
	for _, cr := range conditions {
		parts = append(parts, fmt.Sprintf("%d for %s", cr.run.passes, cr.label))
	}
	return "this many of its runs solved it: " + strings.Join(parts, ", ") + ". A condition with fewer runs per task faces an easier bar"
}
