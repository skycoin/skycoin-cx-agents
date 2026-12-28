package agentserver

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// TestIntegrationBackendProxy forwards a model request of a backend whose
// upstream is a .dmsg name only its proxy knows, as the skywire visor's
// dmsgweb is, and wants the request to arrive at the proxy for that name.
func TestIntegrationBackendProxy(t *testing.T) {
	const upstream = "http://modelkey.dmsg:18560/v1/messages"
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Method != http.MethodPost || r.URL.String() != upstream || r.Header.Get("x-api-key") != "" || len(body) == 0 {
			http.Error(w, "unexpected "+r.Method+" "+r.URL.String(), http.StatusBadRequest)
			return
		}
		w.Write([]byte(`{"proxied":true}`))
	}))
	defer proxy.Close()
	backendsFile := filepath.Join(t.TempDir(), "backends.txt")
	content := "backend modelkey\nprovider anthropic\nupstream " + upstream + "\nmodel claude-test\nproxy " + proxy.URL + "\n"
	if err := os.WriteFile(backendsFile, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	s, _ := serverTest(t, cxFake(t), func(o *serverOptions) { o.backendsFile = backendsFile })
	backend := s.backends["modelkey"]
	if backend == nil {
		t.Fatalf("backends %v have no modelkey", s.backendNames)
	}
	forwarded, err := s.backendForward(backend, api.Run{}, []byte(`{"model":"claude-test","messages":[]}`))
	if err != nil || forwarded.Status != http.StatusOK || string(forwarded.Reply) != `{"proxied":true}` {
		t.Fatalf("forward: %d %s %v", forwarded.Status, forwarded.Reply, err)
	}
	if _, err := backendsParse([]byte("backend x\nprovider anthropic\nmodel m\nproxy ftp://host\n")); err == nil {
		t.Fatal("a proxy that is not socks5 or http was taken")
	}
}
