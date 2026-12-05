package main

import (
	"bytes"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnswerChecks(t *testing.T) {
	cases := []struct {
		kind, want, answer string
		pass               bool
	}{
		{"answer-has", "circle", "Three red Circles.", true},
		{"answer-has", "yellow|gold", "black, red and gold", true},
		{"answer-has", "triangle", "a green star", false},
		{"answer-equals", "7", " 7\n", true},
		{"answer-equals", "7", "7.", true},
		{"answer-equals", "7", "There are 7.", false},
		{"answer-equals", "CX-7319", "cx-7319", false},
	}
	for _, tc := range cases {
		if err := answerCheck(tc.kind, tc.want, tc.answer); (err == nil) != tc.pass {
			t.Errorf("%s %q on %q: %v", tc.kind, tc.want, tc.answer, err)
		}
	}
}

// imageTaskConfig is a config of the image task set of the repository.
func imageTaskConfig(t *testing.T) (*config, []string) {
	t.Helper()
	c := &config{root: "..", taskSet: "imagebench-cx"}
	entries, err := os.ReadDir(filepath.Join(c.root, c.taskSet))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if name, found := strings.CutSuffix(e.Name(), ".prompt.txt"); found {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		t.Fatal("no image tasks")
	}
	return c, names
}

// TestImageTasksJudged checks each image task: its meta reads, the
// solution passes, the negative control and the starting files fail, and
// its message has no CX reference.
func TestImageTasksJudged(t *testing.T) {
	c, names := imageTaskConfig(t)
	for _, name := range names {
		task, err := c.taskMetaRead(name)
		if err != nil {
			t.Fatal(err)
		}
		if task.images == "" {
			t.Errorf("%s has no images", name)
		}
		if solved, note, err := solutionJudge(c, name, "solution.json"); err != nil || solved != "yes" {
			t.Errorf("%s: the solution is judged %s %s %v", name, solved, note, err)
		}
		if _, problem := negativeControlCheck(c, name); problem != "" {
			t.Errorf("%s: %s", name, problem)
		}
		if problem := startingFilesCheck(c, name); problem != "" {
			t.Errorf("%s: %s", name, problem)
		}
		message, err := taskUserRequestText(c, name, "femtoclaw")
		if err != nil || strings.Contains(message, "CX") && !strings.Contains(name, "read-text") {
			t.Errorf("%s: message %q %v", name, message, err)
		}
	}
}

// TestNoImageBytesInCX checks that no CX source of an agent touches base64
// or image bytes, and that the tapes of the image runs hold references,
// never the image itself.
func TestNoImageBytesInCX(t *testing.T) {
	sources, err := filepath.Glob(filepath.Join("..", "*-cx*", "*.cx"))
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range sources {
		data, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(string(data)), "base64") {
			t.Errorf("%s mentions base64; images are built by the client, not in CX", source)
		}
	}
	tapes, err := filepath.Glob(filepath.Join("..", "codingbench-cx.*", "*image-*.tape.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(tapes) == 0 {
		t.Fatal("no tapes of image tasks")
	}
	for _, path := range tapes {
		tape, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(tape, []byte(`\"type\":\"base64\"`)) || bytes.Contains(tape, []byte(`"type":"base64"`)) || !bytes.Contains(tape, []byte("\nnet-image\t")) {
			t.Errorf("%s: an image tape holds image bytes or no net-image record", path)
		}
	}
}

// TestPostAttachesImages posts a request with an image reference through
// runPost to a fake backend, which must get the base64 bytes, and checks
// the status line the agent reads. A missing image is refused with 400
// and nothing is sent.
func TestPostAttachesImages(t *testing.T) {
	var received []byte
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received, _ = io.ReadAll(r.Body)
		io.WriteString(w, `{"content":[{"type":"text","text":"ok"}]}`)
	}))
	defer backend.Close()
	dir := t.TempDir()
	image, err := os.ReadFile(filepath.Join("..", "imagebench-cx", "image-caption-shapes.spiffs+images+shapes.png"))
	if err != nil {
		t.Fatal(err)
	}
	filesWrite(t, dir, map[string]string{
		"spiffs/images/shapes.png": string(image),
		"request.json":             `{"messages":[{"role":"user","content":[{"type":"image","source":{"type":"spiffs","path":"/spiffs/images/shapes.png"}},{"type":"text","text":"Caption it."}]}]}`,
		"missing.json":             `{"messages":[{"role":"user","content":[{"type":"image","source":{"type":"spiffs","path":"/spiffs/images/none.png"}},{"type":"text","text":"Caption it."}]}]}`,
	})
	post := func(body string) string {
		t.Helper()
		stdout := os.Stdout
		read, write, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		os.Stdout = write
		postErr := runPost([]string{"-url", backend.URL, "-body", filepath.Join(dir, body), "-root", dir})
		write.Close()
		os.Stdout = stdout
		output, _ := io.ReadAll(read)
		if postErr != nil {
			t.Fatal(postErr)
		}
		return string(output)
	}
	output := post("request.json")
	status, _, _ := strings.Cut(output, "\n")
	fields := strings.Split(status, "\t")
	if len(fields) != 6 || fields[0] != "200" || fields[1] != "net-image" || fields[2] != "/spiffs/images/shapes.png" || fields[5] != "image/png" {
		t.Fatalf("status line %q", status)
	}
	if !bytes.Contains(received, []byte(base64.StdEncoding.EncodeToString(image))) || bytes.Contains(received, []byte(`"spiffs"`)) {
		t.Fatalf("the backend got %s", received)
	}
	received = nil
	output = post("missing.json")
	if !strings.HasPrefix(output, "400\n") || !strings.Contains(output, "none.png") || received != nil {
		t.Fatalf("missing image: %q, backend got %s", output, received)
	}
}

