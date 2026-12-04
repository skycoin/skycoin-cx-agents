package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	cxagents "github.com/skycoin/skycoin-cx-agents"
)

// builtInAgentName is the folder argument that runs the cx-agent built into
// deskrunner, so the desk needs no copy of the sources.
const builtInAgentName = "cx-agent"

// builtInAgentArguments replaces a cx-agent folder argument with the path of
// the built in sources, written out fresh for this run.
func builtInAgentArguments(arguments []string) ([]string, error) {
	for index, argument := range arguments {
		if strings.HasPrefix(argument, "-") || strings.HasPrefix(argument, "+") {
			continue
		}
		if argument != builtInAgentName {
			return arguments, nil
		}
		folder, err := builtInAgentWrite(filepath.Join(os.TempDir(), "deskrunner-cx-agent"))
		if err != nil {
			return nil, err
		}
		replaced := slices.Clone(arguments)
		replaced[index] = folder
		return replaced, nil
	}
	return arguments, nil
}

// builtInAgentWrite writes the built in cx-agent folder under root and
// returns its path.
func builtInAgentWrite(root string) (string, error) {
	if err := os.RemoveAll(root); err != nil {
		return "", err
	}
	err := fs.WalkDir(cxagents.CxAgentFolder, "t0-cx-agent-cx", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(root, filepath.FromSlash(path))
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		content, err := cxagents.CxAgentFolder.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, content, 0o644)
	})
	return filepath.Join(root, "t0-cx-agent-cx"), err
}
