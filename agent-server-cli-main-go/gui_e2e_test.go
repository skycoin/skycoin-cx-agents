package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// webguiBuild builds the GUI with TinyGo, as make webgui does, into a
// folder for the server's -webgui. It skips without tinygo on PATH.
func webguiBuild(t *testing.T) string {
	t.Helper()
	tinygo, err := exec.LookPath("tinygo")
	if err != nil {
		t.Skip("tinygo is not on PATH, and the GUI is built with it")
	}
	binariesBuild(t)
	dir := filepath.Join(binariesDir, "webgui")
	if _, err := os.Stat(filepath.Join(dir, "agent-server.wasm")); err == nil {
		return dir
	}
	os.MkdirAll(dir, 0o755)
	command := exec.Command(tinygo, "build", "-target", "wasm", "-no-debug", "-o", filepath.Join(dir, "agent-server.wasm"), "./agent-server-webgui-main-go")
	command.Dir = ".."
	command.Env = append(os.Environ(), "GOWORK=off")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build the GUI: %v\n%s", err, output)
	}
	tinygoRoot, err := exec.Command(tinygo, "env", "TINYGOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	copies := map[string]string{
		filepath.Join(strings.TrimSpace(string(tinygoRoot)), "targets", "wasm_exec.js"): "wasm_exec.js",
		filepath.Join("..", "agentserver-go", "webgui", "index.html"):                   "index.html",
		filepath.Join("..", "agentserver-go", "webgui", "style.css"):                    "style.css",
		filepath.Join("..", "agentserver-go", "webgui", "loader.js"):                    "loader.js",
	}
	for from, to := range copies {
		content, err := os.ReadFile(from)
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dir, to), content, 0o644)
	}
	return dir
}

// screenshotsDir is AGENT_SERVER_SCREENSHOTS, or a temp folder.
func screenshotsDir(t *testing.T) string {
	if dir := os.Getenv("AGENT_SERVER_SCREENSHOTS"); dir != "" {
		os.MkdirAll(dir, 0o755)
		return dir
	}
	return t.TempDir()
}

