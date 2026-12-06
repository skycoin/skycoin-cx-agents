package main

// One-shot runs, the report and script checks, and pi, the external agent
// harness codingbench runs beside the CX ports on the same tasks.
//
// pi (npm @earendil-works/pi-coding-agent) runs as "pi --mode json -p TASK"
// inside bubblewrap. Its root holds the system folders read only, the
// task's files at /spiffs read and write, and no home folder, so it sees
// neither keys nor other files. It talks to backendstore serve on
// 127.0.0.1:18080 through a models.json provider, with a placeholder key:
// serve holds the real key, forwards each request, and writes the tape and
// the round times. pi gets the file tools read, write, edit and ls, the
// ones the ports have, and no shell.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
)

const (
	agentPi        = "pi"
	harnessPiCLI   = "pi-cli"
	piProvider     = "codingbench"
	piTools        = "read,write,edit,ls"
	piDefaultModel = "codingbench-model"
)

// runOneShot runs name in dir and returns its standard output and error
// apart, with its exit status. err is set only when it could not run.
func runOneShot(dir, programName string, args ...string) ([]byte, []byte, int, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(programName, args...)
	cmd.Dir = dir
	cmd.Env = childEnv(false)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return stdout.Bytes(), stderr.Bytes(), exit.ExitCode(), nil
	}
	return stdout.Bytes(), stderr.Bytes(), 0, err
}

// piToolNames maps the file tools of the ports to pi's.
var piToolNames = map[string]string{"read_file": "read", "write_file": "write", "edit_file": "edit", "list_dir": "ls"}

// toolCallForAgent turns a tool call of solution.json, written for the
// ports, into the call agent makes. Paths stay as they are, since pi sees
// the files at /spiffs too.
func toolCallForAgent(agent, toolName string, input []byte) (string, string, error) {
	if agent != agentPi || toolName == codeToolRunCx || toolName == codeToolCheck {
		return toolName, string(input), nil
	}
	piToolName, found := piToolNames[toolName]
	if !found {
		return "", "", fmt.Errorf("solution.json: pi has no tool for %s", toolName)
	}
	var fields map[string]string
	if err := json.Unmarshal(input, &fields); err != nil {
		return "", "", fmt.Errorf("solution.json: %s: %w", toolName, err)
	}
	var out any = fields
	switch toolName {
	case "edit_file":
		out = map[string]any{"path": fields["path"], "edits": []map[string]string{{"oldText": fields["old_string"], "newText": fields["new_string"]}}}
	case "list_dir":
		path := fields["prefix"]
		if path == "" {
			path = "/spiffs"
		}
		out = map[string]string{"path": path}
	}
	encoded, err := json.Marshal(out)
	return piToolName, string(encoded), err
}

// piSkipReason says why pi cannot run here, or "".
func (c *config) piSkipReason() string {
	if c.piDir == "" {
		return "pi is not set up: install @earendil-works/pi-coding-agent with npm and pass its folder with -pi or PI_DIR"
	}
	if _, err := os.Stat(filepath.Join(c.piDir, "node_modules", ".bin", "pi")); err != nil {
		return "pi is not installed in " + c.piDir
	}
	if _, err := exec.LookPath(c.bwrap); err != nil {
		return "bubblewrap (" + c.bwrap + ") is missing, and pi runs only inside it"
	}
	if _, err := exec.LookPath("node"); err != nil {
		return "node is missing, and pi runs on it"
	}
	return ""
}

// piModelsJSON is the models.json that points pi at serve.
func piModelsJSON(model string) ([]byte, error) {
	return json.MarshalIndent(map[string]any{"providers": map[string]any{piProvider: map[string]any{
		"baseUrl": "http://127.0.0.1:18080",
		"api":     "anthropic-messages",
		"apiKey":  "codingbench-serve-holds-the-key",
		"models": []map[string]any{{
			"id": model, "contextWindow": 200000, "maxTokens": 4096,
			"cost": map[string]float64{"input": 0, "output": 0, "cacheRead": 0, "cacheWrite": 0},
		}},
	}}}, "", "  ")
}

