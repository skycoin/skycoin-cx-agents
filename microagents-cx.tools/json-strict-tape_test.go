package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
)

// TestFunctionalTapeJSONIsStrict checks every model request, model reply and session
// line of every committed agent tape with StrictJSONCheck. A reply may fail
// only when a [[raw ...]] directive in the inbound messages asked for it. A
// request may hold bytes that are not UTF-8 only where C copies them in and
// the port reported it. A net-reply without an HTTP status has no body.
func TestFunctionalTapeJSONIsStrict(t *testing.T) {
	// The checker must tell a strict text from a loose one, or a passing tape proves nothing.
	for _, valid := range []string{`{}`, ` [1,-0,0.5,1e5,1E-2,"é😀",true,null] `, `"x"`} {
		if err := StrictJSONCheck(valid); err != nil {
			t.Errorf("%s: %v", valid, err)
		}
	}
	for _, invalid := range []string{`{"a":1,}`, `[01]`, `[1.]`, `["\x"]`, `["\ud83d"]`, "[\"\x01\"]", "[\"\xff\"]", `{} x`, string([]byte{0xEF, 0xBB, 0xBF}) + "{}", `[.5]`, `{"a" 1}`} {
		if StrictJSONCheck(invalid) == nil {
			t.Errorf("%q passed", invalid)
		}
	}
	tapes, err := filepath.Glob("../*-cx.test/*.tape.txt")
	if err != nil || len(tapes) == 0 {
		t.Fatal("no tapes", err)
	}
	checked := 0
	for _, tape := range tapes {
		data, err := os.ReadFile(tape)
		if err != nil {
			t.Fatal(err)
		}
		report, _ := os.ReadFile(strings.TrimSuffix(tape, ".tape.txt") + ".expected-report.txt")
		copiedAsC := strings.Contains(string(report), "json output: ")
		var inbound strings.Builder
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "inbound\t") {
				inbound.WriteString(agenttrace.TapeUnescape(line))
			}
		}
		for n, line := range strings.Split(string(data), "\n") {
			fields := strings.Split(line, "\t")
			if len(fields) != 3 {
				continue
			}
			jsonText := fields[0] == "net-request" || fields[0] == "net-reply" ||
				(fields[0] == "file-append" && strings.HasSuffix(fields[1], ".jsonl"))
			if !jsonText {
				continue
			}
			body := agenttrace.TapeUnescape(fields[2])
			// Status 0, 1 or 2 is no HTTP status: the request got no reply.
			if fields[0] == "net-reply" && len(fields[1]) == 1 && body == "" {
				continue
			}
			checked++
			if err := StrictJSONCheck(body); err != nil {
				if fields[0] == "net-reply" && strings.Contains(inbound.String(), "[[raw "+fields[1]+" "+body) {
					continue
				}
				if fields[0] != "net-reply" && copiedAsC && err.Error() == "not UTF-8" {
					continue
				}
				t.Errorf("%s line %d %s: %v", tape, n+1, fields[0], err)
			}
		}
	}
	t.Logf("%d JSON texts checked", checked)
}

// sharedModules are the module folders each claw holds as identical copies:
// t0-text, the text and JSON code, and t0-date.
var sharedModules = []string{"t0-text", "t0-date"}

func TestFunctionalModulesAreShared(t *testing.T) {
	folders := []string{"t0-femtoclaw-cx", "t0-zclaw-cx"}
	for _, module := range sharedModules {
		copies := map[string]map[string]string{}
		for _, folder := range folders {
			copies[folder] = map[string]string{}
			paths, err := filepath.Glob(filepath.Join("..", folder, module, "*"))
			if err != nil || len(paths) == 0 {
				t.Fatalf("%s has no %s module folder", folder, module)
			}
			for _, path := range paths {
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				copies[folder][filepath.Base(path)] = string(data)
			}
		}
		first := folders[0]
		for _, folder := range folders[1:] {
			for name, text := range copies[first] {
				if copies[folder][name] != text {
					t.Errorf("%s/%s/%s differs from %s/%s/%s", folder, module, name, first, module, name)
				}
			}
			for name := range copies[folder] {
				if _, found := copies[first][name]; !found {
					t.Errorf("%s/%s/%s is not in %s/%s", folder, module, name, first, module)
				}
			}
		}
	}
}
