package modelbackend

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// imageFileWrite writes a small PNG below root/spiffs and returns its bytes.
func imageFileWrite(t *testing.T, root, rest string, shade uint8) []byte {
	t.Helper()
	picture := image.NewGray(image.Rect(0, 0, 4, 4))
	picture.SetGray(1, 1, color.Gray{Y: shade})
	var b bytes.Buffer
	if err := png.Encode(&b, picture); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "spiffs", filepath.FromSlash(rest))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func hexSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

const imageRequest = `{"model":"m","max_tokens":10,"messages":[{"role":"user","content":[{"type":"image","source":{"type":"spiffs","path":"/spiffs/images/a.png"}},{"type":"text","text":"What is it?"}]}]}`

func TestFunctionalImageReferencesResolve(t *testing.T) {
	root := t.TempDir()
	data := imageFileWrite(t, root, "images/a.png", 200)
	resolved, images, err := ImageReferencesResolve([]byte(imageRequest), root)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(imageRequest, `{"type":"spiffs","path":"/spiffs/images/a.png"}`,
		`{"type":"base64","media_type":"image/png","data":"`+base64.StdEncoding.EncodeToString(data)+`"}`, 1)
	if string(resolved) != want {
		t.Fatalf("resolved\n%s\nwant\n%s", resolved, want)
	}
	if len(images) != 1 || images[0] != (Image{Path: "/spiffs/images/a.png", SHA256: hexSHA256(data), Bytes: len(data), MediaType: "image/png"}) {
		t.Fatalf("images %+v", images)
	}
	if line := ProviderReplyStatusLine(200, images, ""); line != "200\tnet-image\t/spiffs/images/a.png\t"+hexSHA256(data)+"\t"+strconv.Itoa(len(data))+"\timage/png" {
		t.Fatalf("status line %q", line)
	}
	plain := []byte(`{"model":"m","messages":[{"role":"user","content":"hi"}]}`)
	if ImageReferenceHas(plain) {
		t.Fatal("a request without images has a reference")
	}
	if line := ProviderReplyStatusLine(200, nil, ""); line != "200" {
		t.Fatalf("status line without images %q", line)
	}
}

func TestFunctionalImageReferencesRefused(t *testing.T) {
	root := t.TempDir()
	imageFileWrite(t, root, "images/a.png", 200)
	if err := os.WriteFile(filepath.Join(root, "spiffs", "notes.txt"), []byte("plain text"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"/spiffs/images/missing.png": "no such file",
		"/spiffs/../secret.png":      "below /spiffs/",
		"/etc/passwd":                "below /spiffs/",
		"/spiffs/notes.txt":          "is not one of image/png",
	}
	for path, want := range cases {
		body := strings.Replace(imageRequest, "/spiffs/images/a.png", path, 1)
		if _, _, err := ImageReferencesResolve([]byte(body), root); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v, want %q", path, err, want)
		}
	}
	odd := `{"messages":[{"role":"user","content":[{"type":"image","source":{"path":"/spiffs/images/a.png","type":"spiffs"}}]}]}`
	if _, _, err := ImageReferencesResolve([]byte(odd), root); err == nil {
		t.Error("a spiffs source in another form was passed on")
	}
	var reply struct {
		Type  string `json:"type"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_, _, err := ImageReferencesResolve([]byte(strings.Replace(imageRequest, "a.png", "missing.png", 1)), root)
	if json.Unmarshal(ImageErrorReply(err), &reply) != nil || reply.Type != "error" || !strings.Contains(reply.Error.Message, "missing.png") {
		t.Errorf("error reply %+v", reply)
	}
}

func TestFunctionalImageTapeCheck(t *testing.T) {
	root := t.TempDir()
	data := imageFileWrite(t, root, "images/a.png", 200)
	tape := []byte("inbound\ttelegram\t1\tWhat is it?\nnet-image\t/spiffs/images/a.png\t" + hexSHA256(data) + "\t99\timage/png\nnet-request\tu\t{}\n")
	if err := ImageTapeCheck(tape, root); err != nil {
		t.Fatal(err)
	}
	imageFileWrite(t, root, "images/a.png", 100)
	err := ImageTapeCheck(tape, root)
	if err == nil || !strings.Contains(err.Error(), "the host call log has "+hexSHA256(data)) {
		t.Fatalf("changed image: %v", err)
	}
	if err := os.Remove(filepath.Join(root, "spiffs", "images", "a.png")); err != nil {
		t.Fatal(err)
	}
	if err := ImageTapeCheck(tape, root); err == nil {
		t.Fatal("a missing image passed")
	}
}

func TestFunctionalImageOpenAITranslation(t *testing.T) {
	root := t.TempDir()
	data := imageFileWrite(t, root, "images/a.png", 200)
	resolved, _, err := ImageReferencesResolve([]byte(imageRequest), root)
	if err != nil {
		t.Fatal(err)
	}
	translated, err := AnthropicRequestToOpenAIConvert(resolved)
	if err != nil {
		t.Fatal(err)
	}
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
	if want := `{"role":"user","content":[{"type":"image_url","image_url":{"url":"` + dataURL + `"}},{"type":"text","text":"What is it?"}]}`; !strings.Contains(string(translated), want) {
		t.Fatalf("translated %s", translated)
	}
	back, err := AnthropicRequestFromOpenAI(translated)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(back), `{"type":"image","source":{"type":"base64","media_type":"image/png","data":"`+base64.StdEncoding.EncodeToString(data)+`"}}`) {
		t.Fatalf("back %s", back)
	}
	if _, err := AnthropicRequestToOpenAIConvert([]byte(imageRequest)); err == nil || !strings.Contains(err.Error(), `source "spiffs"`) {
		t.Fatalf("an unresolved reference translated: %v", err)
	}
}

// TestFunctionalImageReadConfinedToSpiffs reads images through symlinks. A
// link that stays below spiffs works, one that leaves it is refused, and a
// file over ImageBytesMost is refused.
func TestFunctionalImageReadConfinedToSpiffs(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	inside := imageFileWrite(t, root, "images/a.png", 200)
	imageFileWrite(t, outside, "secret.png", 100)
	links := map[string]string{
		"images/inside.png": "a.png",
		"images/file.png":   filepath.Join(outside, "spiffs", "secret.png"),
		"images/up.png":     "../../../" + filepath.Base(outside) + "/spiffs/secret.png",
		"outside":           filepath.Join(outside, "spiffs"),
	}
	for link, target := range links {
		if err := os.Symlink(target, filepath.Join(root, "spiffs", filepath.FromSlash(link))); err != nil {
			t.Fatal(err)
		}
	}
	if got, _, err := ImageRead(root, "/spiffs/images/inside.png"); err != nil || !bytes.Equal(got, inside) {
		t.Errorf("a link below spiffs: %v", err)
	}
	for _, path := range []string{"/spiffs/images/file.png", "/spiffs/images/up.png", "/spiffs/outside/secret.png"} {
		if got, _, err := ImageRead(root, path); err == nil || got != nil {
			t.Errorf("%s: read %d bytes through a link out of spiffs", path, len(got))
		}
	}
	large := append(append([]byte{}, inside...), make([]byte, ImageBytesMost)...)
	if err := os.WriteFile(filepath.Join(root, "spiffs", "large.png"), large, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ImageRead(root, "/spiffs/large.png"); err == nil || !strings.Contains(err.Error(), "more than the") {
		t.Errorf("a large image: %v", err)
	}
}