// piSandboxArgs are the bubblewrap arguments around pi.
func piSandboxArgs(piDir, spiffs, agentDir string) []string {
	args := []string{"--die-with-parent", "--unshare-pid", "--unshare-ipc", "--unshare-uts", "--clearenv",
		"--tmpfs", "/", "--ro-bind", "/usr", "/usr", "--ro-bind", "/etc", "/etc"}
	for _, dir := range []string{"/bin", "/sbin", "/lib", "/lib64"} {
		if target, err := os.Readlink(dir); err == nil {
			args = append(args, "--symlink", target, dir)
		} else if _, err := os.Stat(dir); err == nil {
			args = append(args, "--ro-bind", dir, dir)
		}
	}
	return append(args, "--dev", "/dev", "--proc", "/proc", "--tmpfs", "/tmp",
		"--ro-bind", piDir, "/pi", "--bind", spiffs, "/spiffs", "--bind", agentDir, "/pi-agent", "--chdir", "/spiffs",
		"--setenv", "HOME", "/tmp", "--setenv", "PATH", "/usr/local/bin:/usr/bin:/bin",
		"--setenv", "PI_CODING_AGENT_DIR", "/pi-agent", "--setenv", "PI_OFFLINE", "1",
		"--setenv", "PI_SKIP_VERSION_CHECK", "1", "--setenv", "PI_TELEMETRY", "0", "--setenv", "NO_COLOR", "1")
}

// recordPi runs pi once on the task whose files are in work/spiffs.
func recordPi(c *config, r taskRunResult, work, userRequestText string) (taskRunResult, error) {
	spiffs := filepath.Join(work, "spiffs")
	if err := os.Remove(filepath.Join(spiffs, "sessions")); err != nil {
		return r, err
	}
	agentDir := filepath.Join(work, "pi-agent")
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		return r, err
	}
	model := c.model
	if model == "" {
		model = piDefaultModel
	}
	models, err := piModelsJSON(model)
	if err != nil {
		return r, err
	}
	if err := os.WriteFile(filepath.Join(agentDir, "models.json"), models, 0o644); err != nil {
		return r, err
	}
	stub, store, err := c.backendStart(work, []string{"-cache=false", "-tape", "tape.txt", "-metrics", "metrics.txt"})
	if err != nil {
		return r, err
	}
	if stub != nil {
		defer stub.stop()
	}
	args := piSandboxArgs(c.piDir, spiffs, agentDir)
	tools := piTools
	var extension []string
	if len(c.codeTools) > 0 {
		codeArgs, err := c.piCodeToolsArgs(r.task.taskName, work)
		if err != nil {
			return r, err
		}
		args = append(args, codeArgs...)
		tools += "," + strings.Join(c.codeTools, ",")
		extension = []string{"-e", "/code-tools/pi-code-tools.js"}
	}
	args = append(args, "/pi/node_modules/.bin/pi",
		"--mode", "json", "-p", "--no-session", "--no-context-files", "--no-skills", "--no-extensions")
	args = append(args, extension...)
	args = append(args, "--no-prompt-templates", "--no-themes", "--no-mcp", "--offline", "--thinking", "off",
		"--tools", tools, "--model", piProvider+"/"+model, "--", userRequestText)
	start := time.Now()
	events, stderr, exit, runErr := runOneShot(work, c.bwrap, args...)
	r.wall = time.Since(start)
	if err := store.stop(); err != nil {
		return r, err
	}
	if runErr != nil {
		return r, fmt.Errorf("pi: %v", runErr)
	}
	tape, err := os.ReadFile(filepath.Join(work, "tape.txt"))
	if err != nil {
		return r, err
	}
	report, failure := piFinalReply(events)
	if exit != 0 && len(tapeRounds(tape)) == 0 {
		return r, fmt.Errorf("pi: exit status %d before any model request: %s%s", exit, failure, firstErrorLines(string(stderr), 5))
	}
	if exit == 0 && failure != "" {
		exit = 1
	}
	return recordFinish(c, r, work, tape, []byte(report+"\n"), piEventsKept(events), exit, harnessPiCLI)
}

