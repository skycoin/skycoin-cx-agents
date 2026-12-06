package main

// The code tools let an agent test its work: run_cx compiles and runs CX
// files and check runs the checks of the task the agent may see. The ports,
// the C references and pi all reach them through one command,
//
//	backendstore tool -name run_cx|check -input FILE -cx CX -spiffs DIR -checks DIR -task TASK
//
// which prints the tool's output. The ports record each output on their
// tape as a tool-run record, so a replay runs no cx. Both tools work on a
// copy of the files, so a program cannot change what the agent left.
// backendstore tool -describe -tools LIST prints the definitions as JSON for
// pi's extension, the same names, descriptions and schemas the ports send.

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
)

const (
	codeToolRunCx = "run_cx"
	codeToolCheck = "check"
)

// codeToolDefinition is a code tool as the model sees it. The CX ports and
// the C references hold the same strings, see TestFunctionalCodeToolDefinitionsInPorts.
type codeToolDefinition struct {
	ToolName    string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
	PromptLine  string          `json:"-"`
}

var codeToolDefinitions = []codeToolDefinition{
	{
		ToolName:    codeToolRunCx,
		Description: "Compile and run CX files with cx and return the exit code, standard output and standard error. The program runs in a copy of /spiffs, so files it writes are discarded.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"files":{"type":"array","items":{"type":"string"},"description":"CX files to run together, each a path starting with /spiffs/"},"args":{"type":"array","items":{"type":"string"},"description":"Optional arguments for the program"}},"required":["files"]}`),
		PromptLine:  "- run_cx: Compile and run CX files on SPIFFS and get their output.\n",
	},
	{
		ToolName:    codeToolCheck,
		Description: "Run the checks of the task on the files in /spiffs and return PASS or FAIL for each, with the difference when a program prints the wrong text.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{},"required":[]}`),
		PromptLine:  "- check: Run the task's checks on the files on SPIFFS.\n",
	},
}

// codeToolOutputLimit keeps a tool output below the 8 KB tool output buffer
// of the agents (TOOL_OUTPUT_SIZE in agent_loop.c), so no agent cuts it.
const codeToolOutputLimit = 7000

// codeToolsParse checks a comma separated list of code tools.
func codeToolsParse(list string) ([]string, error) {
	if list == "" {
		return nil, nil
	}
	names := strings.Split(list, ",")
	for _, toolName := range names {
		if toolName != codeToolRunCx && toolName != codeToolCheck {
			return nil, fmt.Errorf("unknown code tool %q, want %s or %s", toolName, codeToolRunCx, codeToolCheck)
		}
	}
	return names, nil
}

// runTool is backendstore tool.
func runTool(args []string) error {
	fs := flag.NewFlagSet("tool", flag.ContinueOnError)
	toolName := fs.String("name", "", "tool to run, run_cx or check")
	inputFile := fs.String("input", "", "file holding the tool input JSON")
	cx := fs.String("cx", "", "cx binary")
	spiffs := fs.String("spiffs", "spiffs", "folder of the agent's files, its /spiffs")
	checks := fs.String("checks", "", "folder holding codingbench-cx/TASK.check.txt with the checks the agent may see")
	taskName := fs.String("task", "", "task whose checks check runs")
	describe := fs.Bool("describe", false, "print the definitions of -tools as JSON and stop")
	toolList := fs.String("tools", "run_cx,check", "describe: the code tools to print")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *describe {
		names, err := codeToolsParse(*toolList)
		if err != nil {
			return err
		}
		var defs []codeToolDefinition
		for _, d := range codeToolDefinitions {
			if slices.Contains(names, d.ToolName) {
				defs = append(defs, d)
			}
		}
		definitionsJSONBytes, err := json.Marshal(defs)
		if err != nil {
			return err
		}
		fmt.Println(string(definitionsJSONBytes))
		return nil
	}
	input, err := os.ReadFile(*inputFile)
	if err != nil {
		return err
	}
	c := &config{cx: *cx, root: *checks}
	var output string
	switch *toolName {
	case codeToolRunCx:
		output = codeToolRunCxOutput(c, *spiffs, input)
	case codeToolCheck:
		output = codeToolCheckOutput(c, *spiffs, *taskName)
	default:
		return fmt.Errorf("unknown tool %q", *toolName)
	}
	_, err = os.Stdout.WriteString(output)
	return err
}

