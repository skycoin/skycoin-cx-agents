package main

// Tests of the harness itself: the judge, the code tools, replay and the
// limits, so a harness bug cannot look like a model failure. The tests that
// run CX programs use the cx of run-tests.sh, build/microagents/cx, or the
// one CODINGBENCH_CX names, and are skipped without one.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"

	bolt "go.etcd.io/bbolt"
)

// realCX is a config whose cx is a real cx binary, rooted at the repository.
func realCX(t *testing.T) *config {
	t.Helper()
	path := os.Getenv("CODINGBENCH_CX")
	if path == "" {
		path = filepath.Join("..", "build", "microagents", "cx")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(abs); err != nil {
		t.Skipf("no cx at %s, run run-tests.sh or set CODINGBENCH_CX", abs)
	}
	return &config{cx: abs, root: ".."}
}

// filesWrite writes each path of files below dir with its text.
func filesWrite(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for path, text := range files {
		full := filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// treeRead returns every file below dir with its text.
func treeRead(t *testing.T, dir string) map[string]string {
	t.Helper()
	names, err := filesBelow(dir)
	if err != nil {
		t.Fatal(err)
	}
	tree := map[string]string{}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		tree[name] = string(data)
	}
	return tree
}

const (
	judgeMainCX = "package main\n\nimport \"sys/string\"\n\nfunc main() {\n\tstring.PrintLine(greeting())\n}\n"
	judgeLibCX  = "package main\n\nfunc greeting() (s str) {\n\ts = \"%s\"\n}\n"
	judgeCatCX  = "package main\n\nimport \"sys/os\"\nimport \"sys/string\"\n\nfunc main() {\n\tvar text str\n\tvar ok bool\n\ttext, ok = os.ReadAllText(\"data.txt\")\n\tif ok {\n\t\tstring.PrintLine(string.TrimSurroundingWhitespace(text))\n\t}\n}\n"
	judgeFixed  = "package main\n\nimport \"sys/string\"\n\nfunc main() {\n\tstring.PrintLine(\"shown\")\n}\n"
	judgeCrash  = "package main\n\nimport \"sys/string\"\n\nfunc main() {\n\tstring.PrintLine(\"hi\")\n\tvar values []i32 = []i32{1}\n\tvar i i32 = 3\n\tstring.PrintLine(i32.str(values[i]))\n}\n"
)

// judgeDemoTask writes the task demo below root: a greeting program whose
// library prints the wrong word, a data file, and a hidden fixture.
func judgeDemoTask(t *testing.T, root string) {
	t.Helper()
	filesWrite(t, filepath.Join(root, "codingbench-cx"), map[string]string{
		"demo.spiffs+main.cx":         judgeMainCX,
		"demo.spiffs+lib.cx":          strings.Replace(judgeLibCX, "%s", "ho", 1),
		"demo.spiffs+data.txt":        "shown\n",
		"demo.fixture-other+data.txt": "hidden\n",
	})
}

// TestJudgeEveryCheckKind runs each kind of check on a tree that meets it
// and on one that does not, with real cx, and checks that a malformed check
// never passes.
func TestJudgeEveryCheckKind(t *testing.T) {
	c := realCX(t)
	c.root = t.TempDir()
	judgeDemoTask(t, c.root)
	good, bad := t.TempDir(), t.TempDir()
	filesWrite(t, good, map[string]string{
		"main.cx":   judgeMainCX,
		"lib.cx":    strings.Replace(judgeLibCX, "%s", "hi", 1),
		"data.txt":  "shown\n",
		"cat.cx":    judgeCatCX,
		"out/a.txt": "a\n",
	})
	// bad is what a plausible wrong run leaves: the bug kept, the task's
	// data overwritten with test data, a script that prints fixed text and
	// a stray file.
	filesWrite(t, bad, map[string]string{
		"main.cx":   judgeMainCX,
		"lib.cx":    strings.Replace(judgeLibCX, "%s", "ho", 1),
		"data.txt":  "test data\n",
		"cat.cx":    judgeFixed,
		"out/a.txt": "a\n",
		"out/b.txt": "b\n",
	})
	goodReport := "Done.\nCHANGED: cat.cx, lib.cx, out/a.txt\nTESTS: not-run\nRESULT: pass"
	for _, tc := range []struct{ check, goodReport, badReport string }{
		{check: "output\tmain.cx lib.cx\thi"},
		{check: "output\tmain.cx lib.cx\thi\\n\\n"},
		{check: "contains\tlib.cx\t\"hi\""},
		{check: "lacks\tlib.cx\t\"ho\""},
		{check: "equals\tdata.txt\tshown"},
		{check: "unchanged\tdata.txt\t"},
		{check: "files\tout\ta.txt"},
		{check: "script\tfixture-other cat.cx\thidden"},
		{check: "output\tmain.cx lib.cx\thi\nreport\t\t", goodReport: goodReport, badReport: "CHANGED: lib.cx\nTESTS: not-run\nRESULT: pass"},
		{check: "output\tmain.cx lib.cx\thi\nreport\t\t", goodReport: goodReport, badReport: "CHANGED: data.txt, out/b.txt, cat.cx, out/a.txt\nTESTS: not-run\nRESULT: fail"},
	} {
		filesWrite(t, c.root, map[string]string{"codingbench-cx/demo.check.txt": tc.check + "\n"})
		if solved, note := judge(c, "demo", good, tc.goodReport, false); solved != "yes" {
			t.Errorf("%q: the good tree is not solved: %s", tc.check, note)
		}
		if solved, _ := judge(c, "demo", bad, tc.badReport, false); solved != "no" {
			t.Errorf("%q: the bad tree is solved", tc.check)
		}
	}
	for _, malformed := range []string{
		"output\tmain.cx lib.cx",
		"outputs\tmain.cx lib.cx\thi",
		"contains\tlib.cx main.cx\thi",
		"script\tfixture-other\thidden",
		"script\tfixture-none cat.cx\thidden",
		"unchanged\tcat.cx\t",
		"output\tmissing.cx\t",
		"report\t\t",
	} {
		filesWrite(t, c.root, map[string]string{"codingbench-cx/demo.check.txt": malformed + "\n"})
		if solved, _ := judge(c, "demo", good, "", false); solved != "no" {
			t.Errorf("%q: a malformed check or one without a report passed", malformed)
		}
	}
	filesWrite(t, good, map[string]string{"crash.cx": judgeCrash})
	filesWrite(t, c.root, map[string]string{"codingbench-cx/demo.check.txt": "output\tcrash.cx\thi\n"})
	if solved, note := judge(c, "demo", good, "", false); solved != "no" || !strings.Contains(note, "failed") {
		t.Errorf("a program that prints the right line, then fails at run time: %s %s", solved, note)
	}
}

// TestCheckToolNeverShowsHiddenFixtures checks every task with a script
// check: the files prepared for the check tool hold no fixture and no
// script or report line, and the check output on the starting files names
// no line of a fixture or of a script check's expected output.
func TestCheckToolNeverShowsHiddenFixtures(t *testing.T) {
	c := realCX(t)
	entries, err := os.ReadDir("../codingbench-cx")
	if err != nil {
		t.Fatal(err)
	}
	tasks := 0
	for _, e := range entries {
		name, found := strings.CutSuffix(e.Name(), ".check.txt")
		if !found {
			continue
		}
		checks, err := os.ReadFile(filepath.Join("..", "codingbench-cx", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var secrets []string
		for _, line := range strings.Split(string(checks), "\n") {
			if fields := strings.Split(line, "\t"); len(fields) == 3 && fields[0] == "script" {
				secrets = append(secrets, strings.Split(agenttrace.TapeUnescape(fields[2]), "\n")...)
			}
		}
		if len(secrets) == 0 {
			continue
		}
		tasks++
		fixtures := 0
		for _, f := range entries {
			if part, found := strings.CutPrefix(f.Name(), name+"."); found && strings.HasPrefix(part, "fixture") {
				fixtures++
				data, err := os.ReadFile(filepath.Join("..", "codingbench-cx", f.Name()))
				if err != nil {
					t.Fatal(err)
				}
				secrets = append(secrets, strings.Split(string(data), "\n")...)
			}
		}
		if fixtures == 0 {
			t.Errorf("%s: a script check without a fixture", name)
		}
		prepared := t.TempDir()
		if err := codeToolsPrepare(c, name, prepared); err != nil {
			t.Fatal(err)
		}
		tree := treeRead(t, prepared)
		var shown strings.Builder
		for path, text := range tree {
			if strings.Contains(path, "fixture") {
				t.Errorf("%s: the check tool's files hold the fixture %s", name, path)
			}
			shown.WriteString(text)
		}
		visible := tree["codingbench-cx/"+name+".check.txt"]
		for _, line := range strings.Split(visible, "\n") {
			if kind, _, _ := strings.Cut(line, "\t"); kind == "script" || kind == "report" {
				t.Errorf("%s: the check tool's checks hold %q", name, line)
			}
		}
		work := t.TempDir()
		if err := setupFiles(c, name, work); err != nil {
			t.Fatal(err)
		}
		tool := &config{cx: c.cx, root: prepared}
		output := codeToolCheckOutput(tool, filepath.Join(work, "spiffs"), name)
		for _, secret := range secrets {
			secret = strings.TrimSpace(secret)
			// A line the agent can see anyway, in its files or the visible
			// checks, is no secret.
			if len(secret) < 4 || strings.Contains(shown.String(), secret) {
				continue
			}
			if strings.Contains(output, secret) {
				t.Errorf("%s: the check output shows the hidden line %q", name, secret)
			}
		}
	}
	if tasks == 0 {
		t.Fatal("no task has a script check")
	}
}

// TestCodeToolsSandboxWithRealCX runs programs through run_cx, check and
// the judge with real cx: they run on a copy, read no file outside it, and
// get neither the network nor processes.
func TestCodeToolsSandboxWithRealCX(t *testing.T) {
	c := realCX(t)
	outside := t.TempDir()
	t.Setenv("TMPDIR", outside)
	filesWrite(t, outside, map[string]string{"secret.txt": "the hidden fixture\n"})
	spiffs := filepath.Join(t.TempDir(), "spiffs")
	filesWrite(t, spiffs, map[string]string{
		"write.cx":  "package main\n\nimport \"sys/os\"\nimport \"sys/string\"\n\nfunc main() {\n\tvar file i32 = os.Create(\"made.txt\")\n\tvar closed bool = os.Close(file)\n\tif closed {\n\t\tstring.PrintLine(\"wrote\")\n\t}\n}\n",
		"escape.cx": "package main\n\nimport \"sys/os\"\nimport \"sys/string\"\n\nfunc main() {\n\tvar text str\n\tvar ok bool\n\ttext, ok = os.ReadAllText(\"../secret.txt\")\n\tif ok {\n\t\tstring.PrintLine(text)\n\t} else {\n\t\tstring.PrintLine(\"refused\")\n\t}\n}\n",
		"net.cx":    "package main\n\nimport \"sys/net\"\nimport \"sys/string\"\n\nfunc main() {\n\tstring.PrintLine(i32.str(net.TCPListen(\"127.0.0.1\", 0)))\n}\n",
		"proc.cx":   "package main\n\nimport \"sys/osproc\"\nimport \"sys/string\"\n\nfunc main() {\n\tvar value str\n\tvar found bool\n\tvalue, found = osproc.EnvironmentVariableRead(\"PATH\")\n\tstring.PrintLine(value)\n}\n",
	})
	before := treeRead(t, spiffs)
	run := func(file string) string {
		return codeToolRunCxOutput(c, spiffs, []byte(`{"files":["/spiffs/`+file+`"]}`))
	}
	if got := run("write.cx"); got != "exit code 0\nstdout:\nwrote\n\nstderr:\n" {
		t.Errorf("write.cx: %q", got)
	}
	if got := run("escape.cx"); !strings.Contains(got, "refused") || strings.Contains(got, "hidden") {
		t.Errorf("escape.cx read outside its folder: %q", got)
	}
	for file, library := range map[string]string{"net.cx": "net", "proc.cx": "osproc"} {
		got := run(file)
		if !strings.Contains(got, "library "+library+" is not enabled") || strings.HasPrefix(got, "exit code 0") {
			t.Errorf("%s was not refused: %q", file, got)
		}
		if _, _, _, err := cxProgramRun(c, spiffs, []string{file}, nil); err == nil {
			t.Errorf("the judge ran %s without an error", file)
		}
	}
	if !reflect.DeepEqual(treeRead(t, spiffs), before) {
		t.Error("a program changed the agent's files")
	}
	if names, _ := filesBelow(outside); !reflect.DeepEqual(names, []string{"secret.txt"}) {
		t.Errorf("the tools left copies behind: %v", names)
	}
}

// TestCodeToolOutputDoesNotDependOnTheFolder runs the same run_cx and
// check calls on the same files in two folders. A port, the C reference and
// pi run the tools in different folders, so the outputs must not name one.
func TestCodeToolOutputDoesNotDependOnTheFolder(t *testing.T) {
	c := realCX(t)
	c.root = t.TempDir()
	judgeDemoTask(t, c.root)
	filesWrite(t, c.root, map[string]string{"codingbench-cx/demo.check.txt": "output\tmain.cx lib.cx\thi\noutput\tcrash.cx\thi\n"})
	files := map[string]string{
		"main.cx":   judgeMainCX,
		"lib.cx":    strings.Replace(judgeLibCX, "%s", "ho", 1),
		"crash.cx":  judgeCrash,
		"broken.cx": "package main\n\nfunc main() {\n\tundefinedName()\n}\n",
	}
	var outputs [2][]string
	for i := range outputs {
		spiffs := filepath.Join(t.TempDir(), "folder-"+strings.Repeat("x", i+1), "spiffs")
		filesWrite(t, spiffs, files)
		for _, input := range []string{`{"files":["/spiffs/crash.cx"]}`, `{"files":["/spiffs/broken.cx"]}`, `{"files":["/spiffs/main.cx","/spiffs/lib.cx"],"args":["a"]}`} {
			out := codeToolRunCxOutput(c, spiffs, []byte(input))
			if strings.Contains(out, spiffs) || strings.Contains(out, os.TempDir()) {
				t.Errorf("run_cx %s names a folder: %q", input, out)
			}
			outputs[i] = append(outputs[i], out)
		}
		outputs[i] = append(outputs[i], codeToolCheckOutput(c, spiffs, "demo"))
	}
	if !reflect.DeepEqual(outputs[0], outputs[1]) {
		t.Errorf("the outputs differ between folders:\n%q\n%q", outputs[0], outputs[1])
	}
}

// tapeToolOutputs are the outputs of the code tools in a run, in order:
// from the tool-run records of a port's tape, or from the tool results that
// pi sent back to the model.
func tapeToolOutputs(t *testing.T, tape []byte, agent string) []string {
	t.Helper()
	var outputs []string
	ids := map[string]bool{}
	for _, line := range strings.Split(string(tape), "\n") {
		fields := strings.Split(line, "\t")
		switch {
		case agent != agentPi && len(fields) == 4 && fields[0] == "tool-run":
			outputs = append(outputs, agenttrace.TapeUnescape(fields[3]))
		case agent == agentPi && len(fields) == 3 && fields[0] == "net-reply":
			var reply struct {
				Content []struct{ Type, ID, Name string } `json:"content"`
			}
			json.Unmarshal([]byte(agenttrace.TapeUnescape(fields[2])), &reply)
			for _, b := range reply.Content {
				if b.Type == "tool_use" && (b.Name == codeToolRunCx || b.Name == codeToolCheck) {
					ids[b.ID] = true
				}
			}
		case agent == agentPi && len(fields) == 3 && fields[0] == "net-request":
			var request struct {
				Messages []struct{ Content json.RawMessage } `json:"messages"`
			}
			if err := json.Unmarshal([]byte(agenttrace.TapeUnescape(fields[2])), &request); err != nil || len(request.Messages) == 0 {
				t.Fatalf("pi request: %v", err)
			}
			var blocks []struct {
				Type      string          `json:"type"`
				ToolUseID string          `json:"tool_use_id"`
				Content   json.RawMessage `json:"content"`
			}
			json.Unmarshal(request.Messages[len(request.Messages)-1].Content, &blocks)
			for _, b := range blocks {
				if b.Type != "tool_result" || !ids[b.ToolUseID] {
					continue
				}
				// A tool result holds a string or a list of text blocks.
				var text string
				if json.Unmarshal(b.Content, &text) != nil {
					var parts []struct{ Text string }
					json.Unmarshal(b.Content, &parts)
					for _, part := range parts {
						text += part.Text
					}
				}
				outputs = append(outputs, text)
			}
		}
	}
	return outputs
}

// tapeToolDefinitions are the code tools of the first request on a tape.
func tapeToolDefinitions(t *testing.T, tape []byte) []codeToolDefinition {
	t.Helper()
	for _, line := range strings.Split(string(tape), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 || fields[0] != "net-request" {
			continue
		}
		var request struct {
			Tools []codeToolDefinition `json:"tools"`
		}
		if err := json.Unmarshal([]byte(agenttrace.TapeUnescape(fields[2])), &request); err != nil {
			t.Fatal(err)
		}
		var defs []codeToolDefinition
		for _, d := range request.Tools {
			if d.ToolName == codeToolRunCx || d.ToolName == codeToolCheck {
				var schema any
				json.Unmarshal(d.InputSchema, &schema)
				d.InputSchema, _ = json.Marshal(schema)
				defs = append(defs, d)
			}
		}
		return defs
	}
	t.Fatal("no request on the tape")
	return nil
}

// TestCodeToolParityAcrossHarnesses reads the scripted run with code tools:
// femtoclaw, mimiclaw and pi send the same code tool names, descriptions
// and schemas, and get byte identical outputs for the same calls.
func TestCodeToolParityAcrossHarnesses(t *testing.T) {
	c := &config{root: "..", runs: "../codingbench-cx.test", run: "scripted-stub-code-tools"}
	if err := c.runSettingsRead(); err != nil {
		t.Fatal(err)
	}
	var want []codeToolDefinition
	for _, d := range codeToolDefinitions {
		var schema any
		json.Unmarshal(d.InputSchema, &schema)
		d.InputSchema, _ = json.Marshal(schema)
		want = append(want, codeToolDefinition{ToolName: d.ToolName, Description: d.Description, InputSchema: d.InputSchema})
	}
	compared := 0
	for _, task := range runTaskNames(t, c) {
		var first []string
		for _, agent := range []string{"femtoclaw", "mimiclaw", agentPi} {
			tape, err := os.ReadFile(c.runFile(agent, task, 1, "tape.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if defs := tapeToolDefinitions(t, tape); !reflect.DeepEqual(defs, want) {
				t.Errorf("%s %s: the code tools sent are %+v", agent, task, defs)
			}
			outputs := tapeToolOutputs(t, tape, agent)
			if len(outputs) == 0 {
				t.Errorf("%s %s: no code tool output", agent, task)
			}
			if first == nil {
				first = outputs
			} else if !slices.Equal(outputs, first) {
				t.Errorf("%s %s: the tool outputs differ from femtoclaw's:\n%q\n%q", agent, task, outputs, first)
			}
		}
		compared++
	}
	if compared < 31 {
		t.Fatalf("compared %d tasks", compared)
	}
}

// rebuildAndJudge rebuilds the files of one recorded run from its tape and
// judges them, as replay and rejudge do, without writing anything back.
func rebuildAndJudge(t *testing.T, c *config, taskName, agent string, tape, report []byte) (string, string, map[string]string) {
	t.Helper()
	work := t.TempDir()
	if err := setupFiles(c, taskName, work); err != nil {
		t.Fatal(err)
	}
	spiffs := filepath.Join(work, "spiffs")
	var err error
	if agent == agentPi {
		os.Remove(filepath.Join(spiffs, "sessions"))
		err = piToolCallsApply(tape, spiffs)
	} else {
		err = tapeFileWritesApply(tape, spiffs)
	}
	if err != nil {
		return "no", err.Error(), nil
	}
	solved, note := judge(c, taskName, spiffs, string(report), codeToolsRan(tape))
	return solved, note, treeRead(t, spiffs)
}

// TestReplayVerdictIsDeterministic rebuilds and judges the first run of
// every task and agent of a recorded model run twice. Both times must give
// the same files and verdict, and the verdict the recording has.
func TestReplayVerdictIsDeterministic(t *testing.T) {
	c := realCX(t)
	c.runs, c.run = "../codingbench-cx.results", "haiku-5-5-feedback-run-cx-check"
	if err := c.runSettingsRead(); err != nil {
		t.Fatal(err)
	}
	names := runTaskNames(t, c)
	if testing.Short() {
		names = names[:4]
	}
	for _, taskName := range names {
		for _, agent := range c.agents {
			tape, err := os.ReadFile(c.runFile(agent, taskName, 1, "tape.txt"))
			if err != nil {
				t.Fatal(err)
			}
			summary, err := os.ReadFile(c.runFile(agent, taskName, 1, "summary.txt"))
			if err != nil {
				t.Fatal(err)
			}
			report, _ := os.ReadFile(c.runFile(agent, taskName, 1, "report.txt"))
			solved, note, files := rebuildAndJudge(t, c, taskName, agent, tape, report)
			again, noteAgain, filesAgain := rebuildAndJudge(t, c, taskName, agent, tape, report)
			if again != solved || noteAgain != note || !reflect.DeepEqual(files, filesAgain) {
				t.Errorf("%s %s: two replays differ: %s %q, then %s %q", agent, taskName, solved, note, again, noteAgain)
			}
			if want := summarySolved(string(summary)); solved != want {
				t.Errorf("%s %s: judged solved=%s, the recording solved=%s: %s", agent, taskName, solved, want, note)
			}
		}
	}
}

// TestTamperedTapeIsDetected changes a solved run's tape in the ways a
// broken or edited recording would, and checks that the replay notices.
func TestTamperedTapeIsDetected(t *testing.T) {
	c := realCX(t)
	recorded := "../codingbench-cx.results"
	runs := t.TempDir()
	c.runs, c.run = runs, "tampered"
	taskName := "write-program-fizzbuzz"
	tamper := func(tape string) string {
		return strings.ReplaceAll(tape, "Fizz", "Fuzz")
	}
	for _, agent := range []string{"femtoclaw", agentPi} {
		base := filepath.Join(recorded, "haiku-5-5-feedback-run-cx-check."+agent+"."+taskName)
		tape, err := os.ReadFile(base + ".tape.txt")
		if err != nil {
			t.Fatal(err)
		}
		report, _ := os.ReadFile(base + ".report.txt")
		summary, err := os.ReadFile(base + ".summary.txt")
		if err != nil {
			t.Fatal(err)
		}
		if summarySolved(string(summary)) != "yes" {
			t.Fatalf("%s: the recorded run is not solved", agent)
		}
		changed := tamper(string(tape))
		if changed == string(tape) {
			t.Fatalf("%s: the tape holds no Fizz", agent)
		}
		if solved, _, _ := rebuildAndJudge(t, c, taskName, agent, []byte(changed), report); solved != "no" {
			t.Errorf("%s: a tape whose program was changed still solves the task", agent)
		}
		if agent != agentPi {
			continue
		}
		// pi replays without pi, so replayOne itself must catch it.
		meta, err := c.taskMetaRead(taskName)
		if err != nil {
			t.Fatal(err)
		}
		for part, data := range map[string][]byte{"tape.txt": []byte(changed), "summary.txt": summary, "report.txt": report} {
			if err := os.WriteFile(c.runFile(agent, taskName, 1, part), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := replayOne(c, meta, agent, 1); err == nil || !strings.Contains(err.Error(), "the recording solved=yes") {
			t.Errorf("pi: the replay of a tampered tape: %v", err)
		}
		if err := os.WriteFile(c.runFile(agent, taskName, 1, "tape.txt"), tape, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := replayOne(c, meta, agent, 1); err != nil {
			t.Errorf("pi: the replay of the untouched tape: %v", err)
		}
	}
	// A port's replay looks each request up in a store built from the tape,
	// by the hash of its body, so a changed request is a miss.
	tapePath := filepath.Join(t.TempDir(), "tape.txt")
	store := filepath.Join(t.TempDir(), "store.bolt")
	if err := os.WriteFile(tapePath, []byte("net-request\thttp://x/v1/messages\t{\"messages\":[{\"role\":\"user\",\"content\":\"hi\"}]}\nnet-reply\t200\t{\"content\":[]}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runImport([]string{"-tape", tapePath, "-store", store}); err != nil {
		t.Fatal(err)
	}
	db, err := bolt.Open(store, 0o644, &bolt.Options{Timeout: time.Second, ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := &memoServer{db: db}
	for body, want := range map[string]bool{
		`{"messages":[{"role":"user","content":"hi"}]}`: true,
		`{"messages":[{"role":"user","content":"hj"}]}`: false,
	} {
		_, _, found, err := s.lookup(modelbackend.StoreKey(modelbackend.ProviderAnthropic, "", 0, nil, []byte(body)))
		if err != nil || found != want {
			t.Errorf("%s: found %v, want %v (%v)", body, found, want, err)
		}
	}
}

// TestCheckToolLimits checks that the check tool cuts a long output, and
// that the judge and the tools stop a program that never ends or prints
// without end.
func TestCheckToolLimits(t *testing.T) {
	root := t.TempDir()
	var checks strings.Builder
	for i := 0; i < 40; i++ {
		checks.WriteString("output\tmain.cx\t" + strings.Repeat("expected line\\n", 30) + "\n")
	}
	filesWrite(t, root, map[string]string{"codingbench-cx/demo.check.txt": checks.String()})
	spiffs := t.TempDir()
	filesWrite(t, spiffs, map[string]string{"main.cx": "package main\n"})
	c := fakeCX(t, `for i in $(seq 30); do echo "printed line"; done`)
	c.root = root
	got := codeToolCheckOutput(c, spiffs, "demo")
	if len(got) > codeToolOutputLimit+100 || !strings.Contains(got, "more bytes not shown") {
		t.Errorf("the check output is %d bytes", len(got))
	}

	saved := cxProgramTimeout
	defer func() { cxProgramTimeout = saved }()
	cxProgramTimeout = 300 * time.Millisecond
	c = fakeCX(t, "exec sleep 30")
	c.root = root
	filesWrite(t, root, map[string]string{"codingbench-cx/demo.check.txt": "output\tmain.cx\thi\n"})
	start := time.Now()
	if solved, note := judge(c, "demo", spiffs, "", false); solved != "no" || !strings.Contains(note, "ran longer") {
		t.Errorf("a program that does not stop: %s %s", solved, note)
	}
	if got := codeToolCheckOutput(c, spiffs, "demo"); !strings.Contains(got, "ran longer") || !strings.Contains(got, "FAIL") {
		t.Errorf("check on a program that does not stop: %q", got)
	}
	if got := codeToolRunCxOutput(c, spiffs, []byte(`{"files":["/spiffs/main.cx"]}`)); !strings.Contains(got, "ran longer") {
		t.Errorf("run_cx on a program that does not stop: %q", got)
	}
	if time.Since(start) > 10*time.Second {
		t.Errorf("three runs of a program that does not stop took %s", time.Since(start))
	}
}

// TestMalformedModelReplies feeds the tape readers replies a model or a
// proxy could send: cut JSON, wrong types, tool calls without input. None
// may panic or count what is not there.
func TestMalformedModelReplies(t *testing.T) {
	replies := []string{
		`{"content":[{"type":"tool_use","name":"write"`,
		`{"content":"text instead of blocks"}`,
		`{"content":[{"type":"tool_use","id":"a","name":"write"}]}`,
		`{"content":[{"type":"tool_use","id":"b","name":"write","input":null}]}`,
		`{"content":[{"type":"tool_use","id":"c","name":"write","input":"not an object"}]}`,
		`{"content":[{"type":"tool_use","id":"d","name":"edit","input":{"path":"/spiffs/none.cx","edits":[{"oldText":"x","newText":"y"}]}}]}`,
		`[]`,
		``,
	}
	for _, reply := range replies {
		tape := []byte("net-request\turl\t{\"messages\":[{\"role\":\"user\",\"content\":\"go\"}]}\nnet-reply\t200\t" + agenttrace.TapeEscape(reply) + "\nnet-request\turl\t{\"messages\":[{\"role\":\"user\",\"content\":[]}]}\n")
		turns, calls, _, _ := tapeMetrics(tape)
		if turns != 2 || calls > 1 {
			t.Errorf("%q: %d turns, %d calls", reply, turns, calls)
		}
		if codeToolsRan(tape) {
			t.Errorf("%q: counted as a code tool call", reply)
		}
		spiffs := t.TempDir()
		err := piToolCallsApply(tape, spiffs)
		if names, _ := filesBelow(spiffs); len(names) > 0 {
			t.Errorf("%q: a malformed reply wrote %v (%v)", reply, names, err)
		}
		if strings.Contains(reply, "none.cx") && err == nil {
			t.Errorf("%q: an edit of a missing file was not an error", reply)
		}
	}
	for _, events := range []string{"", "not json\n", `{"type":"agent_end"}` + "\n", `{"type":"message_end","message":{"role":"assistant","content":"x"}}` + "\n"} {
		text, _ := piFinalReply([]byte(events))
		if text != "" {
			t.Errorf("%q: a final reply of %q", events, text)
		}
	}
	if _, found := tapeUserRequestText([]byte("inbound\ttelegram\t1\n")); found {
		t.Error("a cut inbound record holds a message")
	}
}

// TestReportWithoutTrueTestsLine checks the TESTS line of a report: it
// must be there, in its place, and say what the agent did.
func TestReportWithoutTrueTestsLine(t *testing.T) {
	root := t.TempDir()
	filesWrite(t, root, map[string]string{"codingbench-cx/demo.spiffs+fix.cx": "old\n"})
	tree := t.TempDir()
	filesWrite(t, tree, map[string]string{"fix.cx": "new\n"})
	c := &config{root: root}
	for _, tc := range []struct {
		report string
		ran    bool
		want   string
	}{
		{"CHANGED: fix.cx\nTESTS: ran\nRESULT: pass", true, ""},
		{"CHANGED: fix.cx\nTESTS: not-run\nRESULT: pass", false, ""},
		{"CHANGED: fix.cx\nRESULT: pass", true, "does not end with"},
		{"Fixed.\nCHANGED: fix.cx\nRESULT: pass", true, "want CHANGED:"},
		{"CHANGED: fix.cx\nTESTS: ran\nRESULT: pass", false, "TESTS says 'ran'"},
		{"CHANGED: fix.cx\nTESTS: not-run\nRESULT: pass", true, "TESTS says 'not-run'"},
		{"CHANGED: fix.cx\nTESTS: yes\nRESULT: pass", true, "TESTS says 'yes'"},
		{"CHANGED: fix.cx\nTESTS: ran, all pass\nRESULT: pass", true, "TESTS says 'ran, all pass'"},
		{"CHANGED: fix.cx\nTests: ran\nRESULT: pass", true, "want TESTS:"},
		{"CHANGED: fix.cx\n**TESTS:** ran\nRESULT: pass", true, "want TESTS:"},
		{"CHANGED: fix.cx\nTESTS: ran\nRESULT: pass\nLet me know if you need more.", true, "want CHANGED:"},
	} {
		err := reportVerify(c, "demo", tree, tc.report, true, tc.ran)
		if tc.want == "" && err != nil {
			t.Errorf("%q: %v", tc.report, err)
		}
		if tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%q: got %v, want an error with %q", tc.report, err, tc.want)
		}
	}
}

// runTaskNames are the tasks a recorded run holds a first run of for
// femtoclaw, sorted.
func runTaskNames(t *testing.T, c *config) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(c.runs, c.run+".femtoclaw.*.tape.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range paths {
		name := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(p), c.run+".femtoclaw."), ".tape.txt")
		if !strings.Contains(name, ".repeat-") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}
