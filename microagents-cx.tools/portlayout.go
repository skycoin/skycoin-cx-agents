// Command portlayout checks the file layout rule R13 of an agent folder: each
// file is named n0001-name.cx, numbered from 1 in byte order, or in the
// system layout N00101-system-object.cx, and holds one function, one type
// with its methods, the methods of one type declared earlier, or one
// group of constants or variables. It uses only names declared in files
// that sort before it, so byte order is import order and there are no
// cycles. A folder in the system layout also keeps nouns and verbs apart
// (skycoin-cx-agents #27), which nounVerbCheck states, and names no file
// with a generic word, which fileNameGenericCheck states.
//
//	portlayout DIR
package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// fileNameGenericWords are the words that say nothing of what a file holds.
// A file in the system layout is N00101-system-object-what.cx, where what
// names the operation or content (the lead developer, 2026-12-04).
var fileNameGenericWords = []string{"operations", "values", "update", "helpers", "common", "misc", "types"}

// portlayoutGenericAllowlist lists the files, by their path from the
// repository root, that still carry a generic word. It only shrinks.
//
//go:embed portlayout-generic-allowlist.txt
var portlayoutGenericAllowlist string

// fileNameGenericCheck reports each file of a folder in the system layout
// whose name holds a generic word, or ends in state with nothing after it,
// unless the allowlist names it.
func fileNameGenericCheck(paths []string) (problems []string) {
	allowed := map[string]bool{}
	for _, line := range strings.Split(portlayoutGenericAllowlist, "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			allowed[line] = true
		}
	}
	for _, path := range paths {
		m := systemFileNamePattern.FindStringSubmatch(filepath.Base(path))
		if m == nil || fileNameAllowed(allowed, path) {
			continue
		}
		words := strings.Split(m[3], "-")
		for _, word := range words {
			for _, generic := range fileNameGenericWords {
				if word == generic {
					problems = append(problems, fmt.Sprintf("%s: %q says nothing of what the file holds; name the operation or content", filepath.Base(path), word))
				}
			}
		}
		if words[len(words)-1] == "state" {
			problems = append(problems, filepath.Base(path)+": a name that ends in state says nothing of what it holds; name the content")
		}
	}
	return problems
}

// fileNameAllowed reports whether the allowlist names path by its path from
// the repository root.
func fileNameAllowed(allowed map[string]bool, path string) bool {
	slashed := filepath.ToSlash(path)
	for entry := range allowed {
		if strings.HasSuffix(slashed, "/"+entry) {
			return true
		}
	}
	return false
}

var (
	fileNamePattern       = regexp.MustCompile(`^n[0-9]{4}-[a-z0-9-]+\.cx$`)
	systemFileNamePattern = regexp.MustCompile(`^N([0-9]{3})([0-9]{2})-([a-z0-9]+(?:-[a-z0-9]+)*)\.cx$`)
	funcPattern           = regexp.MustCompile(`(?m)^func\s+([A-Za-z_][A-Za-z0-9_]*)`)
	methodPattern         = regexp.MustCompile(`(?m)^func\s*\(\s*\w+\s+\*?([A-Za-z_][A-Za-z0-9_]*)\s*\)`)
	typePattern           = regexp.MustCompile(`(?m)^type\s+([A-Za-z_][A-Za-z0-9_]*)`)
	varPattern            = regexp.MustCompile(`(?m)^var\s+([A-Za-z_][A-Za-z0-9_]*)`)
	constPattern          = regexp.MustCompile(`(?m)^const\s+([A-Za-z_][A-Za-z0-9_]*)`)
	constGroupPattern     = regexp.MustCompile(`(?ms)^const\s*\((.*?)^\)`)
	constMemberPattern    = regexp.MustCompile(`(?m)^\s*([A-Za-z_][A-Za-z0-9_]*)`)
	identPattern          = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)
	packagePattern        = regexp.MustCompile(`(?m)^package\s+(\w+)`)
	globalPattern         = regexp.MustCompile(`(?m)^var\s`)
	importPattern         = regexp.MustCompile(`(?m)^import\s+"([A-Za-z0-9_]+)"`)
)

