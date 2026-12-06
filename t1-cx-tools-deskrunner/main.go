// Command t1-cx-tools-deskrunner runs a cx program inside one process with
// cxprogramhost, so cx-agent runs where no process can be started, such as
// the skywire wasm visor desk.
//
//	deskrunner [cx flags] FOLDER ++host-client-command=backendstore ++model-backend-url=URL ...
//
// FOLDER cx-agent runs the cx-agent sources built into deskrunner. A post
// goes through the proxy that HTTP_PROXY, HTTPS_PROXY or ALL_PROXY names,
// dialed on bottle's vnet, which is the desk's loopback.
package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/0magnet/bottle/vnet"

	"github.com/skycoin/skycoin-cx-agents/cxprogramhost-go"
)

// proxyDialTimeoutSeconds bounds a dial to the proxy.
const proxyDialTimeoutSeconds = 20

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: deskrunner [cx flags] FOLDER ++name=value ..., FOLDER cx-agent is built in")
		os.Exit(2)
	}
	os.Exit(programRun(os.Args[1:], os.Stdout, os.Stderr, httpClientMake(os.Getenv)))
}

// programRun runs the cx program of arguments and returns its exit code.
func programRun(arguments []string, stdout, stderr io.Writer, client *http.Client) int {
	code := cxprogramhost.Run(arguments, cxprogramhost.RunOptions{
		RunOptionsStdoutWriter: stdout,
		RunOptionsStderrWriter: stderr,
		RunOptionsHTTPClient:   client,
	})
	if cxprogramhost.RunStopped(code) {
		return 1
	}
	return code
}

// httpClientMake is the client of the posts. When getenv names a proxy, a
// request goes to it, dialed on vnet: in a page Go would otherwise use
// fetch, which CORS stops, and the desk's proxy listens on vnet.
func httpClientMake(getenv func(string) string) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = func(request *http.Request) (*url.URL, error) {
		proxy := proxyOf(getenv, request.URL.Scheme)
		if proxy == "" {
			return nil, nil
		}
		return url.Parse(proxy)
	}
	if proxyOf(getenv, "http") != "" || proxyOf(getenv, "https") != "" {
		transport.DialContext = func(_ context.Context, network, address string) (net.Conn, error) {
			return vnet.DialTimeout(network, address, proxyDialTimeoutSeconds*time.Second)
		}
	}
	return &http.Client{Transport: transport}
}

// proxyOf is the proxy getenv names for a URL of scheme: HTTPS_PROXY or
// HTTP_PROXY, then ALL_PROXY, in upper or lower case.
func proxyOf(getenv func(string) string, scheme string) string {
	names := []string{"HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"}
	if scheme == "https" {
		names = []string{"HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy"}
	}
	for _, variableName := range names {
		if proxyURL := getenv(variableName); proxyURL != "" {
			return proxyURL
		}
	}
	return ""
}
