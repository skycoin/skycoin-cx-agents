package main

// codingbench -mode rejudge -run NAME judges the recorded runs of NAME again
// with the checks as they are now, without a model or a cx process for the
// agent. It rebuilds the files each run left from its tape, writes the new
// verdicts into the summaries, NAME.metrics.tsv and NAME.results.md, and
// prints every verdict that changed. -keep DIR also leaves each rebuilt tree
// in DIR/AGENT.TASK.repeat-K for an audit.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
)

// rejudgeChange is a run whose verdict the current checks changed.
type rejudgeChange struct {
	agent, task         string
	repeat              int
	before, after, note string
}

func rejudge(c *config, keep string) error {
	if err := c.check(); err != nil {
		return err
	}
	if err := c.runSettingsRead(); err != nil {
		return err
	}
	var results []taskRunResult
	var changes []rejudgeChange
	for _, t := range c.tasks {
		for _, agent := range c.agents {
			if t.skip != "" {
				results = append(results, taskRunResult{task: t, agent: agent, repeat: 1, solved: "skip", note: t.skip})
				continue
			}
			for repeat := 1; repeat <= c.repeats; repeat++ {
				r, change, err := rejudgeOne(c, t, agent, repeat, keep)
				if errors.Is(err, os.ErrNotExist) {
					continue
				}
				if err != nil {
					return fmt.Errorf("%s %s run %d: %w", t.taskName, agent, repeat, err)
				}
				results = append(results, r)
				if change != nil {
					changes = append(changes, *change)
				}
			}
		}
	}
	if len(results) == 0 {
		return fmt.Errorf("%s holds no run named %s", c.runs, c.run)
	}
	if len(changes) > 0 {
		if err := rejudgeMetricsWrite(c, results); err != nil {
			return err
		}
		if err := rejudgeResultsWrite(c, results); err != nil {
			return err
		}
	}
	for _, ch := range changes {
		fmt.Printf("%s\t%s\t%d\t%s -> %s\t%s\n", ch.agent, ch.task, ch.repeat, ch.before, ch.after, ch.note)
	}
	fmt.Printf("%d of %d runs changed their verdict\n", len(changes), len(results))
	fmt.Print(renderSummary(results, c.passes, c.repeats))
	return nil
}

// rejudgeOne rebuilds and judges one run, and rewrites its summary when the
// verdict changed.
func rejudgeOne(c *config, t task, agent string, repeat int, keep string) (taskRunResult, *rejudgeChange, error) {
	r := taskRunResult{task: t, agent: agent, repeat: repeat}
	tape, err := os.ReadFile(c.runFile(agent, t.taskName, repeat, "tape.txt"))
	if err != nil {
		return r, nil, err
	}
	summaryPath := c.runFile(agent, t.taskName, repeat, "summary.txt")
	summary, err := os.ReadFile(summaryPath)
	if err != nil {
		return r, nil, err
	}
	report, _ := os.ReadFile(c.runFile(agent, t.taskName, repeat, "report.txt"))
	work, err := os.MkdirTemp("", "codingbench-rejudge-")
	if err != nil {
		return r, nil, err
	}
	defer os.RemoveAll(work)
	if err := setupFiles(c, t.taskName, work); err != nil {
		return r, nil, err
	}
	spiffs := filepath.Join(work, "spiffs")
	if agent == agentPi {
		if err := os.Remove(filepath.Join(spiffs, "sessions")); err != nil {
			return r, nil, err
		}
		err = piToolCallsApply(tape, spiffs)
	} else {
		err = tapeFileWritesApply(tape, spiffs)
	}
	if err != nil {
		return r, nil, err
	}
	r.solved, r.note = judge(c, t.taskName, spiffs, string(report), codeToolsRan(tape))
	if keep != "" {
		dst := filepath.Join(keep, fmt.Sprintf("%s.%s.repeat-%d", agent, t.taskName, repeat))
		if err := os.RemoveAll(dst); err != nil {
			return r, nil, err
		}
		if err := os.CopyFS(dst, os.DirFS(spiffs)); err != nil {
			return r, nil, err
		}
	}
	before := summarySolved(string(summary))
	if before == r.solved {
		return r, nil, nil
	}
	updated := strings.Replace(string(summary), "solved="+before+" ", "solved="+r.solved+" ", 1)
	if err := os.WriteFile(summaryPath, []byte(updated), 0o644); err != nil {
		return r, nil, err
	}
	return r, &rejudgeChange{agent: agent, task: t.taskName, repeat: repeat, before: before, after: r.solved, note: r.note}, nil
}

