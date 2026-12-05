package agentserverapi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFunctionalRunClientCommandWords(t *testing.T) {
	words, closed := RunClientCommandWords("'/a b/agent-server' client -run r1 \"x\"y\tpost\n")
	want := []string{"/a b/agent-server", "client", "-run", "r1", "xy", "post"}
	if !closed || strings.Join(words, "|") != strings.Join(want, "|") {
		t.Fatalf("words %q, %v", words, closed)
	}
	if _, closed := RunClientCommandWords("'open"); closed {
		t.Fatal("an unterminated quote was accepted")
	}
}

func TestFunctionalRunClientListDirText(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"b.txt", "notes/a.txt", "a.cx"} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	listing, err := RunClientListDirText(root)
	if err != nil {
		t.Fatal(err)
	}
	if want := "a.cx\nb.txt\nnotes/a.txt\n"; listing != want {
		t.Fatalf("listing %q, want %q", listing, want)
	}
}
