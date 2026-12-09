package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// runWait polls run show until the run has no turn in its process.
func (e *e2e) runWait(id string) api.Run {
	e.t.Helper()
	deadline := time.Now().Add(120 * time.Second)
	for {
		var r api.Run
		e.json(&r, "run", "show", id)
		if !api.RunActive(r.State) {
			return r
		}
		if time.Now().After(deadline) {
			e.t.Fatalf("run %s still %s after 120 s", id, r.State)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// runStartWait starts a run and waits for its first turn.
func (e *e2e) runStartWait(args ...string) api.Run {
	e.t.Helper()
	var started api.Run
	e.json(&started, append([]string{"run", "start"}, args...)...)
	return e.runWait(started.Identifier)
}

// sendWait sends a message and waits for the turn.
func (e *e2e) sendWait(id, message string) api.Run {
	e.t.Helper()
	var sent api.RunSent
	e.json(&sent, "run", "send", id, message)
	return e.runWait(id)
}

// toolDirective is a stub directive that makes the model call a tool.
func toolDirective(tool string, input map[string]any) string {
	encoded, _ := json.Marshal(input)
	return fmt.Sprintf("[[tool %s %s]]", tool, encoded)
}

// tapeReplay replays a tape under plain cx in an empty folder and returns
// the exit code and output.
func tapeReplay(t *testing.T, cx, agent, tape, message string, codeTools []string) (int, string) {
	t.Helper()
	dir := t.TempDir()
	content, err := os.ReadFile(tape)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "tape.txt"), content, 0o600)
	// The port is NAME-cx, or tN-NAME-cx for a project folder that carries its tier.
	port := filepath.Join("..", agent+"-cx")
	if tiered, _ := filepath.Glob(filepath.Join("..", "t[0-9]*-"+agent+"-cx")); len(tiered) == 1 {
		port = tiered[0]
	}
	command := exec.Command(cx, "--enable=file,net,osproc,clock", port, "++host-calls=replay", "++recording-file=tape.txt", "++task="+message)
	if len(codeTools) > 0 {
		command.Args = append(command.Args, "++code-tools-enabled="+strings.Join(codeTools, ","))
	}
	command.Dir = dir
	if abs, err := filepath.Abs(port); err == nil {
		command.Args[2] = abs
	}
	var out, errOut bytes.Buffer
	command.Stdout = &out
	command.Stderr = &errOut
	err = command.Run()
	if exit, ok := err.(*exec.ExitError); ok {
		return exit.ExitCode(), out.String() + errOut.String()
	}
	if err != nil {
		t.Fatal(err)
	}
	return 0, out.String()
}

// The fake key of the key handling test. It is never sent anywhere: the
// backend that names it is never used by a run.
const keyFake = "sk-fake-agent-server-test-3a8f0c1d9e"

// TestIntegrationRunTurnsAndKeys is the T58b acceptance: femtoclaw against the stub
// writes a file in turn 1 and reads it back in turn 2 from its session,
// each turn's tape replays under plain cx, and no file of the data folder,
// no tape and no child environment holds the key bytes.
func TestIntegrationRunTurnsAndKeys(t *testing.T) {
	cx := cxPath(t)
	keyDir := t.TempDir()
	keyFile := filepath.Join(keyDir, "fake.key")
	os.WriteFile(keyFile, []byte(keyFake+"\n"), 0o600)
	backends := filepath.Join(keyDir, "backends.txt")
	os.WriteFile(backends, []byte("backend fake\nprovider anthropic\nupstream http://127.0.0.1:1/v1/messages\nmodel claude-haiku-5-5\nkey_file "+keyFile+"\n"), 0o600)
	t.Setenv("ANTHROPIC_API_KEY", keyFake)
	e := e2eStart(t, cx, "-backends", backends)

	var list []api.Backend
	e.json(&list, "backend", "list")
	if len(list) != 2 || list[1].BackendName != "fake" || !list[1].KeyPresent || !list[1].PricesKnown {
		t.Fatalf("backends %+v", list)
	}
	e.run("sandbox", "create", "chat")

	program := "package main\n\nimport \"sys/string\"\n\nfunc main() {\n\tvar n i32 = 0\n\tfor i := 0; i < 20000000; i++ {\n\t\tn = n + 1\n\t}\n\tstring.PrintLine(i32.str(n))\n}\n"
	turn1 := toolDirective("write_file", map[string]any{"path": "/spiffs/notes.txt", "content": "remember the blue door"}) +
		toolDirective("write_file", map[string]any{"path": "/spiffs/loop.cx", "content": program}) +
		"[[then]]" + toolDirective("run_cx", map[string]any{"files": []string{"/spiffs/loop.cx"}})

	var started api.Run
	e.json(&started, "run", "start", "-sandbox", "chat", "-agent", "femtoclaw", "-message", turn1, "-code-tools", "run_cx")
	environments := childEnvironmentsWatch(t, e)
	r := e.runWait(started.Identifier)
	seen := <-environments
	if r.State != api.RunStateIdle || len(r.Turns) != 1 || r.Turns[0].ExitCode != 0 {
		t.Fatalf("turn 1: %+v", r)
	}
	if r.Turns[0].Totals.Rounds != 3 || r.Turns[0].Totals.ToolRuns != 3 || r.Totals.TokensIn == 0 {
		t.Fatalf("turn 1 totals %+v", r.Turns[0].Totals)
	}
	if !strings.Contains(r.Turns[0].Answer, "exit code 0") || !strings.Contains(r.Turns[0].Answer, "20000000") {
		t.Fatalf("turn 1 answer %q", r.Turns[0].Answer)
	}
	if runtime.GOOS == "linux" && seen < 3 {
		t.Fatalf("saw %d child processes, want cx, the run client and the tool's cx", seen)
	}

	turn2 := toolDirective("read_file", map[string]any{"path": "/spiffs/notes.txt"})
	r = e.sendWait(r.Identifier, turn2)
	if r.State != api.RunStateIdle || len(r.Turns) != 2 || !strings.Contains(r.Turns[1].Answer, "remember the blue door") {
		t.Fatalf("turn 2: %+v", r.Turns)
	}
	tape2, err := os.ReadFile(filepath.Join(e.data, "runs", r.Identifier, "turn-2.tape"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(tape2, []byte("blue door")) || !bytes.Contains(tape2, []byte("loop.cx")) {
		t.Fatal("turn 2's request does not carry turn 1 from the session")
	}

	for _, turn := range r.Turns {
		tape := filepath.Join(e.data, "runs", r.Identifier, fmt.Sprintf("turn-%d.tape", turn.TurnIndex))
		exit, output := tapeReplay(t, cx, "femtoclaw", tape, turn.UserRequestText, r.CodeTools)
		if exit != turn.ExitCode || strings.TrimSuffix(output, "\n") != turn.Answer {
			t.Fatalf("turn %d replay: exit %d, output %q, want exit %d, %q", turn.TurnIndex, exit, output, turn.ExitCode, turn.Answer)
		}
	}

	var runs []api.RunSummary
	e.json(&runs, "run", "list", "-sandbox", "chat")
	if len(runs) != 1 || runs[0].Turns != 2 {
		t.Fatalf("run list %+v", runs)
	}
	var stopped api.Run
	e.json(&stopped, "run", "stop", r.Identifier)
	if stopped.State != api.RunStateStopped {
		t.Fatalf("stop of an idle run: %s", stopped.State)
	}
	if out, err := e.runErr("run", "start", "-sandbox", "chat", "-agent", "femtoclaw", "-message", "hi", "-backend", "nope"); err == nil || !strings.Contains(out, api.CodeBackendNotFound) {
		t.Fatalf("a run on an unknown backend: %v %s", err, out)
	}

	keyBytes := []byte(keyFake)
	filepath.Walk(e.data, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		content, _ := os.ReadFile(path)
		if bytes.Contains(content, keyBytes) {
			t.Errorf("%s holds the key", path)
		}
		return nil
	})
	if bytes.Contains(e.stderr.Bytes(), keyBytes) {
		t.Error("the server log holds the key")
	}
}

// childEnvironmentsWatch reads the environment of every process below the
// server while the first turn runs, and fails the test on one that holds
// the key. It sends the number of processes seen when the run is idle.
func childEnvironmentsWatch(t *testing.T, e *e2e) chan int {
	result := make(chan int, 1)
	if runtime.GOOS != "linux" {
		result <- 0
		return result
	}
	server := e.server.Process.Pid
	go func() {
		seen := map[int]bool{}
		deadline := time.Now().Add(60 * time.Second)
		for time.Now().Before(deadline) {
			for _, pid := range processDescendants(server) {
				if seen[pid] {
					continue
				}
				environment, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid))
				if err != nil {
					continue
				}
				seen[pid] = true
				if bytes.Contains(environment, []byte(keyFake)) {
					t.Errorf("process %d has the key in its environment", pid)
				}
				for _, variable := range bytes.Split(environment, []byte{0}) {
					name, _, _ := strings.Cut(string(variable), "=")
					// Go adds PWD to a command started with a Dir.
					if name != "" && name != "PATH" && name != "HOME" && name != "LANG" && name != "TMPDIR" && name != "PWD" {
						t.Errorf("process %d has %s in its environment", pid, name)
					}
				}
			}
			if len(seen) >= 3 {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		result <- len(seen)
	}()
	return result
}

// processDescendants lists the processes below pid from /proc.
func processDescendants(pid int) []int {
	parents := map[int]int{}
	entries, _ := os.ReadDir("/proc")
	for _, entry := range entries {
		child, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", child))
		if err != nil {
			continue
		}
		fields := strings.Fields(string(stat[bytes.LastIndexByte(stat, ')')+1:]))
		if len(fields) > 1 {
			parents[child], _ = strconv.Atoi(fields[1])
		}
	}
	var below []int
	for child := range parents {
		for p := parents[child]; p > 1; p = parents[p] {
			if p == pid {
				below = append(below, child)
				break
			}
		}
	}
	return below
}
