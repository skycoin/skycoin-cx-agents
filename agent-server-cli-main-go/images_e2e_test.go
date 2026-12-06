package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// TestIntegrationImagePassThrough is the T59 server path: a message with an image in
// the sandbox gets an answer, the tape keeps the reference and a net-image
// record with the image's SHA-256 but not its bytes, the trace names the
// image by hash, and a replay passes until the image in the snapshot no
// longer matches the tape. A path outside /spiffs/ is refused at start.
func TestIntegrationImagePassThrough(t *testing.T) {
	cx := cxPath(t)
	e := e2eStart(t, cx)
	e.run("sandbox", "create", "pictures")
	image, err := os.ReadFile(filepath.Join("..", "imagebench-cx", "image-caption-shapes.spiffs+images+shapes.png"))
	if err != nil {
		t.Fatal(err)
	}
	imagePath := filepath.Join(t.TempDir(), "shapes.png")
	if err := os.WriteFile(imagePath, image, 0o600); err != nil {
		t.Fatal(err)
	}
	e.run("file", "put", "pictures", "/spiffs/images/shapes.png", imagePath)

	for _, agent := range []string{"femtoclaw", "zclaw"} {
		r := e.runStartWait("-sandbox", "pictures", "-agent", agent, "-image", "/spiffs/images/shapes.png", "-message", "Caption it. [[say Three red circles.]]", "-clock", "1796225984")
		if r.State != api.RunStateIdle || r.Turns[0].Answer != "Three red circles." || len(r.Turns[0].Images) != 1 {
			t.Fatalf("%s: run %s answer %q turn %+v", agent, r.State, r.Turns[0].Answer, r.Turns[0])
		}
		tape := string(e.tape(r.Identifier, 1))
		if !strings.Contains(tape, "\nnet-image\t/spiffs/images/shapes.png\t"+hexSHA256(image)+"\t") || !strings.Contains(tape, `\"type\":\"spiffs\"`) && !strings.Contains(tape, `"type":"spiffs"`) {
			t.Fatalf("%s: tape %s", agent, tape)
		}
		if strings.Contains(tape, "base64") {
			t.Fatalf("%s: the tape holds image bytes", agent)
		}
		log := e.run("-json", "log", r.Identifier, "-kind", "llm")
		if !strings.Contains(log, `"images":[{"sha256":"`+hexSHA256(image)) || strings.Contains(log, base64.StdEncoding.EncodeToString(image)) {
			t.Fatalf("%s: the trace does not name the image: %s", agent, log)
		}
		var started api.Run
		e.json(&started, "replay", r.Identifier, "-executor", "old")
		replayed := e.runWaitState(started.Identifier, api.RunStateFinished)
		if replayed.Replay == nil || !replayed.Replay.Same {
			t.Fatalf("%s: replay %+v", agent, replayed.Replay)
		}
	}

	if out, err := e.runErr("run", "start", "-sandbox", "pictures", "-agent", "femtoclaw", "-image", "/etc/passwd", "-message", "hi"); err == nil || !strings.Contains(out+err.Error(), "spiffs") {
		t.Fatalf("an image outside /spiffs/ was taken: %s %v", out, err)
	}
	missing := e.runStartWait("-sandbox", "pictures", "-agent", "femtoclaw", "-image", "/spiffs/images/none.png", "-message", "Caption it.", "-clock", "1796225984")
	if !bytes.Contains(e.tape(missing.Identifier, 1), []byte("net-reply\t400\t")) || !strings.Contains(missing.Turns[0].Answer, "Sorry") {
		t.Fatalf("missing image: answer %q", missing.Turns[0].Answer)
	}
}

func hexSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