// TestIntegrationWebGUI is the T58i acceptance: a headless browser makes a sandbox
// and runs cx-agent on the stub from the chat page, pauses and resumes
// it, opens a file diff of the run and reverts to before it. Screenshots
// at phone and desktop width go to AGENT_SERVER_SCREENSHOTS.
func TestIntegrationWebGUI(t *testing.T) {
	cx := cxPath(t)
	browserPath(t)
	e := e2eStart(t, cx, "-webgui", webguiBuild(t))
	shots := screenshotsDir(t)
	b := browserStart(t)
	b.navigate(e.address + "/#token=" + e.token)
	b.waitFor("the GUI", "window.agentServerReady && document.querySelector('[data-test=send]')")
	if string(b.eval("location.hash")) != `"#/chat"` || strings.Contains(string(b.eval("location.href")), e.token) {
		t.Fatalf("the token stayed in the address: %s", b.eval("location.href"))
	}
	b.waitFor("the agents, cx-agent first", "document.querySelector('[data-test=chat-agent]').options.length == 3 && document.querySelector('[data-test=chat-agent]').value == 'cx-agent'")

	message := threeSteps()
	b.fill("[data-test=chat-new-sandbox]", "gui")
	b.eval("document.querySelector('[data-test=chat-code-tools]').checked = true")
	b.fill("[data-test=message]", message)
	b.click("[data-test=send]")
	b.waitFor("the run", "location.hash.startsWith('#/chat/r-')")
	var hash string
	json.Unmarshal(b.eval("location.hash"), &hash)
	runID := strings.TrimPrefix(hash, "#/chat/")
	b.click("[data-test=pause]")
	b.waitFor("the pause", "[...document.querySelectorAll('[data-test=state]')].some(e => e.textContent == 'paused')")
	paused := e.runWaitState(runID, api.RunStatePaused)
	b.waitFor("the resume button", "document.querySelector('[data-test=resume]')")
	b.fill("[data-test=message]", "more")
	b.click("[data-test=send]")
	b.waitFor("the message to resume first", "document.querySelector('[data-test=error]').textContent.includes('resume it first')")
	b.fill("[data-test=message]", "")
	b.screenshot(shots, "chat-paused", 390)
	b.screenshot(shots, "chat-paused", 1280)
	b.click("[data-test=resume]")
	b.waitFor("the answer", "document.querySelector('[data-test=answer]')")
	done := e.runWait(runID)
	if done.State != api.RunStateIdle || paused.Boundary == "" {
		t.Fatalf("run %s, paused at %q", done.State, paused.Boundary)
	}
	b.waitFor("the activity log", "document.querySelectorAll('[data-test=activity] [data-test=event]').length > 5")
	b.screenshot(shots, "chat", 390)
	b.screenshot(shots, "chat", 1280)

	b.navigate(e.address + "/#/runs")
	b.waitFor("the run list", "document.querySelector('[data-test=run-row]')")
	b.screenshot(shots, "runs", 390)
	b.screenshot(shots, "runs", 1280)

	b.navigate(e.address + "/#/runs/" + runID)
	b.click("[data-test=tab-log]")
	b.waitFor("the log", "document.querySelectorAll('[data-test=log] [data-test=event]').length > 10")
	b.screenshot(shots, "run-log", 390)
	b.screenshot(shots, "run-log", 1280)
	b.click("[data-test=tab-operations]")
	b.click("[data-test=op-row][data-op=write][data-path='spiffs/two.txt']")
	b.waitFor("the diff", "document.querySelector('[data-test=diff]') && document.querySelector('[data-test=diff]').textContent.includes('+two')")
	b.screenshot(shots, "run-diff", 390)
	b.screenshot(shots, "run-diff", 1280)
	if got := e.fileOr("gui", "two.txt"); got != "two" {
		t.Fatalf("two.txt before the revert: %q", got)
	}
	// The revert asks first. A no leaves the sandbox as it is.
	b.eval("window.confirmAnswer = false; window.confirm = (q) => { window.confirmQuestion = q; return window.confirmAnswer }")
	b.click("[data-test=revert-op]")
	b.waitFor("the revert question", "(window.confirmQuestion || '').includes('two.txt')")
	if got := e.fileOr("gui", "two.txt"); got != "two" {
		t.Fatalf("two.txt after a revert answered no: %q", got)
	}
	b.eval("window.confirmAnswer = true")
	b.click("[data-test=revert-op]")
	b.waitFor("the revert", "document.querySelector('[data-test=revert-result]').textContent.startsWith('reverted')")
	if got := e.fileOr("gui", "two.txt"); got != "absent" {
		t.Fatalf("two.txt after the revert to before its write: %q", got)
	}
	if got := e.fileOr("gui", "one.txt"); got != "one" {
		t.Fatalf("one.txt after the revert: %q", got)
	}

	b.navigate(e.address + "/#/sandboxes")
	b.waitFor("the sandbox list", "document.querySelector('[data-test=sandbox-row]')")
	b.screenshot(shots, "sandboxes", 390)
	b.screenshot(shots, "sandboxes", 1280)
	b.navigate(e.address + "/#/sandboxes/gui")
	b.waitFor("the files", "document.querySelector('[data-test=file-row]')")
	b.click("[data-test=file-row]")
	b.waitFor("the file", "document.querySelectorAll('pre.diff').length > 0")
	b.screenshot(shots, "sandbox", 390)
	b.screenshot(shots, "sandbox", 1280)
	t.Logf("screenshots in %s", shots)
}

// TestIntegrationWebGUIRunCxAgent sends one message from the chat page with the agent
// the GUI preselects, through the GUI's own run start, on the stub backend,
// and wants a cx-agent run that wrote its file.
func TestIntegrationWebGUIRunCxAgent(t *testing.T) {
	cx := cxPath(t)
	browserPath(t)
	e := e2eStart(t, cx, "-webgui", webguiBuild(t))
	b := browserStart(t)
	b.navigate(e.address + "/#token=" + e.token)
	b.waitFor("the GUI", "window.agentServerReady && document.querySelector('[data-test=send]')")
	b.waitFor("cx-agent preselected", "document.querySelector('[data-test=chat-agent]').value == 'cx-agent' && document.querySelector('[data-test=chat-backend]').value == 'stub'")
	b.fill("[data-test=chat-new-sandbox]", "gui-cx-agent")
	b.fill("[data-test=message]", toolDirective("write_file", map[string]any{"path": "/spiffs/hello.txt", "content": "hi"}))
	b.click("[data-test=send]")
	b.waitFor("the run", "location.hash.startsWith('#/chat/r-')")
	var hash string
	if err := json.Unmarshal(b.eval("location.hash"), &hash); err != nil {
		t.Fatal(err)
	}
	b.waitFor("the answer", "document.querySelector('[data-test=answer]')")
	done := e.runWait(strings.TrimPrefix(hash, "#/chat/"))
	if done.Agent != "cx-agent" || done.Backend != "stub" || done.State != api.RunStateIdle {
		t.Fatalf("run of %s on %s: %s", done.Agent, done.Backend, done.State)
	}
	if got := e.fileOr("gui-cx-agent", "hello.txt"); got != "hi" {
		t.Fatalf("hello.txt %q", got)
	}
}