// codeToolRunCxOutput runs the files of a run_cx input in a copy of spiffs.
func codeToolRunCxOutput(c *config, spiffs string, input []byte) string {
	var args struct {
		Files []string `json:"files"`
		Args  []string `json:"args"`
	}
	if err := json.Unmarshal(input, &args); err != nil {
		return "Error: run_cx takes {\"files\": [...], \"args\": [...]}: " + err.Error()
	}
	if len(args.Files) == 0 {
		return "Error: run_cx needs at least one file in files"
	}
	var files []string
	for _, f := range args.Files {
		rel, err := codeToolPath(f)
		if err != nil {
			return "Error: " + err.Error()
		}
		if strings.HasPrefix(rel, "-") {
			return "Error: " + f + " starts with -, which cx would read as a flag"
		}
		files = append(files, rel)
	}
	copyDir, err := codeToolCopy(spiffs)
	if err != nil {
		return "Error: " + err.Error()
	}
	defer os.RemoveAll(copyDir)
	for i, f := range files {
		if _, err := os.Stat(filepath.Join(copyDir, f)); err != nil {
			return "Error: " + args.Files[i] + " does not exist"
		}
	}
	stdout, stderr, exit, runErr := cxProgramRun(c, copyDir, files, args.Args)
	if runErr != nil && stderr == "" {
		stderr = runErr.Error()
	}
	return textCut(fmt.Sprintf("exit code %d\nstdout:\n%s\nstderr:\n%s", exit, textCut(stdout, 4000), textCut(stderr, 2500)), codeToolOutputLimit)
}

// codeToolPath turns an agent path below /spiffs into a path relative to it.
func codeToolPath(path string) (string, error) {
	rel, found := strings.CutPrefix(path, "/spiffs/")
	clean := filepath.Clean(filepath.FromSlash(rel))
	if !found || rel == "" || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s is not a file below /spiffs/", path)
	}
	return clean, nil
}

