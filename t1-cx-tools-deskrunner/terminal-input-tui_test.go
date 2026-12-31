//go:build !js

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestFunctionalTerminalInputTui types lines to cx-tui: two messages of one
// conversation, /run with a program that prints, and /run with a program
// that calls the run client, which only cx-agent may do.
func TestFunctionalTerminalInputTui(t *testing.T) {
	root := t.TempDir()
	program := filepath.Join(root, "cx-tui")
	if output, err := exec.Command("sh", "../t0-cxtui-cx.tools/compose.sh", "cx-agent", program).CombinedOutput(); err != nil {
		t.Fatalf("compose.sh: %v\n%s", err, output)
	}
	sandbox := filepath.Join(root, "sandbox")
	if err := os.Mkdir(sandbox, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"inbound-none.txt": "",
		"print.cx":         "package main\n\nfunc main() {\n\ti32.print(5050)\n}\n",
		"post.cx": "package main\n\nimport \"sys/osproc\"\nimport \"sys/string\"\n\nfunc main() {\n\tvar runError i32\n\tvar exitCode i32\n\tvar answer str\n" +
			"\trunError, exitCode, answer = osproc.Run(\"backendstore post -url http://stand-in/v1/messages -body print.cx\", 0, 5000, \".\")\n\tstring.PrintLine(answer)\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(sandbox, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(sandbox)
	var stdout, stderr bytes.Buffer
	typed := strings.NewReader("[[say first answer]]\nhow many messages\n/run print.cx\n/run post.cx\n/quit\n")
	code := programRun([]string{"--desktop-folder=" + filepath.Join(root, "link"), "--model-stand-in", "--enable=file,osproc,clock,compiler,cxir", program,
		"++host-calls=live", "++inbound-file=inbound-none.txt", "++model-backend-url=http://stand-in"}, typed, &stdout, &stderr, nil)
	if code != 0 {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	for _, expected := range []string{"first answer", "I see 3 message(s)", "5050", "print.cx ended with code 0", "post.cx does not compile", "session ended after 2 turns"} {
		if !strings.Contains(stdout.String(), expected) {
			t.Errorf("the output lacks %q\nstdout:\n%s", expected, stdout.String())
		}
	}
}
