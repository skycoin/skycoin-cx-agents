// Command t1-cx-tools-deskrunner runs a cx program inside one process with
// cx.ProgramRun and answers its run client calls in Go, so cx-agent runs
// where no process can be started, such as the skywire wasm visor desk.
//
//	deskrunner [cx flags] FOLDER ++host-client-command=backendstore ++model-backend-url=URL ...
//
// FOLDER cx-agent runs the cx-agent sources built into deskrunner.
//
// An osproc.Run whose words start with the ++host-client-command of the
// arguments (backendstore when it has none) is answered as backendstore
// answers post, head and listdir. Any other command fails to start. A post
// goes through the proxy that HTTP_PROXY, HTTPS_PROXY or ALL_PROXY names,
// dialed on bottle's vnet, which is the desk's loopback. A replay makes no
// post, so it needs no network.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/0magnet/bottle/vnet"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"
	fileopcodes "github.com/skycoin/skycoin-cx/t5-cx-library-fileopcodes"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
)

// hostClientCommandDefault is the run client cx-agent calls when its
// arguments name none.
const hostClientCommandDefault = "backendstore"

// proxyDialTimeout bounds a dial to the proxy.
const proxyDialTimeout = 20 * time.Second

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: deskrunner [cx flags] FOLDER ++name=value ..., FOLDER cx-agent is built in")
		os.Exit(2)
	}
	os.Exit(programRun(os.Args[1:], os.Stdout, os.Stderr, httpClientMake(os.Getenv)))
}

// programRun runs the cx program of arguments and returns its exit code.
// The files are the host's, the working directory unless --sandbox names
// another, as cx.wasm would otherwise run on an empty ram disk.
func programRun(arguments []string, stdout, stderr io.Writer, client *http.Client) (code int) {
	arguments, err := builtInAgentArguments(arguments)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "deskrunner: writing the built in cx-agent:", err)
		return 2
	}
	clientWords, closed := api.RunClientCommandWords(hostClientCommandOf(arguments))
	if !closed || len(clientWords) == 0 {
		_, _ = fmt.Fprintln(stderr, "deskrunner: the ++host-client-command has no words")
		return 2
	}
	answerer := hostClientAnswerer{clientWords: clientWords, client: client, folder: sandboxOf(arguments)}
	defer func() {
		if recovered := recover(); recovered != nil {
			_, _ = fmt.Fprintf(stderr, "cx panic: %v\n", recovered)
			code = 2
		}
	}()
	code = cx.ProgramRun(append([]string{"--file-system=os"}, arguments...), cx.ProgramRunOptions{
		ProgramRunOptionsStdoutWriter:     stdout,
		ProgramRunOptionsStderrWriter:     stderr,
		ProgramRunOptionsOsprocCommandRun: answerer.osprocAnswer,
	})
	if code == int(valuetypes.CXRuntimeStopped) {
		return 1
	}
	return code
}

// hostClientCommandOf is the last ++host-client-command of arguments.
func hostClientCommandOf(arguments []string) string {
	command := hostClientCommandDefault
	for _, argument := range arguments {
		if commandText, found := strings.CutPrefix(argument, "++host-client-command="); found {
			command = commandText
		}
	}
	return command
}

// sandboxOf is the last --sandbox of arguments, empty for the working
// directory.
func sandboxOf(arguments []string) string {
	folder := ""
	for _, argument := range arguments {
		if sandboxText, found := strings.CutPrefix(strings.TrimLeft(argument, "-"), "sandbox="); found && strings.HasPrefix(argument, "-") {
			folder = sandboxText
		}
	}
	return folder
}

// hostClientAnswerer answers the osproc.Run calls of one program run.
type hostClientAnswerer struct {
	clientWords []string
	client      *http.Client
	// folder is where a relative osproc directory starts, the sandbox of
	// the program, as cx runs a process there.
	folder string
}