// tapeFileWritesApply rebuilds the files a CX port wrote below spiffs from
// the file-write records of its tape that succeeded, and the directories of
// its dir-create records. Every write of a tool, edit_file included, is such
// a record holding the whole file.
func tapeFileWritesApply(tape []byte, spiffs string) error {
	for _, line := range strings.Split(string(tape), "\n") {
		fields := strings.Split(line, "\t")
		created := len(fields) == 3 && fields[0] == "dir-create" && fields[2] == "ok"
		if !created && (len(fields) != 4 || fields[0] != "file-write" || fields[3] != "ok") {
			continue
		}
		rel, found := strings.CutPrefix(agenttrace.TapeUnescape(fields[1]), "/spiffs/")
		if !found || strings.HasPrefix(rel, "sessions/") {
			continue
		}
		path := filepath.Join(spiffs, filepath.FromSlash(rel))
		if !strings.HasPrefix(path, spiffs+string(filepath.Separator)) {
			return fmt.Errorf("%s %s is outside /spiffs", fields[0], fields[1])
		}
		if created {
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(agenttrace.TapeUnescape(fields[2])), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// rejudgeMetricsWrite puts the new verdicts into the record rows of
// NAME.metrics.tsv, which the agents report reads.
func rejudgeMetricsWrite(c *config, results []taskRunResult) error {
	path := filepath.Join(c.runs, c.run+".metrics.tsv")
	rows, err := metricsRead(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	type key struct {
		agent, task string
		repeat      int
	}
	verdict := map[key]string{}
	for _, r := range results {
		verdict[key{r.agent, r.task.taskName, r.repeat}] = r.solved
	}
	for i, row := range rows {
		if v, found := verdict[key{row.agent, row.task, row.repeat}]; found && row.phase == "record" && row.solved != "" {
			rows[i].solved = v
		}
	}
	return metricsWrite(path, rows)
}

// rejudgeRow matches a run row of a recording's results table up to its
// solved cell, then the cells up to the wall time, then the note.
var rejudgeRow = regexp.MustCompile(`^(\| (\S+) \| \S+ \| \S+ \| \S+ \| (\S+) \| (\d+) \| )(yes|no)( \| .*? \| [0-9.]+ s \| )(.*) \|$`)

// rejudgeResultsWrite puts the new verdicts and notes into the run rows of
// NAME.results.md and writes its summary table again.
func rejudgeResultsWrite(c *config, results []taskRunResult) error {
	path := filepath.Join(c.runs, c.run+".results.md")
	resultsFileBytes, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	byRun := map[string]taskRunResult{}
	for _, r := range results {
		byRun[fmt.Sprintf("%s %s %d", r.task.taskName, r.agent, r.repeat)] = r
	}
	lines := strings.Split(string(resultsFileBytes), "\n")
	summaryStart, summaryEnd := -1, -1
	for i, line := range lines {
		if m := rejudgeRow.FindStringSubmatch(line); m != nil {
			if r, found := byRun[m[2]+" "+m[3]+" "+m[4]]; found {
				lines[i] = m[1] + r.solved + m[6] + r.note + " |"
			}
			continue
		}
		if strings.HasPrefix(line, "| Agent | all |") && summaryStart < 0 {
			summaryStart = i
		}
		if strings.HasPrefix(line, "summary ") {
			summaryEnd = i
		}
	}
	if summaryStart < 0 || summaryEnd < summaryStart {
		return fmt.Errorf("%s: no summary table to write again", path)
	}
	summary := strings.Split(strings.TrimRight(renderSummary(results, c.passes, c.repeats), "\n"), "\n")
	lines = append(lines[:summaryStart], append(summary, lines[summaryEnd+1:]...)...)
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
}
