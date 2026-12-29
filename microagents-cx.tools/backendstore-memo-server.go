// Command backendstore is the memoizing model backend of the micro agent
// replay rig. It stores each model response under the SHA-256 of the exact
// request bytes in a bbolt file.
//
//	backendstore serve -store F -mode record|replay [-upstream URL]
//	backendstore stub
//	backendstore post -url URL -body FILE
//	backendstore head -url URL
//	backendstore list -store F
//	backendstore stop -url URL
//	backendstore listdir -root DIR
//	backendstore mkdir -root DIR -path-file F
//	backendstore import -tape F -store F
//	backendstore tool -name run_cx|check -input F -cx CX -spiffs DIR -checks DIR -task TASK
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"

	bolt "go.etcd.io/bbolt"

	modelstub "github.com/skycoin/skycoin-cx-agents/modelstub-go"
)

var (
	responsesBucket = []byte("responses")
	statusesBucket  = []byte("statuses")
	requestsBucket  = []byte("requests")
)

const stopPath = "/backendstore/stop"

func backendstoreMain() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "serve":
		err = runServe(os.Args[2:])
	case "stub":
		err = runStub(os.Args[2:])
	case "post":
		err = runPost(os.Args[2:])
	case "head":
		runHead(os.Args[2:])
	case "list":
		err = runList(os.Args[2:])
	case "stop":
		err = runStop(os.Args[2:])
	case "listdir":
		err = runListDirectory(os.Args[2:])
	case "mkdir":
		err = runParentFolderMake(os.Args[2:])
	case "import":
		err = runImport(os.Args[2:])
	case "tool":
		err = runTool(os.Args[2:])
	case "trace":
		err = runTrace(os.Args[2:])
	case "image-check":
		err = runImageCheck(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "backendstore:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: backendstore serve|stub|post|head|list|stop|listdir|mkdir|import|tool|trace|image-check [flags]")
	os.Exit(2)
}

// memoServer answers the model requests of a port. With memo it keeps each
// reply in db under modelbackend.StoreKey, and in replay it answers from db alone.
// Without memo it forwards every request and keeps nothing.
type memoServer struct {
	db          *bolt.DB
	memo        bool
	replay      bool
	provider    string
	model       string
	cache       bool
	maxTokens   int
	reasoning   json.RawMessage
	upstream    string
	apiKey      string
	apiVersion  string
	missMu      sync.Mutex
	missedKeys  []string
	stopChannel chan struct{}
	log         *serveLog
	trace       *serveTrace
}

// forward sends a request to the provider, with the model of -model when
// one is set and the cache breakpoints of RequestCacheMark with -cache. Only
// this copy changes, the store and the tape keep the port's request.
func (s *memoServer) forward(body []byte) (modelbackend.ProviderReply, error) {
	var err error
	if s.model != "" {
		if body, err = modelbackend.RequestModelSet(body, s.model); err != nil {
			return modelbackend.ProviderReply{}, err
		}
	}
	if s.maxTokens > 0 || s.reasoning != nil {
		if body, err = modelbackend.RequestLimitsSet(body, s.maxTokens, s.reasoning); err != nil {
			return modelbackend.ProviderReply{}, err
		}
	}
	if s.cache && s.provider == modelbackend.ProviderAnthropic {
		if body, err = modelbackend.RequestCacheMark(body); err != nil {
			return modelbackend.ProviderReply{}, err
		}
	}
	return modelbackend.Forward(s.provider, s.upstream, s.apiKey, s.apiVersion, body)
}

// keyOf is the store key of a request: its provider, the model it goes to,
// the reply limit and reasoning of the forwarded copy, and its bytes.
func (s *memoServer) keyOf(body []byte) string {
	model := s.model
	if model == "" {
		model = modelbackend.RequestModel(body)
	}
	return modelbackend.StoreKey(s.provider, model, s.maxTokens, s.reasoning, body)
}