// nounVerbFile is what nounVerbCheck needs of one file of a folder in the
// system layout.
type nounVerbFile struct {
	fileName    string
	packageName string
	types       int
	nouns       int
	verbs       int
	globals     int
	mainFunc    bool
	stateType   bool
}

// nounVerbCheck checks the rule of skycoin-cx-agents #27 on a folder in the
// system layout. A noun file declares types, constants or variables and no
// function. A verb file declares functions or methods and no type. In each
// hundred the nouns come before the verbs. A library, a package other than
// main, declares the type State, and has no main, no system and no global.
func nounVerbCheck(files []nounVerbFile) (problems []string) {
	verbSeen := map[string]bool{}
	library := false
	stateDeclared := false
	for _, file := range files {
		hundred := file.fileName[:4]
		if file.nouns > 0 && file.verbs > 0 {
			problems = append(problems, file.fileName+": declares a noun and a verb; a noun file has no function, a verb file no type")
		} else if file.nouns > 0 && verbSeen[hundred] {
			problems = append(problems, file.fileName+": a noun after the verbs of its hundred; the nouns of a system come first")
		}
		if file.verbs > 0 {
			verbSeen[hundred] = true
		}
		if file.packageName == "main" {
			continue
		}
		library = true
		if file.mainFunc {
			problems = append(problems, file.fileName+": a library has no main")
		}
		if strings.Contains(file.fileName, "-system-") {
			problems = append(problems, file.fileName+": a library has no system, only main has systems")
		}
		if file.globals > 0 {
			problems = append(problems, file.fileName+": a library has no global; its State is handed to its operations")
		}
		if file.stateType {
			stateDeclared = true
		}
	}
	if library && !stateDeclared {
		problems = append(problems, "a library declares its State")
	}
	return problems
}

// moduleImportCheck checks that a library, a folder whose package is not
// main, imports no module of the repository at any tier, only the sys
// packages of cx. Only the program imports the libraries
// (skycoin-cx-agents #27).
func moduleImportCheck(paths []string) (problems []string) {
	for _, path := range paths {
		source, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		m := packagePattern.FindStringSubmatch(string(source))
		if m == nil || m[1] == "main" {
			continue
		}
		for _, m := range importPattern.FindAllStringSubmatch(string(source), -1) {
			problems = append(problems, fmt.Sprintf("%s: a library imports %s; a library imports no module, only the program imports libraries", filepath.Base(path), m[1]))
		}
	}
	return problems
}

type portFile struct {
	fileName string
	code     string
	declared []string
}