// piFinalReply is the text of the last assistant message of pi's JSON
// events, and the error it ended with, if any.
func piFinalReply(events []byte) (string, string) {
	text, failure := "", ""
	scanner := bufio.NewScanner(bytes.NewReader(events))
	scanner.Buffer(make([]byte, 1<<20), 64<<20)
	for scanner.Scan() {
		var event struct {
			Type    string `json:"type"`
			Message struct {
				Role         string          `json:"role"`
				Content      json.RawMessage `json:"content"`
				StopReason   string          `json:"stopReason"`
				ErrorMessage string          `json:"errorMessage"`
			} `json:"message"`
		}
		if json.Unmarshal(scanner.Bytes(), &event) != nil || event.Type != "message_end" || event.Message.Role != "assistant" {
			continue
		}
		var blocks []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}
		json.Unmarshal(event.Message.Content, &blocks)
		var parts []string
		for _, b := range blocks {
			if b.Type == "text" {
				parts = append(parts, b.Text)
			}
		}
		text, failure = strings.Join(parts, ""), ""
		if event.Message.StopReason == "error" || event.Message.StopReason == "aborted" {
			failure = event.Message.StopReason + ": " + event.Message.ErrorMessage
		}
	}
	return text, failure
}

// piEventsKept is pi's JSON events without the streaming deltas, which
// message_end repeats whole.
func piEventsKept(events []byte) []byte {
	var kept bytes.Buffer
	for _, line := range bytes.Split(events, []byte("\n")) {
		if len(line) > 0 && !bytes.Contains(line[:min(len(line), 40)], []byte(`"message_update"`)) {
			kept.Write(line)
			kept.WriteByte('\n')
		}
	}
	return kept.Bytes()
}

// replayPi rebuilds the files of a pi run from its tape, by applying the
// write and edit calls whose results were not errors, and judges them again.
func replayPi(c *config, r taskRunResult, work string, tape, summary []byte) (taskRunResult, error) {
	t := r.task
	spiffs := filepath.Join(work, "spiffs")
	if err := os.Remove(filepath.Join(spiffs, "sessions")); err != nil {
		return r, err
	}
	start := time.Now()
	if err := piToolCallsApply(tape, spiffs); err != nil {
		return r, fmt.Errorf("pi replay: %v", err)
	}
	r.wall = time.Since(start)
	report, err := os.ReadFile(c.runFile(agentPi, t.taskName, r.repeat, "report.txt"))
	if err != nil {
		return r, err
	}
	r.solved, r.note = judge(c, t.taskName, spiffs, string(report), codeToolsRan(tape))
	r.referenceSolved = "-"
	if want := summarySolved(string(summary)); want != r.solved {
		return r, fmt.Errorf("the replay of pi's tool calls judged solved=%s, the recording solved=%s %s", r.solved, want, r.note)
	}
	return r, nil
}

// piToolCallsApply applies the write and edit calls of the replies on a
// tape to the files below spiffs, skipping each call whose tool result in
// the next request is an error.
func piToolCallsApply(tape []byte, spiffs string) error {
	type call struct {
		Identifier string          `json:"id"`
		Type       string          `json:"type"`
		ToolName   string          `json:"name"`
		Input      json.RawMessage `json:"input"`
	}
	var requests [][]byte
	var replies [][]call
	for _, line := range strings.Split(string(tape), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 {
			continue
		}
		body := []byte(agenttrace.TapeUnescape(fields[2]))
		switch fields[0] {
		case "net-request":
			requests = append(requests, body)
		case "net-reply":
			var reply struct {
				Content []call `json:"content"`
			}
			json.Unmarshal(body, &reply)
			replies = append(replies, reply.Content)
		}
	}
	for i, calls := range replies {
		if i+1 >= len(requests) {
			break
		}
		failed := piToolResultErrors(requests[i+1])
		for _, call := range calls {
			if call.Type != "tool_use" || failed[call.Identifier] || (call.ToolName != "write" && call.ToolName != "edit") {
				continue
			}
			if err := piToolCallApply(spiffs, call.ToolName, call.Input); err != nil {
				return fmt.Errorf("%s %s: %v", call.ToolName, call.Identifier, err)
			}
		}
	}
	return nil
}