func (s *memoServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == stopPath {
		w.WriteHeader(http.StatusOK)
		close(s.stopChannel)
		return
	}
	arrival := time.Now()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	body, stream, err := requestStreamStrip(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	forwarded, errStatus, err := s.answer(body)
	if err != nil {
		http.Error(w, err.Error(), errStatus)
		return
	}
	status, response := forwarded.Status, forwarded.Reply
	if err := s.trace.exchangeWrite("http://"+r.Host+r.URL.Path, body, status, response, arrival); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := s.log.roundWrite("http://"+r.Host+r.URL.Path, body, status, response, arrival); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if stream && status == http.StatusOK {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(status)
		err = anthropicReplyEventsWrite(w, response)
	} else {
		w.Header().Set("Content-Type", "application/json")
		if forwarded.RetryAfterSecondsText != "" {
			w.Header().Set("Retry-After", forwarded.RetryAfterSecondsText)
		}
		w.WriteHeader(status)
		_, err = w.Write(response)
	}
	s.log.replyEnd(err)
}

// answer is the reply to a request, from the store or the provider, or the
// HTTP status of the error that kept it from one.
func (s *memoServer) answer(body []byte) (modelbackend.ProviderReply, int, error) {
	if !s.memo {
		forwarded, err := s.forward(body)
		return forwarded, http.StatusBadGateway, err
	}
	key := s.keyOf(body)
	status, response, found, err := s.lookup(key)
	if err != nil {
		return modelbackend.ProviderReply{}, http.StatusInternalServerError, err
	}
	// A record run whose stored reply was unusable asks the provider again, since
	// the agent repeats that request.
	if found && (s.replay || modelbackend.ProviderReplyUsable(status, response)) {
		return modelbackend.ProviderReply{Status: status, Reply: response}, 0, nil
	}
	if s.replay {
		s.missMu.Lock()
		s.missedKeys = append(s.missedKeys, key)
		s.missMu.Unlock()
		fmt.Fprintf(os.Stderr, "backendstore: replay miss %s (%d request bytes)\n", key, len(body))
		return modelbackend.ProviderReply{}, http.StatusBadGateway, errors.New("backendstore: replay miss " + key)
	}
	forwarded, err := s.forward(body)
	if err != nil {
		return modelbackend.ProviderReply{}, http.StatusBadGateway, err
	}
	if err := s.store(key, body, forwarded.Status, forwarded.Reply); err != nil {
		return modelbackend.ProviderReply{}, http.StatusInternalServerError, err
	}
	return forwarded, 0, nil
}

func (s *memoServer) lookup(key string) (int, []byte, bool, error) {
	var status int
	var response []byte
	err := s.db.View(func(tx *bolt.Tx) error {
		responses := tx.Bucket(responsesBucket)
		statuses := tx.Bucket(statusesBucket)
		if responses == nil || statuses == nil {
			return nil
		}
		stored := responses.Get([]byte(key))
		if stored == nil {
			return nil
		}
		response = append([]byte(nil), stored...)
		code, err := strconv.Atoi(string(statuses.Get([]byte(key))))
		status = code
		return err
	})
	return status, response, response != nil, err
}

func (s *memoServer) store(key string, request []byte, status int, response []byte) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		for bucketName, bucketBytes := range map[string][]byte{
			string(responsesBucket): response,
			string(statusesBucket):  []byte(strconv.Itoa(status)),
			string(requestsBucket):  request,
		} {
			bucket, err := tx.CreateBucketIfNotExists([]byte(bucketName))
			if err != nil {
				return err
			}
			if err := bucket.Put([]byte(key), bucketBytes); err != nil {
				return err
			}
		}
		return nil
	})
}