// codeToolCopy copies spiffs to a new folder that the caller removes.
func codeToolCopy(spiffs string) (string, error) {
	dir, err := os.MkdirTemp("", "codingbench-tool-")
	if err != nil {
		return "", err
	}
	if err := os.CopyFS(dir, os.DirFS(spiffs)); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

// codeToolCheckOutput runs the checks of task the agent may see on a copy
// of spiffs, each one on its own. A script check, which runs the program on
// files the agent never saw, and the report check are left out and never
// named, so the output says nothing about them.
func codeToolCheckOutput(c *config, spiffs, taskName string) string {
	checkFileBytes, err := os.ReadFile(c.taskFile(taskName, "check.txt"))
	if err != nil {
		return "Error: check is not available for this task"
	}
	lines := codeToolVisibleChecks(string(checkFileBytes))
	if len(lines) == 0 {
		return "Error: this task has no checks to run"
	}
	copyDir, err := codeToolCopy(spiffs)
	if err != nil {
		return "Error: " + err.Error()
	}
	defer os.RemoveAll(copyDir)
	var b strings.Builder
	passed := 0
	for i, line := range lines {
		fields := strings.Split(line, "\t")
		title := strings.TrimSpace(fields[0] + " " + fields[1])
		if fields[0] == "contains" || fields[0] == "lacks" {
			title += " '" + agenttrace.TapeUnescape(fields[2]) + "'"
		}
		err := codeToolCheckRun(c, taskName, copyDir, line, fields)
		if err == nil {
			passed++
			fmt.Fprintf(&b, "check %d of %d, %s: PASS\n", i+1, len(lines), title)
			continue
		}
		fmt.Fprintf(&b, "check %d of %d, %s: FAIL\n%s\n", i+1, len(lines), title, err.Error())
	}
	fmt.Fprintf(&b, "%d of %d checks pass", passed, len(lines))
	return textCut(b.String(), codeToolOutputLimit)
}

// codeToolVisibleChecks are the lines of a check.txt the check tool runs.
func codeToolVisibleChecks(checks string) []string {
	var lines []string
	for _, line := range strings.Split(strings.TrimRight(checks, "\n"), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 || fields[0] == "script" || fields[0] == "report" {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

// codeToolCheckRun runs one check. An output check that prints the wrong
// text explains it as a line diff, the others as the judge does.
func codeToolCheckRun(c *config, taskName, tree, line string, fields []string) error {
	if fields[0] != "output" {
		return checkRun(c, taskName, tree, line, fields)
	}
	files := strings.Fields(fields[1])
	for _, f := range files {
		if _, err := os.Stat(filepath.Join(tree, f)); err != nil {
			return fmt.Errorf("%s is missing", f)
		}
	}
	want := strings.TrimRight(agenttrace.TapeUnescape(fields[2]), "\n")
	stdout, stderr, exit, err := cxProgramRun(c, tree, files, nil)
	if err != nil {
		detail := textCut(stderr, 2000)
		if detail == "" {
			detail = err.Error()
		}
		return fmt.Errorf("cx %s failed with exit code %d:\n%s", strings.Join(files, " "), exit, detail)
	}
	got := strings.TrimRight(stdout, "\n")
	if got == want {
		return nil
	}
	return errors.New("the output differs, - is expected and + is printed:\n" + textCut(lineDiff(want, got), 2500))
}

// lineDiff compares two texts line by line, marking each differing line of
// want with - and of got with +.
func lineDiff(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	var b strings.Builder
	for i := 0; i < max(len(w), len(g)); i++ {
		switch {
		case i < len(w) && i < len(g) && w[i] == g[i]:
			fmt.Fprintf(&b, "  %s\n", w[i])
		default:
			if i < len(w) {
				fmt.Fprintf(&b, "- %s\n", w[i])
			}
			if i < len(g) {
				fmt.Fprintf(&b, "+ %s\n", g[i])
			}
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// textCut keeps the first limit bytes of s, cut at a character boundary,
// and says how many it left out.
func textCut(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return fmt.Sprintf("%s\n[%d more bytes not shown]", s[:cut], len(s)-cut)
}

// codeToolsPrepare writes dir/codingbench-cx with the visible checks of
// task and its starting files, all the check tool reads. The fixtures of
// script checks stay out, so neither the agent nor its tools can see them.
func codeToolsPrepare(c *config, taskName, dir string) error {
	tasks := filepath.Join(dir, "codingbench-cx")
	if err := os.MkdirAll(tasks, 0o755); err != nil {
		return err
	}
	checkFileBytes, err := os.ReadFile(c.taskFile(taskName, "check.txt"))
	if err != nil {
		return err
	}
	visible := strings.Join(codeToolVisibleChecks(string(checkFileBytes)), "\n") + "\n"
	if err := os.WriteFile(filepath.Join(tasks, taskName+".check.txt"), []byte(visible), 0o644); err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(c.root, "codingbench-cx"))
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), taskName+".spiffs+") {
			continue
		}
		taskFileBytes, err := os.ReadFile(filepath.Join(c.root, "codingbench-cx", e.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(tasks, e.Name()), taskFileBytes, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// codeToolsRan says whether the model called run_cx or check in a run, from
// the tool calls of the replies on its tape.
func codeToolsRan(tape []byte) bool {
	for _, line := range strings.Split(string(tape), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 || fields[0] != "net-reply" {
			continue
		}
		var reply struct {
			Content []struct {
				Type string `json:"type"`
				Name string `json:"name"`
			} `json:"content"`
		}
		if json.Unmarshal([]byte(agenttrace.TapeUnescape(fields[2])), &reply) != nil {
			continue
		}
		for _, block := range reply.Content {
			if block.Type == "tool_use" && (block.Name == codeToolRunCx || block.Name == codeToolCheck) {
				return true
			}
		}
	}
	return false
}

// codeToolsCommand prepares work/checks for task and returns the command a
// port runs its code tools with, plus -name and -input. osproc splits a
// command at spaces, so no path in it may hold one.
func (c *config) codeToolsCommand(taskName, work, spiffs, checks string) (string, error) {
	if err := codeToolsPrepare(c, taskName, filepath.Join(work, checks)); err != nil {
		return "", err
	}
	backendstore, err := filepath.Abs(c.backendstore)
	if err != nil {
		return "", err
	}
	cx, err := filepath.Abs(c.cx)
	if err != nil {
		return "", err
	}
	words := []string{backendstore, "tool", "-cx", cx, "-spiffs", spiffs, "-checks", checks, "-task", taskName}
	for _, w := range words {
		if strings.ContainsAny(w, " \t\n'\"") {
			return "", fmt.Errorf("the code tools cannot run from %q, a path with a space or quote", w)
		}
	}
	return strings.Join(words, " "), nil
}

// codeToolsEnv tells the C reference harness which code tools to register.
func codeToolsEnv(tools []string) []string {
	if len(tools) == 0 {
		return nil
	}
	return []string{"CODE_TOOLS=" + strings.Join(tools, ",")}
}

// codeToolsScriptedStep is the step a scripted run with code tools adds to
// a solution: run_cx on the files of the task's first output check and
// check. It comes before a closing say step, whose report then says the
// agent ran the program.
func codeToolsScriptedStep(c *config, taskName string, steps [][]toolCall) ([][]toolCall, error) {
	checkFileBytes, err := os.ReadFile(c.taskFile(taskName, "check.txt"))
	if err != nil {
		return nil, err
	}
	var step []toolCall
	for _, line := range strings.Split(string(checkFileBytes), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 || fields[0] != "output" || !slices.Contains(c.codeTools, codeToolRunCx) {
			continue
		}
		var files []string
		for _, f := range strings.Fields(fields[1]) {
			files = append(files, "/spiffs/"+f)
		}
		input, err := json.Marshal(map[string][]string{"files": files})
		if err != nil {
			return nil, err
		}
		step = append(step, toolCall{ToolName: codeToolRunCx, Input: input})
		break
	}
	if slices.Contains(c.codeTools, codeToolCheck) {
		step = append(step, toolCall{ToolName: codeToolCheck, Input: json.RawMessage(`{}`)})
	}
	if len(step) == 0 {
		return steps, nil
	}
	at := len(steps)
	if at > 0 && len(steps[at-1]) == 1 && steps[at-1][0].ToolName == "say" {
		at--
		var say string
		if err := json.Unmarshal(steps[at][0].Input, &say); err != nil {
			return nil, err
		}
		ran, err := json.Marshal(strings.Replace(say, "TESTS: not-run", "TESTS: ran", 1))
		if err != nil {
			return nil, err
		}
		steps[at] = []toolCall{{ToolName: "say", Input: ran}}
	}
	return slices.Insert(steps, at, step), nil
}

// piCodeToolsArgs are the bubblewrap arguments that give pi the code tools:
// the backend, cx, the checks pi may see and the extension, all read only
// below /code-tools, and the environment the extension reads.
func (c *config) piCodeToolsArgs(taskName, work string) ([]string, error) {
	checks := filepath.Join(work, "code-tools")
	if err := codeToolsPrepare(c, taskName, checks); err != nil {
		return nil, err
	}
	var args []string
	for _, bind := range [][2]string{
		{c.backendstore, "/code-tools/backendstore"},
		{c.cx, "/code-tools/cx"},
		{checks, "/code-tools/checks"},
		{filepath.Join(c.root, "microagents-cx.tools", "pi-code-tools.js"), "/code-tools/pi-code-tools.js"},
	} {
		source, err := filepath.Abs(bind[0])
		if err != nil {
			return nil, err
		}
		args = append(args, "--ro-bind", source, bind[1])
	}
	command := "/code-tools/backendstore tool -cx /code-tools/cx -spiffs /spiffs -checks /code-tools/checks -task " + taskName
	return append(args, "--setenv", "CODE_TOOLS", strings.Join(c.codeTools, ","), "--setenv", "CODE_TOOLS_COMMAND", command), nil
}