func portlayoutMain() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: portlayout DIR")
		os.Exit(2)
	}
	paths, err := filepath.Glob(filepath.Join(os.Args[1], "*.cx"))
	if err != nil || len(paths) == 0 {
		fmt.Fprintln(os.Stderr, "portlayout: no .cx files")
		os.Exit(2)
	}
	sort.Strings(paths)

	var files []portFile
	var nounVerbFiles []nounVerbFile
	var problems []string
	declaredIn := map[string]int{}
	systemLayout := strings.HasPrefix(filepath.Base(paths[0]), "N")
	if systemLayout {
		problems = append(problems, systemNumberingCheck(paths)...)
	}
	for i, path := range paths {
		fileName := filepath.Base(path)
		if !systemLayout && !fileNamePattern.MatchString(fileName) {
			problems = append(problems, fileName+": name is not n0001-name.cx")
		}
		want := fmt.Sprintf("n%04d-", i+1)
		if !systemLayout && !strings.HasPrefix(fileName, want) {
			problems = append(problems, fileName+": expected number "+want)
		}
		source, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		code := stripCommentsAndStrings(string(source))
		packageName := ""
		if m := packagePattern.FindStringSubmatch(code); m != nil {
			packageName = m[1]
		}
		code = packagePattern.ReplaceAllString(code, "")
		funcs := funcPattern.FindAllStringSubmatch(code, -1)
		types := typePattern.FindAllStringSubmatch(code, -1)
		vars := varPattern.FindAllStringSubmatch(code, -1)
		vars = append(vars, constPattern.FindAllStringSubmatch(code, -1)...)
		for _, constGroup := range constGroupPattern.FindAllStringSubmatch(code, -1) {
			vars = append(vars, constMemberPattern.FindAllStringSubmatch(constGroup[1], -1)...)
		}
		if systemLayout {
			methods := len(methodPattern.FindAllStringSubmatch(code, -1))
			mainFunc := false
			for _, f := range funcs {
				mainFunc = mainFunc || f[1] == "main"
			}
			stateType := false
			for _, t := range types {
				stateType = stateType || t[1] == "State"
			}
			nounVerbFiles = append(nounVerbFiles, nounVerbFile{
				fileName:    fileName,
				packageName: packageName,
				types:       len(types),
				nouns:       len(types) + len(vars),
				verbs:       len(funcs) + methods,
				globals:     len(globalPattern.FindAllString(code, -1)),
				mainFunc:    mainFunc,
				stateType:   stateType,
			})
		}
		single := (len(funcs) == 1 && len(types) == 0 && len(vars) == 0) ||
			(len(types) == 1 && len(funcs) == 0 && len(vars) == 0) ||
			(len(vars) >= 1 && len(funcs) == 0 && len(types) == 0) ||
			(len(funcs) == 0 && len(types) == 0 && len(vars) == 0 && methodsOfOneType(code))
		if !single {
			problems = append(problems, fmt.Sprintf("%s: %d funcs, %d types, %d constants and vars; want one func, one type, the methods of one type or one constant group", fileName, len(funcs), len(types), len(vars)))
		}
		file := portFile{fileName: fileName, code: code}
		for _, group := range [][][]string{funcs, types, vars} {
			for _, m := range group {
				if previous, taken := declaredIn[m[1]]; taken {
					problems = append(problems, fmt.Sprintf("%s: %s already declared in %s", fileName, m[1], files[previous].fileName))
				}
				declaredIn[m[1]] = i
				file.declared = append(file.declared, m[1])
			}
		}
		files = append(files, file)
	}

	for i, file := range files {
		seen := map[string]bool{}
		for _, ident := range identPattern.FindAllString(file.code, -1) {
			at, declared := declaredIn[ident]
			if declared && at > i && !seen[ident] {
				seen[ident] = true
				problems = append(problems, fmt.Sprintf("%s uses %s, declared later in %s", file.fileName, ident, files[at].fileName))
			}
		}
	}

	problems = append(problems, nounVerbCheck(nounVerbFiles)...)
	if systemLayout {
		problems = append(problems, fileNameGenericCheck(paths)...)
	}
	problems = append(problems, moduleImportCheck(paths)...)
	problems = append(problems, fileListCheck(os.Args[1], files)...)
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Println(p)
		}
		os.Exit(1)
	}
	if systemLayout {
		fmt.Printf("%d files in %d systems, one declaration each, every name declared before use, all in FILES.txt\n", len(files), len(systemNames(paths)))
		return
	}
	fmt.Printf("%d files, one declaration each, every name declared before use, all in FILES.txt\n", len(files))
}

// systemNumberingCheck checks the names of a folder in the system layout of
// skycoin-cx-agents #16: NSSSFF-system-object.cx, where SSS numbers the
// system from 1 and FF its files from 1. A system is the common word prefix
// of its files, so each hundred holds one system and no system takes two.
// A file named only for its system holds the type the system is named for.
func systemNumberingCheck(paths []string) (problems []string) {
	system, file := 1, 0
	for _, path := range paths {
		fileName := filepath.Base(path)
		m := systemFileNamePattern.FindStringSubmatch(fileName)
		if m == nil {
			problems = append(problems, fileName+": name is not N00101-system-object.cx")
			continue
		}
		systemIndex, _ := strconv.Atoi(m[1])
		fileIndex, _ := strconv.Atoi(m[2])
		switch {
		case systemIndex == system && fileIndex == file+1:
			file = fileIndex
		case systemIndex == system+1 && fileIndex == 1:
			system, file = systemIndex, 1
		default:
			problems = append(problems, fmt.Sprintf("%s: expected N%03d%02d or N%03d01", fileName, system, file+1, system+1))
		}
	}
	taken := map[string]string{}
	names := systemNames(paths)
	systemIndexTexts := make([]string, 0, len(names))
	for systemIndexText := range names {
		systemIndexTexts = append(systemIndexTexts, systemIndexText)
	}
	sort.Strings(systemIndexTexts)
	for _, systemIndexText := range systemIndexTexts {
		if names[systemIndexText] == "" {
			problems = append(problems, "system N"+systemIndexText+": its files share no name prefix")
		} else if other, found := taken[names[systemIndexText]]; found {
			problems = append(problems, fmt.Sprintf("system %s is in both N%s and N%s", names[systemIndexText], other, systemIndexText))
		}
		taken[names[systemIndexText]] = systemIndexText
	}
	return problems
}