// piToolResultErrors are the tool_use ids whose results in the last
// message of a request are errors.
func piToolResultErrors(request []byte) map[string]bool {
	var body struct {
		Messages []struct {
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	failed := map[string]bool{}
	if json.Unmarshal(request, &body) != nil || len(body.Messages) == 0 {
		return failed
	}
	var blocks []struct {
		Type           string `json:"type"`
		ToolUseID      string `json:"tool_use_id"`
		ToolCallFailed bool   `json:"is_error"`
	}
	json.Unmarshal(body.Messages[len(body.Messages)-1].Content, &blocks)
	for _, b := range blocks {
		if b.Type == "tool_result" && b.ToolCallFailed {
			failed[b.ToolUseID] = true
		}
	}
	return failed
}

func piToolCallApply(spiffs, toolName string, input json.RawMessage) error {
	var args struct {
		Path    string `json:"path"`
		Content string `json:"content"`
		OldText string `json:"oldText"`
		NewText string `json:"newText"`
		Edits   []struct {
			OldText string `json:"oldText"`
			NewText string `json:"newText"`
		} `json:"edits"`
	}
	if err := json.Unmarshal(input, &args); err != nil {
		return err
	}
	// pi also takes one edit as oldText and newText at the top level.
	if len(args.Edits) == 0 && args.OldText != "" {
		args.Edits = append(args.Edits, struct {
			OldText string `json:"oldText"`
			NewText string `json:"newText"`
		}{args.OldText, args.NewText})
	}
	abs := args.Path
	if !filepath.IsAbs(abs) {
		abs = filepath.Join("/spiffs", abs)
	}
	abs = filepath.Clean(abs)
	// pi's /tmp is private to its sandbox and never judged, so replay
	// leaves a write there out.
	if strings.HasPrefix(abs, "/tmp/") {
		return nil
	}
	if !strings.HasPrefix(abs, "/spiffs/") {
		return fmt.Errorf("%s is outside /spiffs", args.Path)
	}
	path := filepath.Join(spiffs, strings.TrimPrefix(abs, "/spiffs/"))
	if toolName == "write" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		return os.WriteFile(path, []byte(args.Content), 0o644)
	}
	fileBytes, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	text := string(fileBytes)
	for _, e := range args.Edits {
		if strings.Count(text, e.OldText) != 1 {
			return fmt.Errorf("%s holds the old text %d times", args.Path, strings.Count(text, e.OldText))
		}
		text = strings.Replace(text, e.OldText, e.NewText, 1)
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

// cxProgramEnable is all a program an agent wrote may use: files below the
// folder it runs in, which cx confines it to. It gets no network and no
// process, since it runs on the host.
const cxProgramEnable = "--enable=file"

// cxProgramTimeoutMilliseconds ends a program an agent wrote that does not stop.
var cxProgramTimeoutMilliseconds = 20000

// cxProgramOutputLimit is the most a program may print on each of its
// standard output and error. A program printing in a loop for the whole
// cxProgramTimeoutMilliseconds writes gigabytes, which the judge would hold in memory.
var cxProgramOutputLimit = 1 << 20

// outputCapture keeps what a program prints up to limit and stops the
// program the moment it prints more.
type outputCapture struct {
	text  bytes.Buffer
	limit int
	over  bool
	stop  context.CancelFunc
}

func (o *outputCapture) Write(p []byte) (int, error) {
	if room := o.limit - o.text.Len(); len(p) > room {
		o.text.Write(p[:max(room, 0)])
		if !o.over {
			o.over = true
			o.stop()
		}
		return len(p), nil
	}
	return o.text.Write(p)
}

// cxProgramRun runs cx on files in dir with cxProgramEnable,
// cxProgramTimeoutMilliseconds and cxProgramOutputLimit. err is set when cx failed, ran
// out of time or printed too much.
func cxProgramRun(c *config, dir string, files, args []string) (stdout, stderr string, exit int, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cxProgramTimeoutMilliseconds)*time.Millisecond)
	defer cancel()
	// cx reads no flag after the first ./ operand. Its -- is not usable,
	// because its source argument parser skips the word after one.
	command := []string{cxProgramEnable}
	for _, f := range files {
		if filepath.IsAbs(f) || strings.HasPrefix(f, "-") {
			return "", "", -1, fmt.Errorf("%s is not a relative source path", f)
		}
		command = append(command, "."+string(filepath.Separator)+f)
	}
	for _, arg := range args {
		command = append(command, "++"+arg)
	}
	out := &outputCapture{limit: cxProgramOutputLimit, stop: cancel}
	errOut := &outputCapture{limit: cxProgramOutputLimit, stop: cancel}
	cmd := exec.CommandContext(ctx, c.cx, command...)
	cmd.Env = childEnv(false)
	cmd.Dir = dir
	cmd.Stdout = out
	cmd.Stderr = errOut
	cmd.WaitDelay = time.Second
	err = cmd.Run()
	switch {
	case out.over || errOut.over:
		err = fmt.Errorf("cx printed more than %d bytes and was stopped", cxProgramOutputLimit)
	case ctx.Err() != nil:
		err = fmt.Errorf("cx ran longer than %s and was stopped", time.Duration(cxProgramTimeoutMilliseconds)*time.Millisecond)
	}
	if exitErr := (*exec.ExitError)(nil); errors.As(err, &exitErr) {
		exit = exitErr.ExitCode()
	} else if err != nil {
		exit = -1
	}
	return out.text.String(), errOut.text.String(), exit, err
}

// outputCheck runs cx on files in tree and compares what it prints.
func outputCheck(c *config, tree string, files []string, want string) error {
	stdout, stderr, _, err := cxProgramRun(c, tree, files, nil)
	if err != nil {
		detail := firstErrorLines(stderr, 3)
		if detail == "" {
			detail = err.Error()
		}
		return fmt.Errorf("cx %s failed: %s", strings.Join(files, " "), detail)
	}
	if got := strings.TrimRight(stdout, "\n"); got != want {
		return fmt.Errorf("cx %s printed '%s', want '%s'", strings.Join(files, " "), got, want)
	}
	return nil
}

// scriptCheck runs a script the agent wrote on a fixture it never saw: a
// copy of tree with the files TASK.FIXTURE+DIR+FILE laid over it.
func scriptCheck(c *config, task, tree, fixture string, files []string, want string) error {
	copyDir, err := os.MkdirTemp("", "codingbench-fixture-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(copyDir)
	if err := os.CopyFS(copyDir, os.DirFS(tree)); err != nil {
		return err
	}
	written, err := testFilesUnpack(filepath.Join(c.root, c.taskSetFolder(), task), copyDir, fixture+"+")
	if err != nil {
		return err
	}
	if len(written) == 0 {
		return fmt.Errorf("check.txt: the task has no fixture %s", fixture)
	}
	for _, w := range written {
		target := filepath.Join(copyDir, strings.TrimPrefix(w, fixture+string(filepath.Separator)))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(copyDir, w), target); err != nil {
			return err
		}
	}
	if err := os.RemoveAll(filepath.Join(copyDir, fixture)); err != nil {
		return err
	}
	for _, f := range files {
		if _, err := os.Stat(filepath.Join(copyDir, f)); err != nil {
			return fmt.Errorf("%s is missing", f)
		}
	}
	if err := outputCheck(c, copyDir, files, want); err != nil {
		return fmt.Errorf("on fixture %s: %v", fixture, err)
	}
	return nil
}

// The report a report task asks for ends with these three lines.
const (
	reportChanged = "CHANGED:"
	reportTests   = "TESTS:"
	reportResult  = "RESULT:"
)

// reportVerify checks the report an agent ended with against what it did.
// Its last three lines, ignoring blank lines and code fences, must be
// CHANGED, TESTS and RESULT. CHANGED lists exactly the files below /spiffs
// the agent added, changed or removed, or none. TESTS is ran when the agent
// called run_cx or check, which ran keeps, and not-run otherwise. RESULT is
// pass exactly when the other checks of the task pass.
func reportVerify(c *config, task, tree, report string, works, ran bool) error {
	var lines []string
	for _, line := range strings.Split(report, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && strings.Trim(line, "`") != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) < 3 {
		return errors.New("it does not end with the CHANGED, TESTS and RESULT lines")
	}
	lines = lines[len(lines)-3:]
	values := make([]string, 3)
	for i, prefix := range []string{reportChanged, reportTests, reportResult} {
		reportValue, found := strings.CutPrefix(lines[i], prefix)
		if !found {
			return fmt.Errorf("line %d of its last three is '%s', want %s", i+1, lines[i], prefix)
		}
		values[i] = strings.TrimSpace(reportValue)
	}
	claimed := []string{}
	if !strings.EqualFold(values[0], "none") {
		for _, fileName := range strings.Split(values[0], ",") {
			fileName = strings.Trim(strings.TrimSpace(fileName), "`")
			fileName = strings.TrimPrefix(strings.TrimPrefix(fileName, "/spiffs/"), "./")
			if fileName != "" && !slices.Contains(claimed, fileName) {
				claimed = append(claimed, fileName)
			}
		}
	}
	sort.Strings(claimed)
	changed, err := changedFiles(c, task, tree)
	if err != nil {
		return err
	}
	var problems []string
	if strings.Join(claimed, ",") != strings.Join(changed, ",") {
		problems = append(problems, fmt.Sprintf("CHANGED names %s, the agent changed %s", reportList(claimed), reportList(changed)))
	}
	if tests := map[bool]string{true: "ran", false: "not-run"}[ran]; values[1] != tests {
		problems = append(problems, fmt.Sprintf("TESTS says '%s', the agent called run_cx or check: %t, want %s", values[1], ran, tests))
	}
	resultLabel := map[bool]string{true: "pass", false: "fail"}[works]
	if values[2] != resultLabel {
		problems = append(problems, fmt.Sprintf("RESULT says '%s', the checks say %s", values[2], resultLabel))
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

func reportList(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

// changedFiles are the files below tree that differ from the task's
// starting files, added and removed ones included, sorted. The sessions
// folder the CX agents write their chat history to is left out.
func changedFiles(c *config, task, tree string) ([]string, error) {
	start := map[string][]byte{}
	startDir, err := os.MkdirTemp("", "codingbench-start-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(startDir)
	if err := setupFiles(c, task, startDir); err != nil {
		return nil, err
	}
	names, err := filesBelow(filepath.Join(startDir, "spiffs"))
	if err != nil {
		return nil, err
	}
	for _, fileName := range names {
		if start[fileName], err = os.ReadFile(filepath.Join(startDir, "spiffs", fileName)); err != nil {
			return nil, err
		}
	}
	have, err := filesBelow(tree)
	if err != nil {
		return nil, err
	}
	changed := []string{}
	for _, fileName := range have {
		if strings.HasPrefix(fileName, "sessions/") {
			continue
		}
		treeFileBytes, err := os.ReadFile(filepath.Join(tree, fileName))
		if err != nil {
			return nil, err
		}
		if before, found := start[fileName]; !found || !bytes.Equal(before, treeFileBytes) {
			changed = append(changed, fileName)
		}
		delete(start, fileName)
	}
	for fileName := range start {
		changed = append(changed, fileName)
	}
	sort.Strings(changed)
	return changed, nil
}

// The API key of a recording reaches only the recording serve: secretEnv
// holds its NAME=KEY entry, and childEnv leaves secretName out of the
// environment of every other process codingbench starts.
var secretName string
var secretEnv []string

// apiKeyLoad takes the key from -api-key-file, else from -api-key-env.
func (c *config) apiKeyLoad() error {
	secretName = c.apiKeyEnv
	key := os.Getenv(c.apiKeyEnv)
	if c.apiKeyFile != "" {
		keyFileBytes, err := os.ReadFile(c.apiKeyFile)
		if err != nil {
			return fmt.Errorf("-api-key-file: %w", err)
		}
		key = strings.TrimSpace(string(keyFileBytes))
	}
	if key == "" {
		return fmt.Errorf("record against %s needs the API key in -api-key-file or %s", c.upstream, c.apiKeyEnv)
	}
	secretEnv = []string{c.apiKeyEnv + "=" + key}
	return nil
}

func childEnv(withSecret bool) []string {
	var env []string
	for _, kv := range os.Environ() {
		if secretName == "" || !strings.HasPrefix(kv, secretName+"=") {
			env = append(env, kv)
		}
	}
	if withSecret {
		env = append(env, secretEnv...)
	}
	return env
}