// osprocAnswer answers osproc.Run: a run client command with what
// backendstore prints and its exit code, any other command as a program
// that did not start.
func (answerer hostClientAnswerer) osprocAnswer(command []byte, _ int32, timeoutMs int32, directory []byte) (runError int32, exitCode int32, answer []byte) {
	words, closed := api.RunClientCommandWords(string(command))
	switch {
	case !closed:
		return fileopcodes.OsprocRunStartFailed, 0, nil
	case len(words) == 0:
		return fileopcodes.OsprocRunEmptyCommand, 0, nil
	case len(words) <= len(answerer.clientWords) || !slices.Equal(words[:len(answerer.clientWords)], answerer.clientWords):
		return fileopcodes.OsprocRunStartFailed, 0, nil
	}
	ctx := context.Background()
	if timeoutMs > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(timeoutMs)*time.Millisecond)
		defer cancel()
	}
	folder := string(directory)
	if !filepath.IsAbs(folder) {
		folder = filepath.Join(answerer.folder, folder)
	}
	output, err := answerer.hostClientOutput(ctx, folder, words[len(answerer.clientWords):])
	if err != nil {
		return 0, 1, []byte("deskrunner: " + err.Error() + "\n")
	}
	return 0, 0, output
}

// hostClientOutput is what backendstore prints for operationWords, run in
// directory.
func (answerer hostClientAnswerer) hostClientOutput(ctx context.Context, directory string, operationWords []string) ([]byte, error) {
	operation := operationWords[0]
	if operation != "post" && operation != "head" && operation != "listdir" {
		return nil, fmt.Errorf("the client operation %q is not post, head or listdir", operation)
	}
	flags := flag.NewFlagSet(operation, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	requestURL := flags.String("url", "", "URL to post to or send HEAD to")
	body := flags.String("body", "", "file holding the request body")
	root := flags.String("root", "", "folder to list, or holding the spiffs/ folder of the image references")
	if err := flags.Parse(operationWords[1:]); err != nil {
		return nil, err
	}
	path := func(fileName string) string {
		if filepath.IsAbs(fileName) {
			return fileName
		}
		return filepath.Join(directory, fileName)
	}
	switch operation {
	case "post":
		return answerer.hostClientPost(ctx, *requestURL, path(*body), path(*root))
	case "head":
		return answerer.hostClientHead(ctx, *requestURL), nil
	case "listdir":
		if *root == "" {
			*root = "spiffs"
		}
		listing, err := api.RunClientListDirText(path(*root))
		return []byte(listing), err
	}
	return nil, fmt.Errorf("the client operation %q is not post, head or listdir", operation)
}

// hostClientPost posts the request in bodyPath to requestURL and answers
// the status line and the reply, as backendstore post prints them. The
// images the request names are read below imageRoot.
func (answerer hostClientAnswerer) hostClientPost(ctx context.Context, requestURL, bodyPath, imageRoot string) ([]byte, error) {
	body, err := os.ReadFile(bodyPath)
	if err != nil {
		return nil, err
	}
	var images []modelbackend.Image
	if modelbackend.ImageReferenceHas(body) {
		resolved, found, err := modelbackend.ImageReferencesResolve(body, imageRoot)
		if err != nil {
			answer := fmt.Appendf(nil, "%d\n", http.StatusBadRequest)
			return append(answer, modelbackend.ImageErrorReply(err)...), nil
		}
		body, images = resolved, found
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, requestURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := answerer.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	reply, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	answer := fmt.Appendln(nil, modelbackend.ImageStatusLine(response.StatusCode, images))
	return append(answer, reply...), nil
}

// hostClientHead answers "ok" and the Date header of a HEAD to requestURL
// on two lines, or "error", as backendstore head prints them.
func (answerer hostClientAnswerer) hostClientHead(ctx context.Context, requestURL string) []byte {
	request, err := http.NewRequestWithContext(ctx, http.MethodHead, requestURL, nil)
	if err != nil {
		return []byte("error\n")
	}
	response, err := answerer.client.Do(request)
	if err != nil {
		return []byte("error\n")
	}
	_ = response.Body.Close()
	return []byte("ok\n" + response.Header.Get("Date"))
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
			return vnet.DialTimeout(network, address, proxyDialTimeout)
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
