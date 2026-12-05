package agentserver

import (
	"bytes"
	"compress/gzip"
	"embed"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"sync"
)

// webguiFiles are the web GUI: index.html, style.css and loader.js, and
// agent-server.wasm and wasm_exec.js once make server has built them.
//
//go:embed webgui
var webguiFiles embed.FS

// webguiServe serves the GUI at /, same origin as the API (question 2).
// With -webgui DIR it serves DIR instead, for GUI work and tests.
func (s *server) webguiServe() http.Handler {
	var files fs.FS
	if s.options.webguiDir != "" {
		files = os.DirFS(s.options.webguiDir)
	} else {
		files, _ = fs.Sub(webguiFiles, "webgui")
	}
	fileServer := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "no-referrer")
		header.Set("Cache-Control", "no-cache")
		if strings.HasSuffix(r.URL.Path, ".wasm") {
			header.Set("Content-Type", "application/wasm")
			header.Add("Vary", "Accept-Encoding")
			if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
				if packed := webguiGzip(files, strings.TrimPrefix(r.URL.Path, "/")); packed != nil {
					header.Set("Content-Encoding", "gzip")
					w.Write(packed)
					return
				}
			}
		}
		fileServer.ServeHTTP(w, r)
	})
}

var (
	webguiGzipMu    sync.Mutex
	webguiGzipFiles = map[string][]byte{}
)

// webguiGzip is a file of the GUI compressed with gzip, made once. The
// wasm is about a quarter of its size compressed.
func webguiGzip(files fs.FS, fileName string) []byte {
	webguiGzipMu.Lock()
	defer webguiGzipMu.Unlock()
	if packed, found := webguiGzipFiles[fileName]; found {
		return packed
	}
	content, err := fs.ReadFile(files, fileName)
	if err != nil {
		return nil
	}
	var out bytes.Buffer
	writer, _ := gzip.NewWriterLevel(&out, gzip.BestCompression)
	writer.Write(content)
	writer.Close()
	webguiGzipFiles[fileName] = out.Bytes()
	return out.Bytes()
}
