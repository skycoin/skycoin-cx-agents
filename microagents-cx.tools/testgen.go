// testgen writes the generated tests of a micro agent from its table,
// AGENT-cx.test/tests.table: one test per tool, one per ordered pair of
// tools, and one per chain. A test is flat files in AGENT-cx.test named
// after it: NAME.inbound.txt and the fixture, one NAME.spiffs+DIR+FILE per
// file below spiffs/. Recording adds NAME.tape.txt and
// NAME.expected-output.txt. A test whose inputs the table changes is written
// again without its recording, a test the table no longer has is removed,
// and the tests that need recording are printed for
// `run-tests.cx ++record=AGENT`.
//
//	testgen -agent femtoclaw
//	testgen -agent femtoclaw -check
//
// The table has one tab separated line per entry, with the \n, \t and \\
// escapes of inbound.txt in the last field:
//
//	inbound	telegram	3003            fields put before each message
//	file	notes.md	text            a fixture file below spiffs/
//	pair	read_file	{"path":...}    the call a pair test makes of a tool
//	case	read_file	message         a message of the test of a tool
//	chain	copy-file	message         a message of a chain test
//	chainrepeat	rate	101	message   101 messages, {n} becomes 1 to 101
//	chaininbound	long-id	telegram	ID   the inbound fields of one chain
//	chainfile	big	MEMORY.md	3	text  a fixture file of one chain, text 3 times
//	chainnofile	none	*               drops a table file, or all of them, from a chain
//	chainclock	dates	0	-1 ...    the clock values a chain is recorded on, see ++clock-override-file
//
// Several chainfile lines for one file append to it. "{uptime}" in an
// inbound field becomes 1000 times the message number.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type table struct {
	inbound      []string
	files        map[string]string
	pairs        []pairCall
	cases        map[string][]string
	chains       map[string][]string
	tools        []string
	order        []string
	chainInbound map[string][]string
	chainFiles   map[string]map[string]string
	chainDropped map[string][]string
	chainClock   map[string][]string
}

type pairCall struct {
	toolName string
	args     string
}

func testgenMain() {
	agent := flag.String("agent", "", "agent, for example femtoclaw")
	dir := flag.String("dir", ".", "the repository root, which holds the test folder of AGENT")
	check := flag.Bool("check", false, "only check that the tests match the table")
	flag.Parse()
	var err error
	if *check {
		err = checkTests(*dir, *agent)
	} else {
		err = update(*dir, *agent)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "testgen:", err)
		os.Exit(1)
	}
}

// testFolder is the folder that holds the tests of agent, beside its port
// folder NAME-cx or tN-NAME-cx.
func testFolder(dir, agent string) string {
	return (&config{root: dir}).portFolder(agent) + ".test"
}

// generate writes the tests of the table of agent into the empty folder
// testsDir and returns their names.
func generate(dir, agent, testsDir string) ([]string, error) {
	if agent == "" {
		return nil, errors.New("-agent is required")
	}
	t, err := readTable(filepath.Join(testFolder(dir, agent), "tests.table"))
	if err != nil {
		return nil, err
	}
	var written []string
	write := func(testName string, messages []string) error {
		if strings.ContainsAny(testName, ".+/") {
			return fmt.Errorf("test name %q has a dot, a plus or a slash", testName)
		}
		inbound, files := t.inbound, t.files
		if chain, chainPrefixFound := strings.CutPrefix(testName, "chain-"); chainPrefixFound {
			inbound, files = t.chainSetup(chain)
		}
		if err := writeTest(testsDir, testName, inbound, files, messages); err != nil {
			return err
		}
		if clock := t.chainClock[strings.TrimPrefix(testName, "chain-")]; strings.HasPrefix(testName, "chain-") && len(clock) > 0 {
			if err := os.WriteFile(filepath.Join(testsDir, testName+".clock.txt"), []byte(strings.Join(clock, "\n")+"\n"), 0o644); err != nil {
				return err
			}
		}
		written = append(written, testName)
		return nil
	}
	for _, toolName := range t.tools {
		if err := write("tool-"+toolName, t.cases[toolName]); err != nil {
			return nil, err
		}
	}
	for _, a := range t.pairs {
		for _, b := range t.pairs {
			userRequestText := fmt.Sprintf("Pair %s then %s [[tool %s %s]] [[then]] [[tool %s %s]]", a.toolName, b.toolName, a.toolName, a.args, b.toolName, b.args)
			if err := write("pair-"+a.toolName+"-then-"+b.toolName, []string{userRequestText}); err != nil {
				return nil, err
			}
		}
	}
	for _, chainName := range t.order {
		if err := write("chain-"+chainName, t.chains[chainName]); err != nil {
			return nil, err
		}
	}
	return written, nil
}