// systemNames maps the number of each system of a folder in the system
// layout to its name, the longest common word prefix of its files. The
// system of a single file is its name without the last word.
func systemNames(paths []string) map[string]string {
	words := map[string][]string{}
	counts := map[string]int{}
	for _, path := range paths {
		m := systemFileNamePattern.FindStringSubmatch(filepath.Base(path))
		if m == nil {
			continue
		}
		parts := strings.Split(m[3], "-")
		counts[m[1]]++
		common, found := words[m[1]]
		if !found {
			words[m[1]] = parts
			continue
		}
		n := 0
		for n < len(common) && n < len(parts) && common[n] == parts[n] {
			n++
		}
		words[m[1]] = common[:n]
	}
	names := map[string]string{}
	for systemIndexText, common := range words {
		if counts[systemIndexText] == 1 && len(common) > 0 {
			common = common[:len(common)-1]
		}
		names[systemIndexText] = strings.Join(common, "-")
	}
	return names
}

// fileListCheck checks that FILES.txt of dir names every .cx file in
// order, one line each as "NAME  SENTENCE", after its heading paragraph.
func fileListCheck(dir string, files []portFile) (problems []string) {
	text, err := os.ReadFile(filepath.Join(dir, "FILES.txt"))
	if err != nil {
		return []string{"FILES.txt: " + err.Error()}
	}
	var listed []string
	for _, line := range strings.Split(string(text), "\n") {
		listedFileName, sentence, found := strings.Cut(line, "  ")
		if found && strings.HasSuffix(listedFileName, ".cx") {
			if !strings.HasSuffix(sentence, ".") {
				problems = append(problems, "FILES.txt: the line of "+listedFileName+" is not a full sentence")
			}
			listed = append(listed, listedFileName)
		}
	}
	if len(listed) != len(files) {
		problems = append(problems, fmt.Sprintf("FILES.txt lists %d files, the folder holds %d", len(listed), len(files)))
		return problems
	}
	for i, file := range files {
		if listed[i] != file.fileName {
			problems = append(problems, fmt.Sprintf("FILES.txt line %d names %s, the folder's file is %s", i+1, listed[i], file.fileName))
		}
	}
	return problems
}

// stripCommentsAndStrings blanks line comments and the contents of string
// literals, so names inside them do not count as uses.
// methodsOfOneType reports whether code holds methods and all of them have
// the same receiver type: an operations file kept apart from its noun file.
func methodsOfOneType(code string) bool {
	methods := methodPattern.FindAllStringSubmatch(code, -1)
	for _, m := range methods {
		if m[1] != methods[0][1] {
			return false
		}
	}
	return len(methods) > 0
}

func stripCommentsAndStrings(source string) string {
	var out strings.Builder
	for i := 0; i < len(source); i++ {
		switch {
		case source[i] == '/' && i+1 < len(source) && source[i+1] == '/':
			for i < len(source) && source[i] != '\n' {
				i++
			}
			out.WriteByte('\n')
		case source[i] == '"':
			out.WriteString(`""`)
			for i++; i < len(source) && source[i] != '"'; i++ {
				if source[i] == '\\' {
					i++
				}
			}
		default:
			out.WriteByte(source[i])
		}
	}
	return out.String()
}
