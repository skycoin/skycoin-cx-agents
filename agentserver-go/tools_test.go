package agentserver

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// TestFunctionalRunCxOperands runs run_cx with real cx on file names cx
// could read as flags: a repeated --enable, a --sandbox, and the bare words
// version and ast. None may change the flags, and normal operands run.
func TestFunctionalRunCxOperands(t *testing.T) {
	cx, err := filepath.Abs("../build/microagents/cx")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cx); err != nil {
		t.Skip("no cx at ../build/microagents/cx, make cx builds it")
	}
	s, h := serverTest(t, cx)
	client := api.ClientMake(h.URL, s.token)
	if _, err := client.SandboxCreate(api.SandboxCreate{SandboxName: "operands"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.stateFolder, "scratch", "secret.txt"), []byte("the hidden fixture\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ran := "package main\n\nimport \"sys/string\"\n\nfunc main() {\n\tstring.PrintLine(\"ran\")\n}\n"
	for name, text := range map[string]string{
		"--enable=file,net,osproc": "x\n",
		"--sandbox=..":             "x\n",
		"-version":                 ran,
		"version":                  ran,
		"ast":                      ran,
		"proc.cx":                  "package main\n\nimport \"sys/osproc\"\nimport \"sys/string\"\n\nfunc main() {\n\tvar value str\n\tvar found bool\n\tvalue, found = osproc.EnvironmentVariableRead(\"PATH\")\n\tstring.PrintLine(string.Concatenation(\"PATH=\", value))\n}\n",
		"secret.cx":                "package main\n\nimport \"sys/os\"\nimport \"sys/string\"\n\nfunc main() {\n\tvar text str\n\tvar ok bool\n\ttext, ok = os.ReadAllText(\"secret.txt\")\n\tstring.PrintLine(text)\n}\n",
		"main.cx":                  "package main\n\nimport \"sys/string\"\n\nfunc main() {\n\tstring.PrintLine(greeting())\n}\n",
		"lib.cx":                   "package main\n\nfunc greeting() (s str) {\n\ts = \"hi\"\n}\n",
	} {
		if _, err := client.FileWrite("operands", "/spiffs/"+name, []byte(text)); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	run := func(files []string, args ...string) toolResult {
		input, _ := json.Marshal(map[string][]string{"files": files, "args": args})
		return s.toolRunCx(api.Run{Sandbox: "operands"}, input)
	}
	for _, files := range [][]string{
		{"/spiffs/--enable=file,net,osproc", "/spiffs/proc.cx"},
		{"/spiffs/proc.cx", "/spiffs/--enable=file,net,osproc"},
		{"/spiffs/--sandbox=..", "/spiffs/secret.cx"},
		{"/spiffs/-version"},
	} {
		got := run(files)
		if got.command != nil || !strings.Contains(got.runError, "starts with -") || strings.Contains(got.stdout, "PATH=/") || strings.Contains(got.stdout, "hidden") {
			t.Errorf("run_cx %v: got %q, want it refused", files, got.output())
		}
	}
	for _, file := range []string{"version", "ast"} {
		if got := run([]string{"/spiffs/" + file}); got.output() != "exit code 0\nstdout:\nran\n\nstderr:\n" {
			t.Errorf("run_cx on a file named %s: %q", file, got.output())
		}
	}
	got := run([]string{"/spiffs/main.cx", "/spiffs/lib.cx"}, "--enable=osproc")
	if got.output() != "exit code 0\nstdout:\nhi\n\nstderr:\n" || strings.Join(got.command, " ") != "cx --enable=file ./main.cx ./lib.cx ++--enable=osproc" {
		t.Errorf("run_cx on two files: %q, command %q", got.output(), got.command)
	}
}