func readTable(path string) (*table, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	t := &table{files: map[string]string{}, cases: map[string][]string{}, chains: map[string][]string{},
		chainInbound: map[string][]string{}, chainFiles: map[string]map[string]string{}, chainDropped: map[string][]string{}, chainClock: map[string][]string{}}
	chain := func(chainName string) {
		if _, seen := t.chains[chainName]; !seen {
			t.order = append(t.order, chainName)
			t.chains[chainName] = nil
		}
	}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	line := 0
	for scanner.Scan() {
		line++
		text := scanner.Text()
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		fields := strings.Split(text, "\t")
		bad := fmt.Errorf("%s:%d: cannot read %q", path, line, text)
		switch {
		case fields[0] == "inbound" && len(fields) >= 2:
			t.inbound = fields[1:]
		case fields[0] == "file" && len(fields) == 3:
			t.files[fields[1]] = unescape(fields[2])
		case fields[0] == "pair" && len(fields) == 3:
			t.pairs = append(t.pairs, pairCall{toolName: fields[1], args: fields[2]})
		case fields[0] == "case" && len(fields) == 3:
			if _, seen := t.cases[fields[1]]; !seen {
				t.tools = append(t.tools, fields[1])
			}
			t.cases[fields[1]] = append(t.cases[fields[1]], fields[2])
		case fields[0] == "chain" && len(fields) == 3:
			chain(fields[1])
			t.chains[fields[1]] = append(t.chains[fields[1]], fields[2])
		case fields[0] == "chainrepeat" && len(fields) == 4:
			count, err := strconv.Atoi(fields[2])
			if err != nil || count < 1 {
				return nil, bad
			}
			chain(fields[1])
			for n := 1; n <= count; n++ {
				t.chains[fields[1]] = append(t.chains[fields[1]], strings.ReplaceAll(fields[3], "{n}", strconv.Itoa(n)))
			}
		case fields[0] == "chaininbound" && len(fields) >= 3:
			t.chainInbound[fields[1]] = fields[2:]
		case fields[0] == "chainfile" && len(fields) == 5:
			count, err := strconv.Atoi(fields[3])
			if err != nil || count < 1 {
				return nil, bad
			}
			if t.chainFiles[fields[1]] == nil {
				t.chainFiles[fields[1]] = map[string]string{}
			}
			t.chainFiles[fields[1]][fields[2]] += strings.Repeat(unescape(fields[4]), count)
		case fields[0] == "chainnofile" && len(fields) == 3:
			t.chainDropped[fields[1]] = append(t.chainDropped[fields[1]], fields[2])
		case fields[0] == "chainclock" && len(fields) >= 3:
			t.chainClock[fields[1]] = append(t.chainClock[fields[1]], fields[2:]...)
		default:
			return nil, bad
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	for chainName := range t.chainInbound {
		if _, known := t.chains[chainName]; !known {
			return nil, fmt.Errorf("%s: chaininbound of %s, which has no chain line", path, chainName)
		}
	}
	for chainName := range t.chainFiles {
		if _, known := t.chains[chainName]; !known {
			return nil, fmt.Errorf("%s: chainfile of %s, which has no chain line", path, chainName)
		}
	}
	for chainName := range t.chainClock {
		if _, known := t.chains[chainName]; !known {
			return nil, fmt.Errorf("%s: chainclock of %s, which has no chain line", path, chainName)
		}
	}
	for chainName := range t.chainDropped {
		if _, known := t.chains[chainName]; !known {
			return nil, fmt.Errorf("%s: chainnofile of %s, which has no chain line", path, chainName)
		}
	}
	return t, nil
}

// chainSetup returns the inbound fields and the fixture of the chain name:
// the table's, with its chaininbound, chainnofile and chainfile lines applied.
func (t *table) chainSetup(chainName string) ([]string, map[string]string) {
	inbound := t.inbound
	if fields, found := t.chainInbound[chainName]; found {
		inbound = fields
	}
	files := map[string]string{}
	for file, text := range t.files {
		files[file] = text
	}
	for _, file := range t.chainDropped[chainName] {
		if file == "*" {
			files = map[string]string{}
		}
		delete(files, file)
	}
	for file, text := range t.chainFiles[chainName] {
		files[file] = text
	}
	return inbound, files
}

// unescape undoes the \n, \t, \xHH and \\ escapes of the table.
func unescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'x':
				if escapeValue, err := strconv.ParseUint(s[i+1:min(i+3, len(s))], 16, 8); err == nil && i+2 < len(s) {
					b.WriteByte(byte(escapeValue))
					i += 2
				} else {
					b.WriteByte('x')
				}
			default:
				b.WriteByte(s[i])
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// writeTest writes the input files of the test name into folder.
func writeTest(folder, testName string, inboundFields []string, files map[string]string, messages []string) error {
	if len(messages) == 0 {
		return fmt.Errorf("%s has no messages", testName)
	}
	var inbound strings.Builder
	for i, userRequestText := range messages {
		for _, field := range inboundFields {
			inbound.WriteString(strings.ReplaceAll(field, "{uptime}", strconv.Itoa(1000*(i+1))))
			inbound.WriteByte('\t')
		}
		inbound.WriteString(userRequestText)
		inbound.WriteByte('\n')
	}
	if err := os.WriteFile(filepath.Join(folder, testName+".inbound.txt"), []byte(inbound.String()), 0o644); err != nil {
		return err
	}
	names := make([]string, 0, len(files))
	for file := range files {
		names = append(names, file)
	}
	sort.Strings(names)
	for _, file := range names {
		if strings.Contains(file, "+") {
			return fmt.Errorf("fixture %q has a plus, which stands for a slash in a test file name", file)
		}
		path := filepath.Join(folder, testName+".spiffs+"+strings.ReplaceAll(file, "/", "+"))
		if err := os.WriteFile(path, []byte(files[file]), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func generatedName(testName string) bool {
	return strings.HasPrefix(testName, "tool-") || strings.HasPrefix(testName, "pair-") || strings.HasPrefix(testName, "chain-")
}

// recorded is what recording adds to a test.
var recorded = map[string]bool{"tape.txt": true, "expected-output.txt": true, "expected-report.txt": true}

// testInputs returns the input files of the test name in folder, keyed by
// their part after "name.", without the recording.
func testInputs(folder, testName string) (map[string]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	for _, e := range entries {
		part, found := strings.CutPrefix(e.Name(), testName+".")
		if !found || recorded[part] {
			continue
		}
		inputFileBytes, err := os.ReadFile(filepath.Join(folder, e.Name()))
		if err != nil {
			return nil, err
		}
		files[part] = string(inputFileBytes)
	}
	return files, nil
}

// sameInputs reports whether the committed test holds exactly the inputs
// of the generated one, besides its recording.
func sameInputs(generated, committed, testName string) bool {
	want, err := testInputs(generated, testName)
	if err != nil {
		return false
	}
	have, err := testInputs(committed, testName)
	if err != nil || len(have) != len(want) {
		return false
	}
	for part, inputText := range want {
		if have[part] != inputText {
			return false
		}
	}
	return true
}

// committedGenerated returns the names of the generated tests in folder.
func committedGenerated(folder string) ([]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var names []string
	for _, e := range entries {
		testName, _, _ := strings.Cut(e.Name(), ".")
		if generatedName(testName) && !seen[testName] {
			seen[testName] = true
			names = append(names, testName)
		}
	}
	return names, nil
}

// compare generates the tests of agent into a temporary folder and calls
// found for each with whether the committed one has the same inputs. It
// returns the committed generated tests the table no longer has.
func compare(dir, agent string, found func(testName, generated string, same bool) error) ([]string, int, error) {
	generatedFolder, err := os.MkdirTemp("", "testgen-")
	if err != nil {
		return nil, 0, err
	}
	defer os.RemoveAll(generatedFolder)
	written, err := generate(dir, agent, generatedFolder)
	if err != nil {
		return nil, 0, err
	}
	committed := testFolder(dir, agent)
	want := map[string]bool{}
	for _, testName := range written {
		want[testName] = true
		if err := found(testName, generatedFolder, sameInputs(generatedFolder, committed, testName)); err != nil {
			return nil, 0, err
		}
	}
	names, err := committedGenerated(committed)
	if err != nil {
		return nil, 0, err
	}
	var stale []string
	for _, testName := range names {
		if !want[testName] {
			stale = append(stale, testName)
		}
	}
	return stale, len(written), nil
}

// checkTests fails when a committed test is missing, extra, has other
// inputs than the table gives, or has no recording.
func checkTests(dir, agent string) error {
	committed := testFolder(dir, agent)
	stale, count, err := compare(dir, agent, func(testName, _ string, same bool) error {
		if !same {
			return fmt.Errorf("%s-cx.test/%s differs from the table, run testgen -agent %s and record it", agent, testName, agent)
		}
		if _, err := os.Stat(filepath.Join(committed, testName+".tape.txt")); err != nil {
			return fmt.Errorf("%s-cx.test/%s is not recorded", agent, testName)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(stale) > 0 {
		return fmt.Errorf("%s-cx.test/%s is not in the table", agent, stale[0])
	}
	fmt.Printf("%s: %d generated tests match tests.table\n", agent, count)
	return nil
}

// testFilesRemove removes the files of the test name from folder.
func testFilesRemove(folder, testName string) error {
	paths, err := filepath.Glob(filepath.Join(folder, testName+".*"))
	if err != nil {
		return err
	}
	for _, path := range paths {
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	return nil
}

// update writes the tests whose inputs changed, removes the ones the table
// no longer has, and prints the names of the tests that need recording.
func update(dir, agent string) error {
	committed := testFolder(dir, agent)
	stale, _, err := compare(dir, agent, func(testName, generated string, same bool) error {
		if !same {
			if err := testFilesRemove(committed, testName); err != nil {
				return err
			}
			inputs, err := testInputs(generated, testName)
			if err != nil {
				return err
			}
			for part, inputText := range inputs {
				if err := os.WriteFile(filepath.Join(committed, testName+"."+part), []byte(inputText), 0o644); err != nil {
					return err
				}
			}
		}
		if _, err := os.Stat(filepath.Join(committed, testName+".tape.txt")); err != nil {
			fmt.Println(testName)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, testName := range stale {
		if err := testFilesRemove(committed, testName); err != nil {
			return err
		}
	}
	return nil
}
