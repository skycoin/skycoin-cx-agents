package agentserver

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// TestIntegrationCXFeatureSeams checks the T55 seams: a cx whose --help shows
// -record, -policy and -profile gets them per turn, one without gets the
// --enable of today and no record.
func TestIntegrationCXFeatureSeams(t *testing.T) {
	dir := t.TempDir()
	withT55 := filepath.Join(dir, "cx-t55")
	os.WriteFile(withT55, []byte("#!/bin/sh\necho 'Usage of cx:'\necho '  -policy string'\necho '  -profile string'\necho '  -record string'\necho '  -trace string'\necho cx t55\n"), 0o755)
	s, _ := serverTest(t, withT55)
	if got := strings.Join(s.cxFeatureList(), ","); got != "policy,profile,record,trace" {
		t.Fatalf("features %s", got)
	}
	if _, err := os.Stat(withT55); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(s.sandboxDir("box"), "folder", "spiffs"), 0o700)
	settingsWrite(filepath.Join(s.sandboxDir("box"), "sandbox.txt"), settingsMake().set("profile", "desktop").set("history", "off").setTime("created", time.Now()))
	os.WriteFile(filepath.Join(s.sandboxDir("box"), "policy.cxpolicy"), []byte("allow file\n"), 0o600)
	args := strings.Join(s.cxProfileArguments(api.Run{Sandbox: "box"}, ".agent-run/r", 2), " ")
	for _, want := range []string{"--profile=desktop", "--policy=" + filepath.Join(s.sandboxDir("box"), "policy.cxpolicy"), "--record=.agent-run/r/turn-2.cxrecord"} {
		if !strings.Contains(args, want) {
			t.Errorf("arguments %q have no %s", args, want)
		}
	}
	if strings.Contains(args, "--enable") {
		t.Errorf("a cx with profiles got --enable: %s", args)
	}

	plain, _ := serverTest(t, cxFake(t))
	os.MkdirAll(filepath.Join(plain.sandboxDir("box"), "folder", "spiffs"), 0o700)
	settingsWrite(filepath.Join(plain.sandboxDir("box"), "sandbox.txt"), settingsMake().set("profile", "test"))
	if got := strings.Join(plain.cxProfileArguments(api.Run{Sandbox: "box"}, ".agent-run/r", 1), " "); got != "--enable=file,net,osproc,clock" {
		t.Fatalf("a cx without T55 flags got %q", got)
	}
}

// TestIntegrationCXPolicyRefused checks that a server whose cx has no
// --policy refuses a policy at sandbox create and at run start, instead of
// keeping its hash and running without it, and that it reads the cobra help
// of cx, where the flag shows as --policy.
func TestIntegrationCXPolicyRefused(t *testing.T) {
	s, h := serverTest(t, cxFake(t))
	client := api.ClientMake(h.URL, s.token)
	refused := func(err error) bool {
		var apiError *api.Error
		return errors.As(err, &apiError) && apiError.Code == api.CodePolicyRefused
	}
	if _, err := client.SandboxCreate(api.SandboxCreate{SandboxName: "with-policy", Policy: "allow file\n"}); !refused(err) {
		t.Errorf("sandbox create with a policy: %v, want policy_refused", err)
	}
	if _, err := client.SandboxCreate(api.SandboxCreate{SandboxName: "kept"}); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(s.sandboxDir("kept"), "policy.cxpolicy"), []byte("allow file\n"), 0o600)
	maxCost := 0.0
	if _, err := client.RunStart(api.RunStart{Sandbox: "kept", UserRequestText: "hi", Mode: api.ModeRecord, Backend: api.BackendStub, Cache: api.CacheOff, MaxCostUSD: &maxCost}); !refused(err) {
		t.Errorf("run start on a sandbox with a policy: %v, want policy_refused", err)
	}
	if got := s.cxProfileArguments(api.Run{Sandbox: "gone"}, ".agent-run/r", 1); len(got) != 0 {
		t.Errorf("a sandbox without settings got %q, want no library", got)
	}

	cobra := filepath.Join(t.TempDir(), "cx-cobra")
	os.WriteFile(cobra, []byte("#!/bin/sh\necho 'Flags:'\necho '      --enable string   libraries'\necho '      --policy string   policy file'\necho '  -t, --trace string    trace file'\necho cx cobra\n"), 0o755)
	withPolicy, h2 := serverTest(t, cobra)
	if got := strings.Join(withPolicy.cxFeatureList(), ","); got != "policy,trace" {
		t.Errorf("features of the cobra help %q, want policy,trace", got)
	}
	if _, err := api.ClientMake(h2.URL, withPolicy.token).SandboxCreate(api.SandboxCreate{SandboxName: "with-policy", Policy: "allow file\n"}); err != nil {
		t.Errorf("sandbox create with a policy on a cx with --policy: %v", err)
	}
}
