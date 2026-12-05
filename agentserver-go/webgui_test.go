package agentserver

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// TestIntegrationWebGUIWasmGzip fetches the GUI wasm built into the server
// and from a -webgui folder that holds it plain, with and without gzip, and
// wants the same wasm each way.
func TestIntegrationWebGUIWasmGzip(t *testing.T) {
	packed, err := os.ReadFile("webgui/agent-server.wasm.gz")
	if err != nil {
		t.Fatal(err)
	}
	reader, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(plain, []byte("\x00asm")) {
		t.Fatal("webgui/agent-server.wasm.gz does not hold a wasm module")
	}
	plainDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(plainDir, "agent-server.wasm"), plain, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, webguiDir := range []string{"", plainDir} {
		_, h := serverTest(t, cxFake(t), func(o *serverOptions) { o.webguiDir = webguiDir })
		for _, acceptEncoding := range []string{"gzip", "identity"} {
			request, _ := http.NewRequest("GET", h.URL+"/agent-server.wasm", nil)
			request.Header.Set("Accept-Encoding", acceptEncoding)
			response, err := http.DefaultClient.Do(request)
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(response.Body)
			response.Body.Close()
			if err != nil {
				t.Fatal(err)
			}
			encoding := response.Header.Get("Content-Encoding")
			if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "application/wasm" {
				t.Fatalf("folder %q, %s: status %d, type %q", webguiDir, acceptEncoding, response.StatusCode, response.Header.Get("Content-Type"))
			}
			if acceptEncoding == "gzip" {
				if encoding != "gzip" {
					t.Fatalf("folder %q: Content-Encoding %q, want gzip", webguiDir, encoding)
				}
				if reader, err = gzip.NewReader(bytes.NewReader(body)); err != nil {
					t.Fatal(err)
				}
				if body, err = io.ReadAll(reader); err != nil {
					t.Fatal(err)
				}
			} else if encoding != "" {
				t.Fatalf("folder %q: Content-Encoding %q without gzip asked", webguiDir, encoding)
			}
			if !bytes.Equal(body, plain) {
				t.Fatalf("folder %q, %s: %d bytes differ from the wasm of %d bytes", webguiDir, acceptEncoding, len(body), len(plain))
			}
		}
	}
}
