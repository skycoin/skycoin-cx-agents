package main

// Tests that run the codingbench program on whole runs: a scripted run is
// recorded, replayed, reported and judged again, and the compare and
// conditions modes read recorded model runs. They use the cx of
// run-tests.sh, build/microagents/cx, or the one CODINGBENCH_CX names, and
// are skipped without one.

import (
	"fmt"
	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

// codingbenchRun runs the codingbench program with the arguments and
// returns what it printed, and its error.
func codingbenchRun(t *testing.T, arguments ...string) (string, error) {
	t.Helper()
	out, err := exec.Command(toolsBinary(t, "codingbench"), arguments...).CombinedOutput()
	return string(out), err
}

// repositoryRootCopied is a folder that holds a copy of the coding tasks
// and of cx-agent, with no folder of recorded runs, so a run written without
// -runs lands there and not in the repository.
func repositoryRootCopied(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"codingbench-cx", "imagebench-cx", "t0-cx-agent-cx"} {
		if err := os.CopyFS(filepath.Join(root, name), os.DirFS(filepath.Join("..", name))); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// tsvRead reads a metrics file into a row per line, each a map from the
// column name of the header.
func tsvRead(t *testing.T, path string) []map[string]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	header := strings.Split(lines[0], "\t")
	var rows []map[string]string
	for _, line := range lines[1:] {
		row := map[string]string{}
		for i, field := range strings.Split(line, "\t") {
			row[header[i]] = field
		}
		rows = append(rows, row)
	}
	return rows
}

func fileRead(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestIntegrationCodingbenchScriptedRun records a scripted run of cx-agent
// with the code tools, replays it, writes its report with a pass rule of two
// runs, judges it again after a verdict was damaged, and finds it by name in
// the folder of the stub runs and in the folder of the model runs.
func TestIntegrationCodingbenchScriptedRun(t *testing.T) {
	cx := realCX(t).cx
	root := repositoryRootCopied(t)
	backend := toolsBinary(t, "backendstore")
	common := []string{"-dir", root, "-cx", cx, "-backendstore", backend}
	tasks := []string{"write-program-hello", "report-fix-typo", "fix-bug-greeting-typo", "skipped"}
	filesWrite(t, filepath.Join(root, "codingbench-cx"), map[string]string{
		"skipped.meta.txt": "tier\teasy\ncategory\tfix-bug\nnetwork\tno\nskip\tneeds a shell\n", "skipped.prompt.txt": "Go.\n",
	})

	out, err := codingbenchRun(t, append(common, "-mode", "record", "-scripted", "-run", "life", "-tasks", strings.Join(tasks, ","),
		"-agents", "cx-agent", "-code-tools", "run_cx,check", "-repeats", "2")...)
	if err != nil || !strings.Contains(out, "summary cx-agent: solved 3 of 3 tasks") || !strings.Contains(out, "counts as solved when 2 of the runs solved it") || !strings.Contains(out, "1 task(s) skipped") {
		t.Fatalf("record: %v\n%s", err, out)
	}
	stubs := filepath.Join(root, "codingbench-cx.test")
	if _, err := os.Stat(filepath.Join(stubs, "life.results.md")); err != nil {
		t.Fatalf("a scripted run is not written to the folder of the stub runs: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "codingbench-cx.results")); err == nil {
		t.Fatal("a scripted run made the folder of the model runs")
	}
	// The scripted step of a run with code tools runs the program, so the
	// report says the agent ran it and the judge accepts the report.
	for _, repeat := range []string{"", ".repeat-2"} {
		report := fileRead(t, filepath.Join(stubs, "life.cx-agent.report-fix-typo"+repeat+".report.txt"))
		if !strings.Contains(report, "TESTS: ran") {
			t.Errorf("the report of report-fix-typo%s does not say the tests ran:\n%s", repeat, report)
		}
		if tape := fileRead(t, filepath.Join(stubs, "life.cx-agent.write-program-hello"+repeat+".tape.txt")); !strings.Contains(tape, "run_cx") {
			t.Errorf("the tape of write-program-hello%s has no run_cx call", repeat)
		}
	}

	status, metrics := filepath.Join(t.TempDir(), "status.txt"), filepath.Join(t.TempDir(), "metrics.tsv")
	if out, err := codingbenchRun(t, append(common, "-mode", "replay", "-run", "life", "-status", status, "-metrics", metrics)...); err != nil {
		t.Fatalf("replay: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(fileRead(t, status)), "\n")
	if len(lines) != 4 {
		t.Fatalf("status lines %q", lines)
	}
	for _, line := range lines {
		if strings.Contains(line, "skipped\tSKIP\t") {
			continue
		}
		if !strings.Contains(line, "\tPASS\t") || !strings.Contains(line, "2 of 2 runs solved it, 2 needed") {
			t.Errorf("status line %q", line)
		}
	}
	// The total row of a run is the sum of its rounds.
	type runKey struct{ task, repeat string }
	rounds := map[runKey]map[string]int{}
	totals := map[runKey]map[string]int{}
	for _, row := range tsvRead(t, metrics) {
		key := runKey{row["task"], row["repeat"]}
		into := rounds
		if row["round"] == "total" {
			into = totals
		}
		if into[key] == nil {
			into[key] = map[string]int{}
		}
		for _, column := range []string{"tool_calls", "bytes_sent", "bytes_received", "tokens_in", "tokens_out"} {
			var n int
			fmt.Sscanf(row[column], "%d", &n)
			into[key][column] += n
		}
	}
	if len(totals) != 6 {
		t.Fatalf("%d runs in the metrics, want 6", len(totals))
	}
	for key, total := range totals {
		for column, n := range total {
			if n == 0 || n != rounds[key][column] {
				t.Errorf("%v: total %s is %d, its rounds sum to %d", key, column, n, rounds[key][column])
			}
		}
	}

	// The report needs both runs of a task to solve it: a run that failed
	// leaves 2 of 3 tasks solved.
	damaged := filepath.Join(t.TempDir(), "damaged.tsv")
	text := fileRead(t, metrics)
	var changed []string
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) > 13 && fields[7] == "fix-bug-greeting-typo" && fields[13] == "2" && fields[11] == "yes" {
			fields[11] = "no"
		}
		changed = append(changed, strings.Join(fields, "\t"))
	}
	if err := os.WriteFile(damaged, []byte(strings.Join(changed, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := codingbenchRun(t, append(common, "-mode", "report", "-run", "life", "-metrics", damaged)...); err != nil {
		t.Fatalf("report: %v\n%s", err, out)
	}
	results := fileRead(t, filepath.Join(stubs, "life.results.md"))
	if want := "| scripted-stub | cx-agent | cx-old-loop | 2 of 3 | 67% | 2 of 3 |"; !strings.Contains(results, want) {
		t.Errorf("the pass rate table lacks %q:\n%s", want, results)
	}

	// A summary and a row of the results damaged, and a note with a bar in
	// it, come back as they were, and the cells beside them are kept.
	resultsPath := filepath.Join(stubs, "life.results.md")
	original := fileRead(t, resultsPath)
	summaryPath := filepath.Join(stubs, "life.cx-agent.write-program-hello.summary.txt")
	summary := fileRead(t, summaryPath)
	if !strings.Contains(summary, "solved=yes ") {
		t.Fatalf("summary %q", summary)
	}
	if err := os.WriteFile(summaryPath, []byte(strings.Replace(summary, "solved=yes ", "solved=no ", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	row := "| write-program-hello | easy | write-program | no | cx-agent | 1 | yes |"
	if strings.Count(original, row) != 1 {
		t.Fatalf("the results hold %d rows of write-program-hello run 1", strings.Count(original, row))
	}
	damagedResults := strings.Replace(original, row, "| write-program-hello | easy | write-program | no | cx-agent | 1 | no |", 1)
	damagedResults = strings.Replace(damagedResults, " s |  |\n| write-program-hello | easy | write-program | no | cx-agent | 2 |", " s | not solved: cx a.cx printed ' 1 |   1', want '1' |\n| write-program-hello | easy | write-program | no | cx-agent | 2 |", 1)
	if err := os.WriteFile(resultsPath, []byte(damagedResults), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err = codingbenchRun(t, append(common, "-mode", "rejudge", "-run", "life")...)
	if err != nil || !strings.Contains(out, "1 of 7 runs changed their verdict") || !strings.Contains(out, "no -> yes") {
		t.Fatalf("rejudge: %v\n%s", err, out)
	}
	if got := fileRead(t, summaryPath); got != summary {
		t.Errorf("the summary after rejudge is\n%s\nwas\n%s", got, summary)
	}
	if got := fileRead(t, resultsPath); got != original {
		t.Errorf("the results after rejudge are\n%s\nwere\n%s", got, original)
	}

	// A run is found by name in the folder of the model runs when the folder
	// of the stub runs does not hold it.
	live := filepath.Join(root, "codingbench-cx.results")
	if err := os.MkdirAll(live, 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(stubs)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if name, found := strings.CutPrefix(e.Name(), "life."); found {
			if err := os.WriteFile(filepath.Join(live, "livecopy."+name), []byte(fileRead(t, filepath.Join(stubs, e.Name()))), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	out, err = codingbenchRun(t, append(common, "-mode", "rejudge", "-run", "livecopy")...)
	if err != nil || !strings.Contains(out, "0 of 7 runs changed their verdict") {
		t.Fatalf("rejudge of a run in the folder of the model runs: %v\n%s", err, out)
	}

	// A run that fails leaves 2 of the 3 tasks solved under the rule of two.
	failing := filepath.Join(stubs, "life.cx-agent.fix-bug-greeting-typo.repeat-2.tape.txt")
	var kept []string
	for _, line := range strings.Split(fileRead(t, failing), "\n") {
		if !strings.HasPrefix(line, "file-write\t") {
			kept = append(kept, line)
		}
	}
	if err := os.WriteFile(failing, []byte(strings.Join(kept, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err = codingbenchRun(t, append(common, "-mode", "rejudge", "-run", "life")...)
	if err != nil || !strings.Contains(out, "1 of 7 runs changed their verdict") || !strings.Contains(out, "summary cx-agent: solved 2 of 3 tasks; easy 2 of 3,") || !strings.Contains(out, "1 task(s) skipped") {
		t.Fatalf("rejudge of a run that fails: %v\n%s", err, out)
	}
	noted := regexp.MustCompile(`\| fix-bug-greeting-typo \|.*\| cx-agent \| 2 \| no \|.* s \| not solved: .+ \|`)
	if got := fileRead(t, resultsPath); !noted.MatchString(got) {
		t.Errorf("the rejudged results keep no note for the failing run\n%s", got)
	}

	// A one-shot tape that lost its message cannot be replayed.
	tapePath := filepath.Join(stubs, "life.cx-agent.report-fix-typo.tape.txt")
	var cut []string
	for _, line := range strings.Split(fileRead(t, tapePath), "\n") {
		if strings.HasPrefix(line, "inbound\t") {
			line = "inbound\ttelegram\t1"
		}
		cut = append(cut, line)
	}
	if err := os.WriteFile(tapePath, []byte(strings.Join(cut, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _ = codingbenchRun(t, append(common, "-mode", "replay", "-run", "life", "-tasks", "report-fix-typo", "-status", status)...)
	if line := fileRead(t, status); !strings.Contains(line, "\tFAIL\t") || !strings.Contains(line, "holds no inbound message") {
		t.Errorf("replay of a tape with no message: %q\n%s", line, out)
	}
}

// judgeDemo is a root with the task demo, whose starting files are keep.txt,
// fix.cx and gone.txt, and a tree an agent left.
func judgeDemo(t *testing.T) (*config, string) {
	t.Helper()
	root, tree := t.TempDir(), t.TempDir()
	filesWrite(t, filepath.Join(root, "codingbench-cx"), map[string]string{
		"demo.spiffs+keep.txt": "start\n",
		"demo.spiffs+fix.cx":   "old\n",
		"demo.spiffs+gone.txt": "x\n",
	})
	filesWrite(t, tree, map[string]string{
		"keep.txt":            "start\n",
		"fix.cx":              "new\n",
		"lib/added.cx":        "added\n",
		"sessions/tg_1.jsonl": "{}\n",
	})
	return &config{root: root}, tree
}

// TestIntegrationJudgeChecks judges a tree against the checks that need no
// cx, and the answer of a task that asks a question.
func TestIntegrationJudgeChecks(t *testing.T) {
	c, tree := judgeDemo(t)
	filesWrite(t, tree, map[string]string{"lib/a.cx": "func a\n", "lib/b.cx": "func b\n"})
	for _, tc := range []struct {
		checks, report string
		solved         bool
	}{
		{"contains\tlib/a.cx\tfunc a", "", true},
		{"contains\tlib/a.cx\tfunc b", "", false},
		{"lacks\tlib/a.cx\tfunc b", "", true},
		{"lacks\tmissing.cx\tanything", "", true},
		{"equals\tkeep.txt\tstart\\n", "", true},
		{"equals\tkeep.txt\tstar", "", false},
		{"unchanged\tkeep.txt\t", "", true},
		{"unchanged\tfix.cx\t", "", false},
		{"files\tlib\ta.cx\\nadded.cx\\nb.cx", "", true},
		{"files\tlib\ta.cx", "", false},
		{"answer-has\t\tcircle", "Three red Circles.", true},
		{"answer-has\t\tyellow|gold", "black, red and gold", true},
		{"answer-has\t\ttriangle", "a green star", false},
		{"answer-equals\t\t7", " 7\n", true},
		{"answer-equals\t\t7", "7.", true},
		{"answer-equals\t\t7", "There are 7.", false},
		{"answer-equals\t\tCX-7319", "cx-7319", false},
	} {
		filesWrite(t, filepath.Join(c.root, "codingbench-cx"), map[string]string{"demo.check.txt": tc.checks + "\n"})
		if solved, note := judge(c, "demo", tree, tc.report, false); (solved == "yes") != tc.solved {
			t.Errorf("%q on report %q: solved %s %s, want %v", tc.checks, tc.report, solved, note, tc.solved)
		}
	}
}

// TestIntegrationJudgeReports judges the report an agent ended with against
// the files it changed, the calls it made and the other checks.
func TestIntegrationJudgeReports(t *testing.T) {
	c, tree := judgeDemo(t)
	filesWrite(t, filepath.Join(c.root, "codingbench-cx"), map[string]string{"demo.check.txt": "report\t\t\n"})
	const changed = "CHANGED: fix.cx, lib/added.cx, gone.txt\n"
	for _, tc := range []struct {
		report string
		ran    bool
		works  bool
		want   string
	}{
		{"Done.\n" + changed + "TESTS: not-run\nRESULT: pass\n", false, true, ""},
		{"```\nCHANGED: /spiffs/gone.txt, `/spiffs/fix.cx`, ./lib/added.cx\nTESTS: not-run\nRESULT: pass\n```\n", false, true, ""},
		{changed + "TESTS: not-run\nRESULT: fail", false, false, ""},
		{"CHANGED: fix.cx\nTESTS: not-run\nRESULT: pass", false, true, "CHANGED names fix.cx, the agent changed fix.cx, gone.txt, lib/added.cx"},
		{changed + "TESTS: ran\nRESULT: pass", false, true, "TESTS says 'ran'"},
		{changed + "TESTS: ran\nRESULT: pass", true, true, ""},
		{changed + "TESTS: not-run\nRESULT: pass", true, true, "TESTS says 'not-run', the agent called run_cx or check: true, want ran"},
		{changed + "TESTS: not-run\nRESULT: pass", false, false, "RESULT says 'pass', the checks say fail"},
		{"I fixed it.", false, true, "does not end with"},
		{changed + "RESULT: pass\nTESTS: not-run", false, true, "want TESTS:"},
		{"CHANGED: fix.cx, lib/added.cx, gone.txt\nRESULT: pass", false, true, "does not end with"},
		{"Fixed.\n" + changed + "RESULT: pass", false, true, "want CHANGED:"},
		{changed + "TESTS: yes\nRESULT: pass", false, true, "TESTS says 'yes'"},
		{changed + "TESTS: ran, all pass\nRESULT: pass", true, true, "TESTS says 'ran, all pass'"},
		{changed + "Tests: ran\nRESULT: pass", true, true, "want TESTS:"},
		{changed + "**TESTS:** ran\nRESULT: pass", true, true, "want TESTS:"},
		{changed + "TESTS: ran\nRESULT: pass\nLet me know if you need more.", true, true, "want CHANGED:"},
	} {
		if !tc.works {
			filesWrite(t, filepath.Join(c.root, "codingbench-cx"), map[string]string{"demo.check.txt": "contains\tfix.cx\tnever\nreport\t\t\n"})
		} else {
			filesWrite(t, filepath.Join(c.root, "codingbench-cx"), map[string]string{"demo.check.txt": "report\t\t\n"})
		}
		solved, note := judge(c, "demo", tree, tc.report, tc.ran)
		switch {
		case tc.want == "" && tc.works && solved != "yes":
			t.Errorf("%q: not solved: %s", tc.report, note)
		case tc.want != "" && (solved != "no" || !strings.Contains(note, tc.want)):
			t.Errorf("%q: solved %s, note %q, want a note with %q", tc.report, solved, note, tc.want)
		case !tc.works && solved != "no":
			t.Errorf("%q: solved with a failing check", tc.report)
		}
	}
}

// fixtureRound is one model round of a recorded run, with the seconds it
// took and its usage.
type fixtureRound struct {
	seconds                        int64
	in, out, cacheWrite, cacheRead int
}

// fixtureRun is one recorded run of a task, with a round row for each of its
// rounds and a total row.
type fixtureRun struct {
	task, tier, category string
	repeat               int
	solved               bool
	rounds               []fixtureRound
	note                 string
}

// recordedRunWrite writes the files of a recorded model run of femtoclaw
// below dir: NAME.run.txt, NAME.metrics.tsv and NAME.results.md.
func recordedRunWrite(t *testing.T, dir, name, model string, passes, repeats int, runs []fixtureRun) {
	t.Helper()
	var rows []metricsRow
	var results strings.Builder
	results.WriteString("# Coding benchmark run\n\n| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	var taskNames []string
	for _, r := range runs {
		solved := map[bool]string{true: "yes", false: "no"}[r.solved]
		total := metricsRow{run: name, model: model, tokens: "reply", agent: "femtoclaw", harness: harnessCXOldLoop, phase: "record", networkSource: "http",
			task: r.task, tier: r.tier, category: r.category, network: "no", solved: solved, round: "total", repeat: r.repeat}
		for i, round := range r.rounds {
			row := total
			row.round, row.calls = fmt.Sprint(i+1), 1
			row.tokensIn, row.tokensOut, row.tokensCacheWrite, row.tokensCacheRead = round.in, round.out, round.cacheWrite, round.cacheRead
			row.networkTime = round.seconds * 1000000
			row.total = row.networkTime
			rows = append(rows, row)
			total.calls += row.calls
			total.tokensIn += round.in
			total.tokensOut += round.out
			total.tokensCacheWrite += round.cacheWrite
			total.tokensCacheRead += round.cacheRead
			total.networkTime += row.networkTime
		}
		total.total, total.wall = total.networkTime, total.networkTime
		rows = append(rows, total)
		fmt.Fprintf(&results, "| %s | %s | %s | no | femtoclaw | %d | %s | 3 | 2 | 10 | 20 | 5 | 6 | 0.000 | 0.000 | 1.0 | 2.0 | 3.4 s | %s |\n", r.task, r.tier, r.category, r.repeat, solved, r.note)
		if !slices.Contains(taskNames, r.task) {
			taskNames = append(taskNames, r.task)
		}
	}
	if err := metricsWrite(filepath.Join(dir, name+".metrics.tsv"), rows); err != nil {
		t.Fatal(err)
	}
	settings := fmt.Sprintf("scripted\tfalse\nrepeats\t%d\npasses\t%d\nagents\tfemtoclaw\ntasks\t%s\n", repeats, passes, strings.Join(taskNames, ","))
	filesWrite(t, dir, map[string]string{name + ".run.txt": settings, name + ".results.md": results.String()})
}

// browserFake is a program that stands in for the headless browser: it keeps
// the page it is asked to render beside the PNG it is asked to write.
func browserFake(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "browser")
	script := "#!/bin/sh\nfor a in \"$@\"; do case \"$a\" in --screenshot=*) out=\"${a#--screenshot=}\";; file://*) page=\"${a#file://}\";; esac; done\ncp \"$page\" \"$out.html\" && : > \"$out\"\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestIntegrationCodingbenchCompare compares a recorded model run of 23
// tasks, with a run of 10 rounds and the usage of every kind of token, and
// reads the tables and the figures of the comparison.
func TestIntegrationCodingbenchCompare(t *testing.T) {
	dir := t.TempDir()
	var runs []fixtureRun
	for category, count := range map[string]int{"write-program": 5, "fix-bug": 6, "run-and-debug": 4, "organize-files": 5, "report": 3} {
		for i := 1; i <= count; i++ {
			run := fixtureRun{task: fmt.Sprintf("%s-%d", category, i), tier: "easy", category: category, repeat: 1, solved: category != "report"}
			if category == "report" {
				run.tier = "hard"
			}
			runs = append(runs, run)
		}
	}
	runs[0].rounds = []fixtureRound{{seconds: 5, in: 1000000, out: 1000000, cacheWrite: 1000000}, {seconds: 1, cacheRead: 1000000}}
	for _, seconds := range []int64{4, 2, 3, 6, 7, 8, 9, 10} {
		runs[0].rounds = append(runs[0].rounds, fixtureRound{seconds: seconds})
	}
	recordedRunWrite(t, dir, "model", "claude-haiku-5-5", 1, 1, runs)
	out, err := codingbenchRun(t, "-mode", "compare", "-run", "cmp", "-compare", "model", "-runs", dir, "-browser", browserFake(t))
	if err != nil {
		t.Fatalf("compare: %v\n%s", err, out)
	}
	markdown := fileRead(t, filepath.Join(dir, "cmp.compare.md"))
	for _, want := range []string{
		"| claude-haiku-5-5 | femtoclaw | model | 20 of 23 |",
		"| claude-haiku-5-5 | femtoclaw | 23 | 10 | 5.00 | 9.00 | 1000000 | 1000000 | 1000000 | 1000000 | 0.7350 |",
	} {
		if !strings.Contains(markdown, want) {
			t.Errorf("the comparison lacks %q:\n%s", want, markdown)
		}
	}

	// The task grid goes in two parts that keep every category whole, in the
	// order of the categories.
	first, second := fileRead(t, filepath.Join(dir, "cmp.compare-tasks-1.png.html")), fileRead(t, filepath.Join(dir, "cmp.compare-tasks-2.png.html"))
	if _, err := os.Stat(filepath.Join(dir, "cmp.compare-tasks-3.png.html")); err == nil {
		t.Error("the task grid has a third part")
	}
	for _, want := range []string{"write-program-5", "fix-bug-6", "run-and-debug-4"} {
		if !strings.Contains(first, want) || strings.Contains(second, want) {
			t.Errorf("%s is not in the first part only", want)
		}
	}
	for _, want := range []string{"organize-files-5", "report-3"} {
		if !strings.Contains(second, want) || strings.Contains(first, want) {
			t.Errorf("%s is not in the second part only", want)
		}
	}

	// The bars of the pass chart share one scale.
	chart := fileRead(t, filepath.Join(dir, "cmp.compare-pass-rate-tier.png.html"))
	shade := chartShades["femtoclaw"]
	for _, want := range []string{"20 of 23 · 87%", "0 of 3 · 0%", shade.solved, shade.unsolved} {
		if !strings.Contains(chart, want) {
			t.Errorf("the pass chart lacks %q", want)
		}
	}
	widths := regexp.MustCompile(`<rect x="([0-9.]+)" y="[0-9.]+" width="([0-9.]+)" height="24.0" rx="4" fill="`+regexp.QuoteMeta(shade.unsolved)+`"/>`).FindAllStringSubmatch(chart, -1)
	if len(widths) < 2 {
		t.Fatalf("%d bars in the pass chart", len(widths))
	}
	barStart, all, hard := widths[0][1], widths[0][2], widths[len(widths)-1][2]
	var barX float64
	fmt.Sscanf(barStart, "%f", &barX)
	var allWidth, hardWidth float64
	fmt.Sscanf(all, "%f", &allWidth)
	fmt.Sscanf(hard, "%f", &hardWidth)
	if span := float64(figureWidth - barX - 200); allWidth < span-0.1 || allWidth > span+0.1 {
		t.Errorf("the longest bar is %s wide, want the whole span of %v", all, span)
	}
	if ratio := allWidth / hardWidth; ratio < 7.4 || ratio > 7.9 {
		t.Errorf("the bar of 23 tasks is %s wide and the bar of 3 tasks %s, want 23 to 3", all, hard)
	}
}

// TestIntegrationCodingbenchConditions compares two recorded runs that
// differ in one condition.
func TestIntegrationCodingbenchConditions(t *testing.T) {
	for _, labels := range []string{"one", "1|2|3|4|5|6"} {
		runNames := "a,b"
		if strings.Count(labels, "|") == 5 {
			runNames = "a,b,c,d,e,f"
		}
		out, err := codingbenchRun(t, "-mode", "conditions", "-run", "cond", "-compare", runNames, "-labels", labels, "-runs", t.TempDir())
		if err == nil || !strings.Contains(out, "-labels one label per run") {
			t.Errorf("-compare %s -labels %s: %v\n%s", runNames, labels, err, out)
		}
	}
	dir := t.TempDir()
	const typed, plain = "fix-bug-const-not-supported", "fix-bug-greeting-typo"
	runs := func(solved bool) []fixtureRun {
		first := fixtureRun{task: typed, tier: "easy", category: "fix-bug", repeat: 1, solved: solved, rounds: []fixtureRound{{seconds: 1}}}
		if !solved {
			first.note = "not solved: cx a.cx printed 'one\ntwo', want 'one'"
		}
		return []fixtureRun{
			first,
			{task: typed, tier: "easy", category: "fix-bug", repeat: 2, solved: true, rounds: []fixtureRound{{seconds: 1}, {seconds: 1}}},
			{task: plain, tier: "easy", category: "fix-bug", repeat: 1, solved: true, rounds: make([]fixtureRound, 6)},
			{task: plain, tier: "easy", category: "fix-bug", repeat: 2, solved: true, rounds: make([]fixtureRound, 3)},
		}
	}
	recordedRunWrite(t, dir, "small", "claude-haiku-5-5", 2, 2, runs(false))
	recordedRunWrite(t, dir, "large", "claude-haiku-5-5", 2, 2, runs(true))
	recordedRunWrite(t, dir, "single", "claude-haiku-5-5", 1, 2, runs(true))
	browser := browserFake(t)
	out, err := codingbenchRun(t, "-mode", "conditions", "-dir", "..", "-run", "cond", "-compare", "small,large", "-labels", "small|large", "-runs", dir, "-browser", browser)
	if err != nil {
		t.Fatalf("conditions: %v\n%s", err, out)
	}
	markdown := fileRead(t, filepath.Join(dir, "cond.conditions.md"))
	for _, want := range []string{
		"a task counts as solved when 2 of its runs solved it",
		"| small | 4 | 3 | 3.00 (2) |",
		"| const-not-supported | fix-bug-const-not-supported | femtoclaw 1 of 2 | none |",
		"| small | femtoclaw | fix-bug-const-not-supported | 1 | not solved: cx a.cx printed 'one / two', want 'one' |",
	} {
		if !strings.Contains(markdown, want) {
			t.Errorf("the conditions page lacks %q:\n%s", want, markdown)
		}
	}
	if strings.Contains(markdown, " | fix-bug-greeting-typo | ") || strings.Contains(markdown, "| large | femtoclaw | fix-bug") {
		t.Errorf("a task with no error type or a solved run is listed:\n%s", markdown)
	}
	out, err = codingbenchRun(t, "-mode", "conditions", "-dir", "..", "-run", "vary", "-compare", "small,single", "-labels", "a|b", "-vary", "model", "-runs", dir, "-browser", browser)
	if err != nil {
		t.Fatalf("conditions with different passes: %v\n%s", err, out)
	}
	if markdown := fileRead(t, filepath.Join(dir, "vary.conditions.md")); !strings.Contains(markdown, "2 for a, 1 for b") {
		t.Errorf("the page does not name the passes of each condition:\n%s", markdown)
	}
}

// TestFunctionalTaskUserRequestText reads the message of every task of the
// repository, which ends with the CX reference and says what a CX program
// is, and the message of a scripted run, in which the calls of
// solution.json are the calls of each agent's own tools.
func TestFunctionalTaskUserRequestText(t *testing.T) {
	c := config{root: ".."}
	reference := fileRead(t, filepath.Join("..", "codingbench-cx", taskReference))
	entries, err := os.ReadDir("../codingbench-cx")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		name, found := strings.CutSuffix(e.Name(), ".prompt.txt")
		if !found {
			continue
		}
		message, err := taskUserRequestText(&c, name, "femtoclaw")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(message, strings.TrimSpace(reference)) {
			t.Errorf("%s: the message does not end with the CX reference", name)
		}
		if !strings.Contains(message, `"package main" with a "func main()"`) {
			t.Errorf("%s: the message does not say a program is package main with func main", name)
		}
	}

	root := t.TempDir()
	filesWrite(t, filepath.Join(root, "codingbench-cx"), map[string]string{
		taskReference:         "REFERENCE\n",
		"demo.prompt.txt":     "Fix it.\n",
		"demo.solution.json":  `[[{"tool":"list_dir","input":{}}],[{"tool":"edit_file","input":{"path":"/spiffs/a.cx","old_string":"a","new_string":"b"}},{"tool":"write_file","input":{"path":"/spiffs/b.cx","content":"x"}},{"tool":"read_file","input":{"path":"/spiffs/a.cx"}}],[{"tool":"say","input":"done"}]]`,
		"other.prompt.txt":    "Fix it.\n",
		"other.solution.json": `[[{"tool":"cron_add","input":{}}]]`,
	})
	scripted := config{root: root, scripted: true}
	for agent, want := range map[string]string{
		"femtoclaw": `[[tool list_dir {}]] [[then]] [[tool edit_file {"path":"/spiffs/a.cx","old_string":"a","new_string":"b"}]] [[tool write_file {"path":"/spiffs/b.cx","content":"x"}]] [[tool read_file {"path":"/spiffs/a.cx"}]] [[then]] [[say done]]`,
		agentPi:     `[[tool ls {"path":"/spiffs"}]] [[then]] [[tool edit {"edits":[{"newText":"b","oldText":"a"}],"path":"/spiffs/a.cx"}]] [[tool write {"content":"x","path":"/spiffs/b.cx"}]] [[tool read {"path":"/spiffs/a.cx"}]] [[then]] [[say done]]`,
	} {
		message, err := taskUserRequestText(&scripted, "demo", agent)
		if err != nil || message != "Fix it.\n\nREFERENCE "+want {
			t.Errorf("%s: message %q, %v", agent, message, err)
		}
	}
	if _, err := taskUserRequestText(&scripted, "other", agentPi); err == nil {
		t.Error("cron_add has no pi tool, the message was made anyway")
	}
}

// TestIntegrationCodingbenchRecordPiEvents records scripted runs of pi with
// a stand-in for bubblewrap that prints the JSON events of pi, and reads the
// report and the events each run kept.
func TestIntegrationCodingbenchRecordPiEvents(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("pi needs node")
	}
	cx := realCX(t).cx
	piDir := t.TempDir()
	filesWrite(t, piDir, map[string]string{"node_modules/.bin/pi": ""})
	bwrap := filepath.Join(t.TempDir(), "bwrap")
	if err := os.WriteFile(bwrap, []byte("#!/bin/sh\ncat \"$FAKE_EVENTS\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	const final = `{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"CHANGED: a.cx\nTESTS: not-run\nRESULT: pass"}],"stopReason":"stop"}}`
	for _, tc := range []struct {
		name, events, report, summary string
		kept                          []string
		dropped                       string
	}{
		{"final reply", `{"type":"session","version":3}
{"type":"message_end","message":{"role":"assistant","content":[{"type":"text","text":"Next."},{"type":"toolCall","id":"x"}],"stopReason":"toolUse"}}
{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"CH"}}
` + final + "\n{\"type\":\"agent_end\",\"messages\":[]}\n", "CHANGED: a.cx\nTESTS: not-run\nRESULT: pass\n", "exit=0", []string{"agent_end", "session"}, "message_update"},
		{"error", `{"type":"message_end","message":{"role":"assistant","content":[],"stopReason":"error","errorMessage":"429"}}` + "\n", "\n", "exit=1", nil, ""},
		{"no events", "", "\n", "exit=0", nil, ""},
		{"not json", "not json\n", "\n", "exit=0", nil, ""},
		{"no message", `{"type":"agent_end"}` + "\n", "\n", "exit=0", nil, ""},
		{"content is text", `{"type":"message_end","message":{"role":"assistant","content":"x"}}` + "\n", "\n", "exit=0", nil, ""},
	} {
		events := filepath.Join(t.TempDir(), "events.txt")
		if err := os.WriteFile(events, []byte(tc.events), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Setenv("FAKE_EVENTS", events)
		runs := t.TempDir()
		out, err := codingbenchRun(t, "-mode", "record", "-scripted", "-run", "pi", "-runs", runs, "-dir", "..", "-cx", cx, "-backendstore", toolsBinary(t, "backendstore"),
			"-tasks", "write-program-hello", "-agents", "pi", "-pi", piDir, "-bwrap", bwrap)
		if err != nil {
			t.Fatalf("%s: %v\n%s", tc.name, err, out)
		}
		if got := fileRead(t, filepath.Join(runs, "pi.pi.write-program-hello.report.txt")); got != tc.report {
			t.Errorf("%s: report %q, want %q", tc.name, got, tc.report)
		}
		if got := fileRead(t, filepath.Join(runs, "pi.pi.write-program-hello.summary.txt")); !strings.Contains(got, tc.summary) {
			t.Errorf("%s: summary %q lacks %s", tc.name, got, tc.summary)
		}
		kept := fileRead(t, filepath.Join(runs, "pi.pi.write-program-hello.output.txt"))
		for _, want := range tc.kept {
			if !strings.Contains(kept, want) {
				t.Errorf("%s: the kept events lack %s", tc.name, want)
			}
		}
		if tc.dropped != "" && strings.Contains(kept, tc.dropped) {
			t.Errorf("%s: the kept events hold %s", tc.name, tc.dropped)
		}
	}
}

// TestIntegrationCodingbenchReplayPiTape replays hand made tapes of pi, with
// the replies and requests a model and pi could send, and reads which files
// the replay rebuilds, what it counts and whether it refuses.
func TestIntegrationCodingbenchReplayPiTape(t *testing.T) {
	cx := realCX(t).cx
	const program = "package main\n\nimport \"sys/string\"\n\nfunc main() {\n\tstring.PrintLine(%q)\n}\n"
	reply := func(blocks string) string {
		return "net-reply\t200\t" + agenttrace.TapeEscape(`{"content":[`+blocks+`]}`)
	}
	request := func(results string) string {
		return "net-request\turl\t" + agenttrace.TapeEscape(`{"messages":[{"role":"user","content":[`+results+`]}]}`)
	}
	use := func(id, name, input string) string {
		return fmt.Sprintf(`{"type":"tool_use","id":%q,"name":%q,"input":%s}`, id, name, input)
	}
	written := func(path string, text string) string { return fmt.Sprintf(`{"path":%q,"content":%q}`, path, text) }
	good := fmt.Sprintf(program, "hello")
	const ok = `{"type":"tool_result","tool_use_id":"%s","content":"ok"}`
	tapeOf := func(lines ...string) string { return request("") + "\n" + strings.Join(lines, "\n") + "\n" }
	for _, tc := range []struct {
		name, check, report, tape string
		solved                    string
		status                    string
		turns, calls              int
	}{
		{"an errored write is skipped", "files\t.\thello.cx\ncontains\thello.cx\thello", "",
			tapeOf(reply(use("t1", "write", written("hello.cx", good))+","+use("t3", "write", written("/spiffs/c.cx", "c"))),
				request(fmt.Sprintf(ok, "t1")+`,{"type":"tool_result","tool_use_id":"t3","content":"denied","is_error":true}`), reply(`{"type":"text","text":"done"}`)),
			"yes", "PASS", 2, 2},
		{"an edit of a list of edits", "contains\thello.cx\tPrintLine(\"hello\")\nlacks\thello.cx\tHelo", "",
			tapeOf(reply(use("t1", "write", written("/spiffs/hello.cx", fmt.Sprintf(program, "Helo")))+","+
				use("t2", "edit", `{"path":"/spiffs/hello.cx","edits":[{"oldText":"Helo","newText":"hello"}]}`)), request("")),
			"yes", "PASS", 2, 2},
		{"an edit with the text at the top level", "contains\thello.cx\t\"hello\"", "",
			tapeOf(reply(use("t1", "write", written("/spiffs/hello.cx", fmt.Sprintf(program, "Helo")))+","+
				use("t2", "edit", `{"path":"/spiffs/hello.cx","oldText":"Helo","newText":"hello"}`)), request("")),
			"yes", "PASS", 2, 2},
		{"a write to the private tmp of pi", "files\t.\thello.cx", "",
			tapeOf(reply(use("t1", "write", written("hello.cx", good))+","+use("t2", "write", written("/tmp/x", "x"))), request("")),
			"yes", "PASS", 2, 2},
		{"a write outside spiffs", "files\t.\thello.cx", "",
			tapeOf(reply(use("t1", "write", written("/etc/x", "x"))), request("")), "no", "FAIL", 0, 0},
		{"an edit of a missing file", "files\t.\thello.cx", "",
			tapeOf(reply(use("t1", "edit", `{"path":"/spiffs/none.cx","edits":[{"oldText":"x","newText":"y"}]}`)), request("")), "no", "FAIL", 0, 0},
		{"a check call is a test run", "report\t\t", "CHANGED: none\nTESTS: ran\nRESULT: pass",
			tapeOf(reply(use("t1", "check", `{}`)), request("")), "yes", "PASS", 2, 1},
		{"a read is no test run", "report\t\t", "CHANGED: none\nTESTS: not-run\nRESULT: pass",
			tapeOf(reply(use("t1", "read", `{"path":"a"}`)), request("")), "yes", "PASS", 2, 1},
		{"a tool run record is no test run", "report\t\t", "CHANGED: none\nTESTS: not-run\nRESULT: pass",
			tapeOf(reply(`{"type":"text","text":"x"}`), "tool-run\trun_cx\t{}\tout", request("")), "yes", "PASS", 2, 0},
	} {
		runs := t.TempDir()
		root := t.TempDir()
		filesWrite(t, filepath.Join(root, "codingbench-cx"), map[string]string{
			"demo.meta.txt": "tier\teasy\ncategory\twrite-program\nnetwork\tno\n", "demo.prompt.txt": "Go.\n", "demo.check.txt": tc.check + "\n", taskReference: "REFERENCE\n",
		})
		filesWrite(t, runs, map[string]string{
			"pi.run.txt":             "scripted\ttrue\nrepeats\t1\npasses\t1\nagents\tpi\ntasks\tdemo\n",
			"pi.pi.demo.tape.txt":    tc.tape,
			"pi.pi.demo.report.txt":  tc.report,
			"pi.pi.demo.summary.txt": "solved=" + tc.solved + " exit=0\n",
			"pi.pi.demo.output.txt":  "",
			"pi.results.md":          "",
			"pi.metrics.tsv":         "",
		})
		status := filepath.Join(t.TempDir(), "status.txt")
		out, _ := codingbenchRun(t, "-mode", "replay", "-run", "pi", "-runs", runs, "-dir", root, "-cx", cx, "-backendstore", toolsBinary(t, "backendstore"), "-status", status)
		line := fileRead(t, status)
		if !strings.Contains(line, "\t"+tc.status+"\t") {
			t.Errorf("%s: status %q, want %s\n%s", tc.name, line, tc.status, out)
			continue
		}
		if tc.status == "PASS" {
			want := fmt.Sprintf("| demo | easy | write-program | no | pi | 1 | %s | - | %d | %d |", tc.solved, tc.turns, tc.calls)
			if !strings.Contains(out, want) {
				t.Errorf("%s: the table lacks %q:\n%s", tc.name, want, out)
			}
		}
	}
}

// TestIntegrationCodingbenchRecordCost records a live run of cx-agent
// against a provider that answers with the usage of every kind of token, and
// wants the cost of the run at the list price of the model each reply names,
// and the record to stop when a reply names a model with no price.
func TestIntegrationCodingbenchRecordCost(t *testing.T) {
	cx := realCX(t).cx
	var model atomic.Value
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		fmt.Fprintf(w, `{"id":"i","type":"message","role":"assistant","model":%q,"content":[{"type":"text","text":"hi"}],"stop_reason":"end_turn","usage":{"input_tokens":1000000,"output_tokens":1000000,"cache_creation_input_tokens":1000000,"cache_read_input_tokens":1000000}}`, model.Load())
	}))
	defer provider.Close()
	for _, tc := range []struct{ reply, want string }{
		{"claude-haiku-5-5", "cost_usd=0.735000"},
		{"claude-haiku-5-5-20261101", "cost_usd=0.735000"},
		{"unknown-model", `no price for model "unknown-model"`},
	} {
		model.Store(tc.reply)
		runs := t.TempDir()
		out, err := codingbenchRun(t, "-mode", "record", "-run", "live", "-runs", runs, "-dir", "..", "-cx", cx, "-backendstore", toolsBinary(t, "backendstore"),
			"-tasks", "write-program-hello", "-agents", "cx-agent", "-upstream", provider.URL+"/v1/messages", "-api-key-env", "", "-model", "claude-haiku-5-5", "-max-cost-usd", "5")
		if strings.HasPrefix(tc.want, "cost_usd") {
			if err != nil {
				t.Fatalf("%s: %v\n%s", tc.reply, err, out)
			}
			if got := fileRead(t, filepath.Join(runs, "live.cx-agent.write-program-hello.summary.txt")); !strings.Contains(got, tc.want) {
				t.Errorf("%s: summary %q lacks %s", tc.reply, got, tc.want)
			}
			continue
		}
		if err == nil || !strings.Contains(out, tc.want) {
			t.Errorf("%s: %v\n%s", tc.reply, err, out)
		}
	}
}

// TestIntegrationCodingbenchRejudgePortTape judges hand made tapes of a CX
// port again and reads the files each rebuilds, which come from the writes on
// the tape that succeeded, and the refusal of a write outside /spiffs.
func TestIntegrationCodingbenchRejudgePortTape(t *testing.T) {
	cx := realCX(t).cx
	for _, tc := range []struct {
		name, tape string
		files      map[string]string
		fails      bool
	}{
		{"writes that succeeded", strings.Join([]string{
			"file-write\t/spiffs/a.cx\tfirst\tok",
			"file-write\t/spiffs/sub/b.cx\tline\\none\\n\tok",
			"file-write\t/spiffs/a.cx\tsecond\tok",
			"file-write\t/spiffs/c.cx\tnever\tfailed",
			"dir-create\t/spiffs/made\tok",
			"file-write\t/spiffs/made/d.cx\tthird\tok",
			"dir-create\t/spiffs/made\tfailed: File exists",
			"file-write\t/spiffs/no/e.cx\tnever\tfailed: No such file or directory",
			"file-write\t/spiffs/sessions/tg_1.jsonl\t{}\tok",
			"file-read\t/spiffs/a.cx\tfound\tsecond",
		}, "\n"), map[string]string{"a.cx": "second", "sub/b.cx": "line\none\n", "made/d.cx": "third"}, false},
		{"a write outside spiffs", "file-write\t/spiffs/../x\tx\tok", nil, true},
	} {
		root, runs, keep := t.TempDir(), t.TempDir(), t.TempDir()
		filesWrite(t, filepath.Join(root, "codingbench-cx"), map[string]string{
			"demo.meta.txt": "tier\teasy\ncategory\twrite-program\nnetwork\tno\n", "demo.prompt.txt": "Go.\n", "demo.check.txt": "contains\ta.cx\tsecond\n", taskReference: "REFERENCE\n",
		})
		filesWrite(t, runs, map[string]string{
			"port.run.txt":                    "scripted\ttrue\nrepeats\t1\npasses\t1\nagents\tfemtoclaw\ntasks\tdemo\n",
			"port.femtoclaw.demo.tape.txt":    tc.tape + "\n",
			"port.femtoclaw.demo.summary.txt": "solved=" + map[bool]string{true: "no", false: "yes"}[tc.fails] + " exit=0\n",
		})
		out, err := codingbenchRun(t, "-mode", "rejudge", "-run", "port", "-runs", runs, "-dir", root, "-cx", cx, "-backendstore", toolsBinary(t, "backendstore"), "-keep", keep)
		if tc.fails {
			if err == nil || !strings.Contains(out, "outside") {
				t.Errorf("%s: %v\n%s", tc.name, err, out)
			}
			continue
		}
		if err != nil || !strings.Contains(out, "0 of 1 runs changed their verdict") {
			t.Fatalf("%s: %v\n%s", tc.name, err, out)
		}
		got := treeRead(t, filepath.Join(keep, "femtoclaw.demo.repeat-1"))
		for name := range got {
			if _, wanted := tc.files[name]; !wanted {
				t.Errorf("%s: the rebuilt files hold %s", tc.name, name)
			}
		}
		for name, want := range tc.files {
			if got[name] != want {
				t.Errorf("%s: %s holds %q, want %q", tc.name, name, got[name], want)
			}
		}
	}
}

// TestIntegrationSolutionJudge judges the solution of a task, which applies
// its calls to the starting files, and refuses a call that cannot apply.
func TestIntegrationSolutionJudge(t *testing.T) {
	root := t.TempDir()
	filesWrite(t, filepath.Join(root, "codingbench-cx"), map[string]string{
		"demo.spiffs+a.cx": "one two",
		"demo.check.txt":   "equals\ta.cx\tone 2\nequals\tlib/b.cx\tb\n",
	})
	c := &config{root: root}
	for _, tc := range []struct {
		name, solution, check string
		solved                bool
		err                   bool
	}{
		{"edit write and say", `[[{"tool":"list_dir","input":{}}],[{"tool":"edit_file","input":{"path":"/spiffs/a.cx","old_string":"two","new_string":"2"}},{"tool":"mkdir","input":{"path":"/spiffs/lib"}},{"tool":"write_file","input":{"path":"/spiffs/lib/b.cx","content":"b"}}],[{"tool":"say","input":"done"}]]`, "", true, false},
		{"a write into a missing directory", `[[{"tool":"write_file","input":{"path":"/spiffs/lib/b.cx","content":"b"}}]]`, "", false, true},
		{"a run_cx step is a test run", `[[{"tool":"run_cx","input":{"files":["/spiffs/a.cx"]}}],[{"tool":"say","input":"CHANGED: none\nTESTS: ran\nRESULT: pass"}]]`, "report\t\t\n", true, false},
		{"a text that is not there", `[[{"tool":"edit_file","input":{"path":"/spiffs/a.cx","old_string":"three","new_string":"3"}}]]`, "", false, true},
		{"a write outside spiffs", `[[{"tool":"write_file","input":{"path":"/spiffs/../x","content":"x"}}]]`, "", false, true},
		{"a tool it has no use for", `[[{"tool":"delete_file","input":{"path":"/spiffs/a.cx"}}]]`, "", false, true},
	} {
		check := tc.check
		if check == "" {
			check = "equals\ta.cx\tone 2\nequals\tlib/b.cx\tb\n"
		}
		filesWrite(t, filepath.Join(root, "codingbench-cx"), map[string]string{"demo.solution.json": tc.solution, "demo.check.txt": check})
		solved, note, err := solutionJudge(c, "demo", "solution.json")
		if (err != nil) != tc.err || (solved == "yes") != tc.solved {
			t.Errorf("%s: solved %s %s, %v", tc.name, solved, note, err)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "x")); err == nil {
		t.Error("a write left /spiffs")
	}
}
