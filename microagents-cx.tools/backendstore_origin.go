package main

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
)

// serveAPIKeyRead is the provider key of serve: the trimmed contents of
// keyFile when one is named, else the value of the variable keyEnv.
func serveAPIKeyRead(keyFile, keyEnv string) (string, error) {
	if keyFile == "" {
		return os.Getenv(keyEnv), nil
	}
	keyFileBytes, err := os.ReadFile(keyFile)
	if err != nil {
		return "", fmt.Errorf("-api-key-file: %w", err)
	}
	key := strings.TrimSpace(string(keyFileBytes))
	if key == "" {
		return "", errors.New("-api-key-file: the file is empty")
	}
	return key, nil
}

// originGate lets a browser page of an allowed origin use serve. It answers
// the CORS preflight, including the private network one of Chrome for a page
// that calls 127.0.0.1, and refuses every request whose Origin is not
// allowed, so another page cannot spend the key with a no-cors post. A
// request without Origin, as cx and the app send, passes unchanged.
// https://fetch.spec.whatwg.org/#http-cors-protocol
// https://wicg.github.io/private-network-access/#headers
type originGate struct {
	origins []string
	next    http.Handler
}

// originGateParse reads -allow-origin, a comma separated list of origins
// such as https://skycoin.github.io, or * for any origin.
func originGateParse(list string, next http.Handler) (*originGate, error) {
	gate := &originGate{next: next}
	for _, origin := range strings.Split(list, ",") {
		origin = strings.TrimSpace(origin)
		if origin == "" {
			continue
		}
		if origin != "*" && (strings.HasSuffix(origin, "/") || !strings.Contains(origin, "://")) {
			return nil, fmt.Errorf("-allow-origin: %q is not an origin such as https://example.com", origin)
		}
		gate.origins = append(gate.origins, origin)
	}
	return gate, nil
}

func (g *originGate) originAllowed(origin string) bool {
	return slices.Contains(g.origins, "*") || slices.Contains(g.origins, origin)
}

func (g *originGate) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin == "" {
		g.next.ServeHTTP(w, r)
		return
	}
	w.Header().Add("Vary", "Origin")
	if !g.originAllowed(origin) {
		http.Error(w, "origin "+origin+" is not in -allow-origin", http.StatusForbidden)
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	if r.Method != http.MethodOptions || r.Header.Get("Access-Control-Request-Method") == "" {
		g.next.ServeHTTP(w, r)
		return
	}
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
	if headers := r.Header.Get("Access-Control-Request-Headers"); headers != "" {
		w.Header().Set("Access-Control-Allow-Headers", headers)
	}
	if r.Header.Get("Access-Control-Request-Private-Network") == "true" {
		w.Header().Set("Access-Control-Allow-Private-Network", "true")
	}
	w.Header().Set("Access-Control-Max-Age", "600")
	w.WriteHeader(http.StatusNoContent)
}

// serveTokenRead is the token of serve -token-file, empty when none is named.
func serveTokenRead(tokenFile string) (string, error) {
	if tokenFile == "" {
		return "", nil
	}
	tokenFileBytes, err := os.ReadFile(tokenFile)
	if err != nil {
		return "", fmt.Errorf("-token-file: %w", err)
	}
	token := strings.TrimSpace(string(tokenFileBytes))
	if token == "" {
		return "", errors.New("-token-file: the file is empty")
	}
	return token, nil
}

// serveListenCheck refuses a listen address that is not loopback when serve
// has no token, because anyone who reaches it could spend the key.
func serveListenCheck(address, token string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("-listen: %w", err)
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if token == "" && host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return fmt.Errorf("-listen %s is not a loopback address, and serve without -token-file answers anyone who reaches it", address)
	}
	return nil
}

// serveTokenGate passes only a request that carries the token of serve as
// "Authorization: Bearer TOKEN" or "x-api-key: TOKEN", the two headers the
// provider APIs use, so a client sets the token as its key.
type serveTokenGate struct {
	token string
	next  http.Handler
}

func (g *serveTokenGate) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	bearer, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if subtle.ConstantTimeCompare([]byte(bearer), []byte(g.token)) != 1 && subtle.ConstantTimeCompare([]byte(r.Header.Get("x-api-key")), []byte(g.token)) != 1 {
		http.Error(w, "serve needs its -token-file token as the key of the request", http.StatusUnauthorized)
		return
	}
	g.next.ServeHTTP(w, r)
}