// listenAndWrite listens on address and writes the URL of the listener to
// addressFile, so a runner can pass port 0 and learn the port.
func listenAndWrite(address, addressFile string) (net.Listener, error) {
	ln, err := net.Listen("tcp", address)
	if err != nil {
		return nil, err
	}
	if addressFile != "" {
		url := "http://" + ln.Addr().String()
		if err := os.WriteFile(addressFile+".tmp", []byte(url+"\n"), 0o644); err != nil {
			return nil, err
		}
		if err := os.Rename(addressFile+".tmp", addressFile); err != nil {
			return nil, err
		}
	}
	return ln, nil
}

func serveUntilStop(ln net.Listener, httpEndpoint http.Handler, stop chan struct{}) error {
	server := &http.Server{Handler: httpEndpoint, ReadHeaderTimeout: 10 * time.Second}
	errs := make(chan error, 1)
	go func() { errs <- server.Serve(ln) }()
	select {
	case err := <-errs:
		return err
	case <-stop:
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return server.Shutdown(ctx)
}

func runServe(args []string) error {
	flags := flag.NewFlagSet("serve", flag.ExitOnError)
	storePath := flags.String("store", "", "bbolt store file, not used with -memo=false")
	mode := flags.String("mode", "replay", "record or replay, with -memo")
	memo := flags.Bool("memo", true, "keep each reply in -store and answer from it; false forwards every request live and keeps nothing")
	provider := flags.String("provider", modelbackend.ProviderAnthropic, "API of -upstream: anthropic (Messages), openai (chat completions, also Ollama and llama.cpp) or openrouter (chat completions)")
	model := flags.String("model", "", "model every request goes to, instead of the one the port names")
	cache := flags.Bool("cache", true, "anthropic provider: mark the system prompt of each forwarded request for prompt caching; the store and the host call log keep the request unmarked")
	address := flags.String("listen", "127.0.0.1:0", "listen address")
	maxTokens := flags.Int("max-tokens", 0, "max_tokens of every forwarded request instead of the port's, 0 keeps the port's; the store and the host call log keep the port's request")
	reasoning := flags.String("reasoning", "default", "openrouter provider: off or low sets the reasoning field of every forwarded request, default sends none")
	addressFile := flags.String("address-file", "", "file that receives the server URL once it listens")
	upstream := flags.String("upstream", "", "URL of the provider's API that a live request goes to, e.g. "+modelbackend.ProviderDefaultUpstream[modelbackend.ProviderAnthropic]+", "+modelbackend.ProviderDefaultUpstream[modelbackend.ProviderOpenAI]+" or "+modelbackend.ProviderDefaultUpstream[modelbackend.ProviderOpenRouter])
	apiKeyEnv := flags.String("api-key-env", "ANTHROPIC_API_KEY", "environment variable holding the provider's API key, none for a local server; OPENROUTER_API_KEY by default for openrouter")
	apiKeyFile := flags.String("api-key-file", "", "file holding the provider's API key, read once at start instead of -api-key-env; keep it mode 0600")
	allowOrigin := flags.String("allow-origin", "", "comma separated origins of browser pages that may use this serve, such as https://skycoin.github.io, or * for any; a request from any other origin is refused")
	tokenFile := flags.String("token-file", "", "file holding a token every request must carry as its key (Authorization: Bearer or x-api-key); needed for a -listen address that is not loopback, since serve spends the provider key for whoever reaches it")
	apiVersion := flags.String("api-version", "2023-06-01", "anthropic-version header sent to the anthropic provider")
	tracePath := flags.String("trace", "", "file that receives an llm event and its tool events per request, the NDJSON trace of skycoin-cx-agents agenttrace-go")
	tapePath := flags.String("tape", "", "file that receives a net-request and a net-reply line per request in the form of a host call log, for a client that writes none")
	metricsPath := flags.String("metrics", "", "file that receives the round times of the requests in the codingbench metrics format")
	flags.Parse(args)
	if _, known := modelbackend.ProviderDefaultUpstream[*provider]; !known {
		return fmt.Errorf("unknown provider %q, want %s, %s or %s", *provider, modelbackend.ProviderAnthropic, modelbackend.ProviderOpenAI, modelbackend.ProviderOpenRouter)
	}
	reasoningField, err := modelbackend.ReasoningJSON(*reasoning)
	if err != nil {
		return err
	}
	if reasoningField != nil && *provider != modelbackend.ProviderOpenRouter {
		return errors.New("-reasoning off or low needs -provider openrouter")
	}
	keySet := false
	flags.Visit(func(f *flag.Flag) { keySet = keySet || f.Name == "api-key-env" })
	if *provider == modelbackend.ProviderOpenRouter && !keySet {
		*apiKeyEnv = "OPENROUTER_API_KEY"
	}
	apiKey, err := serveAPIKeyRead(*apiKeyFile, *apiKeyEnv)
	if err != nil {
		return err
	}
	token, err := serveTokenRead(*tokenFile)
	if err != nil {
		return err
	}
	if err := serveListenCheck(*address, token); err != nil {
		return err
	}
	server := &memoServer{
		memo:        *memo,
		provider:    *provider,
		model:       *model,
		cache:       *cache,
		maxTokens:   *maxTokens,
		reasoning:   reasoningField,
		upstream:    *upstream,
		apiKey:      apiKey,
		apiVersion:  *apiVersion,
		stopChannel: make(chan struct{}),
		log:         serveLogStart(*tapePath, *metricsPath),
	}
	if server.trace, err = serveTraceStart(*tracePath); err != nil {
		return err
	}
	if *memo {
		if *storePath == "" {
			return errors.New("serve needs -store, or -memo=false")
		}
		if *mode != "record" && *mode != "replay" {
			return fmt.Errorf("unknown mode %q", *mode)
		}
		server.replay = *mode == "replay"
		if server.replay {
			if _, err := os.Stat(*storePath); err != nil {
				return err
			}
		}
		db, err := bolt.Open(*storePath, 0o644, &bolt.Options{Timeout: 5 * time.Second, ReadOnly: server.replay})
		if err != nil {
			return err
		}
		defer db.Close()
		server.db = db
	} else if *storePath != "" {
		return errors.New("-memo=false keeps no store and forwards every request, so it takes no -store")
	}
	ln, err := listenAndWrite(*address, *addressFile)
	if err != nil {
		return err
	}
	var served http.Handler = server
	if token != "" {
		served = &serveTokenGate{token: token, next: server}
	}
	gate, err := originGateParse(*allowOrigin, served)
	if err != nil {
		return err
	}
	if err := serveUntilStop(ln, gate, server.stopChannel); err != nil {
		return err
	}
	if err := server.trace.finish(); err != nil {
		return err
	}
	if err := server.log.finish(); err != nil {
		return err
	}
	if len(server.missedKeys) > 0 {
		return fmt.Errorf("%d replay misses", len(server.missedKeys))
	}
	return nil
}

func runPost(args []string) error {
	flags := flag.NewFlagSet("post", flag.ExitOnError)
	url := flags.String("url", "", "URL to post to")
	bodyPath := flags.String("body", "", "file holding the request body")
	root := flags.String("root", ".", "folder holding the spiffs/ folder the image references of the request name")
	flags.Parse(args)
	body, err := os.ReadFile(*bodyPath)
	if err != nil {
		return err
	}
	var images []modelbackend.Image
	if modelbackend.ImageReferenceHas(body) {
		resolved, found, err := modelbackend.ImageReferencesResolve(body, *root)
		if err != nil {
			fmt.Printf("%d\n", http.StatusBadRequest)
			os.Stdout.Write(modelbackend.ImageErrorReply(err))
			return nil
		}
		body, images = resolved, found
	}
	resp, err := http.Post(*url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	response, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	fmt.Println(modelbackend.ProviderReplyStatusLine(resp.StatusCode, images, modelbackend.RetryAfterSecondsTextRead(resp.Header.Get("Retry-After"), time.Now())))
	os.Stdout.Write(response)
	return nil
}

// runImageCheck checks the net-image records of a tape against the images
// below -root before a replay, which never reads them itself.
func runImageCheck(args []string) error {
	flags := flag.NewFlagSet("image-check", flag.ExitOnError)
	tapePath := flags.String("tape", "tape.txt", "the host call log to check")
	root := flags.String("root", ".", "folder holding spiffs/")
	flags.Parse(args)
	tape, err := os.ReadFile(*tapePath)
	if err != nil {
		return err
	}
	return modelbackend.ImageTapeCheck(tape, *root)
}

func runStop(args []string) error {
	flags := flag.NewFlagSet("stop", flag.ExitOnError)
	url := flags.String("url", "", "server URL")
	tokenFile := flags.String("token-file", "", "the -token-file of the serve to stop")
	flags.Parse(args)
	token, err := serveTokenRead(*tokenFile)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, strings.TrimSuffix(*url, "/")+stopPath, nil)
	if err != nil {
		return err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func runList(args []string) error {
	flags := flag.NewFlagSet("list", flag.ExitOnError)
	storePath := flags.String("store", "", "bbolt store file")
	flags.Parse(args)
	db, err := bolt.Open(*storePath, 0o644, &bolt.Options{Timeout: 5 * time.Second, ReadOnly: true})
	if err != nil {
		return err
	}
	defer db.Close()
	return db.View(func(tx *bolt.Tx) error {
		responses := tx.Bucket(responsesBucket)
		if responses == nil {
			return nil
		}
		statuses := tx.Bucket(statusesBucket)
		requests := tx.Bucket(requestsBucket)
		var keys []string
		responses.ForEach(func(k, _ []byte) error {
			keys = append(keys, string(k))
			return nil
		})
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Printf("%s status=%s request=%d response=%d\n", k,
				statuses.Get([]byte(k)), len(requests.Get([]byte(k))), len(responses.Get([]byte(k))))
		}
		return nil
	})
}

// stubServer serves the stub in the request and reply format of a provider.
type stubServer struct {
	format         string
	headFile       string
	attemptCounter modelstub.RequestAttemptCounter
	trace          *serveTrace
	stopChannel    chan struct{}
}

func (s *stubServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == stopPath {
		w.WriteHeader(http.StatusOK)
		close(s.stopChannel)
		return
	}
	arrival := time.Now()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if reply, found := modelstub.HeadDirective(body); found && s.headFile != "" {
		if err := os.WriteFile(s.headFile, []byte(reply), 0o644); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	answer, err := modelbackend.StubReplyInFormat(s.format, body, s.attemptCounter.AttemptCountNext("", body))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if answer.ConnectionDropped {
		panic(http.ErrAbortHandler)
	}
	status, reply := answer.Status, answer.Body
	if err := s.trace.exchangeWrite("http://"+r.Host+r.URL.Path, body, status, reply, arrival); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if answer.RetryAfterText != "" {
		w.Header().Set("Retry-After", answer.RetryAfterText)
	}
	w.WriteHeader(status)
	w.Write(reply)
}

func runStub(args []string) error {
	flags := flag.NewFlagSet("stub", flag.ExitOnError)
	address := flags.String("listen", "127.0.0.1:0", "listen address")
	addressFile := flags.String("address-file", "", "file that receives the server URL once it listens")
	format := flags.String("format", modelbackend.ProviderAnthropic, "request and reply format of the stub: anthropic or openai")
	headFile := flags.String("head-file", "", "file that receives what backendstore head prints for a [[head ...]] directive")
	tracePath := flags.String("trace", "", "file that receives an llm event and its tool events per request, as serve -trace")
	flags.Parse(args)
	ln, err := listenAndWrite(*address, *addressFile)
	if err != nil {
		return err
	}
	if _, known := modelbackend.ProviderDefaultUpstream[*format]; !known {
		return fmt.Errorf("unknown format %q", *format)
	}
	server := &stubServer{format: *format, headFile: *headFile, stopChannel: make(chan struct{})}
	if server.trace, err = serveTraceStart(*tracePath); err != nil {
		return err
	}
	if err := serveUntilStop(ln, server, server.stopChannel); err != nil {
		return err
	}
	return server.trace.finish()
}

// runHead sends a HEAD request and prints "ok" and the Date header on two
// lines, or "error" when the request fails. When head-reply.txt exists in
// the working folder it prints that file instead, which the stub writes
// for a [[head ...]] directive. It is the live side of the
// net-head wrapper, which a port uses for the HTTP Date clock fallback.
func runHead(args []string) {
	flags := flag.NewFlagSet("head", flag.ExitOnError)
	url := flags.String("url", "", "URL to send HEAD to")
	flags.Parse(args)
	if reply, err := os.ReadFile(headReplyFile); err == nil {
		os.Stdout.Write(reply)
		return
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Head(*url)
	if err != nil {
		fmt.Println("error")
		return
	}
	resp.Body.Close()
	fmt.Printf("ok\n%s", resp.Header.Get("Date"))
}

// runListDirectory prints the regular files under root, recursively, as paths
// relative to root, one per line in byte order. SPIFFS has no directories,
// only names with slashes in them, so this is the listing a device shows.
// The port's dir-list wrapper and the C harness's readdir shim use it.
func runListDirectory(args []string) error {
	flags := flag.NewFlagSet("listdir", flag.ExitOnError)
	root := flags.String("root", "spiffs", "directory to list")
	flags.Parse(args)
	names, err := listFiles(*root)
	if err != nil {
		return err
	}
	for _, fileName := range names {
		fmt.Println(fileName)
	}
	return nil
}

func listFiles(root string) ([]string, error) {
	var names []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			names = append(names, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(names)
	return names, err
}

// runImport fills a store from the net-request and net-reply records of a
// tape. A port in record mode writes those records for exactly the requests
// the record store saw, so the result answers the same requests.
func runImport(args []string) error {
	flags := flag.NewFlagSet("import", flag.ExitOnError)
	tapePath := flags.String("tape", "tape.txt", "tape file")
	storePath := flags.String("store", "store.bolt", "bbolt store file to create")
	provider := flags.String("provider", modelbackend.ProviderAnthropic, "provider the host call log was made with, part of the store key")
	model := flags.String("model", "", "model the host call log was made with when serve had -model, part of the store key")
	flags.Parse(args)
	tape, err := os.ReadFile(*tapePath)
	if err != nil {
		return err
	}
	db, err := bolt.Open(*storePath, 0o644, &bolt.Options{Timeout: 5 * time.Second})
	if err != nil {
		return err
	}
	defer db.Close()
	s := &memoServer{db: db, provider: *provider, model: *model}
	var request []byte
	for _, line := range strings.Split(string(tape), "\n") {
		fields := strings.Split(line, "\t")
		switch {
		case fields[0] == "net-request" && len(fields) == 3:
			request = []byte(agenttrace.TapeUnescape(fields[2]))
		case fields[0] == "net-reply" && len(fields) == 3 && request != nil:
			status, err := strconv.Atoi(fields[1])
			if err != nil {
				return err
			}
			if err := s.store(s.keyOf(request), request, status, []byte(agenttrace.TapeUnescape(fields[2]))); err != nil {
				return err
			}
			request = nil
		}
	}
	return nil
}

// headReplyFile is the file in the working folder that backendstore head
// answers from when it exists, instead of sending the request.
const headReplyFile = "head-reply.txt"

// runParentFolderMake makes the missing folders above the file that the file
// of -path-file names, for a write_file into a new folder.
func runParentFolderMake(args []string) error {
	flags := flag.NewFlagSet("mkdir", flag.ExitOnError)
	root := flags.String("root", "spiffs", "folder to make folders below")
	pathFile := flags.String("path-file", "", "file holding the path of the file to write")
	flags.Parse(args)
	return api.RunClientParentFolderMake(*root, *pathFile)
}