// TestImageReplayRefusesAChangedImage replays the scripted image run with
// one image changed by a byte: the replay must fail on the hash before it
// runs the agent.
func TestImageReplayRefusesAChangedImage(t *testing.T) {
	real := realCX(t)
	root := t.TempDir()
	for _, folder := range []string{"t0-femtoclaw-cx", "imagebench-cx"} {
		if err := os.CopyFS(filepath.Join(root, folder), os.DirFS(filepath.Join("..", folder))); err != nil {
			t.Fatal(err)
		}
	}
	runs, err := filepath.Abs(filepath.Join("..", "codingbench-cx.test"))
	if err != nil {
		t.Fatal(err)
	}
	c := &config{root: root, runs: runs, run: "scripted-stub-images", cx: real.cx, backendstore: "backendstore", taskNames: []string{"image-caption-shapes"}, tasksGiven: true, agents: []string{"femtoclaw"}, agentsGiven: true}
	if err := replay(c); err != nil {
		t.Fatalf("the unchanged replay: %v", err)
	}
	image := filepath.Join(root, "imagebench-cx", "image-caption-shapes.spiffs+images+shapes.png")
	data, err := os.ReadFile(image)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(image, append(data, 0), 0o644); err != nil {
		t.Fatal(err)
	}
	c = &config{root: root, runs: runs, run: "scripted-stub-images", cx: real.cx, backendstore: "backendstore", taskNames: []string{"image-caption-shapes"}, tasksGiven: true, agents: []string{"femtoclaw"}, agentsGiven: true}
	status := filepath.Join(t.TempDir(), "status.txt")
	c.status = status
	if err := replay(c); err == nil {
		t.Fatal("the replay with a changed image passed")
	}
	lines, _ := os.ReadFile(status)
	if !strings.Contains(string(lines), "FAIL") || !strings.Contains(string(lines), "the tape recorded") {
		t.Fatalf("status %s", lines)
	}
}
