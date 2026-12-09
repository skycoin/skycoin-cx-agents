//go:build darwin || linux

// Command cx-role stages and runs one native CX role with a private provider proxy.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type AgentRoleOptionsDef struct {
	RepositoryDirectory, WorkDirectory, InputDirectory, PromptPath string
	Model, Upstream, Provider, CredentialEnvironment               string
	Images                                                         AgentImagePathsDef
	MaxTokens                                                      int
	TimeoutSeconds                                                 float64
}

type AgentImagePathsDef struct{ Paths []string }

func (Images *AgentImagePathsDef) String() string { return strings.Join(Images.Paths, ",") }
func (Images *AgentImagePathsDef) Set(Text string) error {
	Images.Paths = append(Images.Paths, Text)
	return nil
}

type AgentRunManifestDef struct {
	Model          string   `json:"model"`
	Provider       string   `json:"provider"`
	MaxReplyTokens int      `json:"max_reply_tokens"`
	ImagePaths     []string `json:"image_paths"`
	ExitCode       int      `json:"exit_code"`
	ElapsedSeconds float64  `json:"elapsed_seconds"`
	CostUSD        *float64 `json:"cost_usd"`
	Status         string   `json:"status"`
}

type AgentCommandDef struct {
	Command  *exec.Cmd
	Finished chan struct{}
	Failure  error // Read only after Finished closes.
}

func AgentEnvironmentRead() []string {
	Environment := []string{}
	for _, Key := range []string{"PATH", "HOME", "LANG", "LC_ALL", "TZ", "TMPDIR"} {
		if Text, Present := os.LookupEnv(Key); Present {
			Environment = append(Environment, Key+"="+Text)
		}
	}
	return Environment
}

func AgentRepositoryFind() string {
	Executable, _ := os.Executable()
	Current, _ := os.Getwd()
	for _, Start := range []string{filepath.Dir(Executable), Current} {
		for Directory := Start; Directory != ""; Directory = filepath.Dir(Directory) {
			if Entry, Failure := os.Stat(filepath.Join(Directory, "t0-cx-agent-cx")); Failure == nil && Entry.IsDir() {
				return Directory
			}
			if filepath.Dir(Directory) == Directory {
				break
			}
		}
	}
	return Current
}

func AgentArgumentsRead(Arguments []string, Output io.Writer) (AgentRoleOptionsDef, error) {
	Options := AgentRoleOptionsDef{}
	Flags := flag.NewFlagSet("cx-role", flag.ContinueOnError)
	Flags.SetOutput(Output)
	Flags.StringVar(&Options.RepositoryDirectory, "repository", AgentRepositoryFind(), "CX repository containing build/microagents executables")
	Flags.StringVar(&Options.WorkDirectory, "work", "", "new directory; never reused")
	Flags.StringVar(&Options.InputDirectory, "input-directory", "", "regular files and directories to stage")
	Flags.StringVar(&Options.PromptPath, "prompt", "", "UTF-8 task text file")
	Flags.Var(&Options.Images, "image", "relative staged image path; repeat in presentation order")
	Flags.StringVar(&Options.Model, "model", "", "provider model identifier")
	Flags.StringVar(&Options.Upstream, "upstream", "", "full provider completion endpoint")
	Flags.StringVar(&Options.Provider, "provider", "openai", "openai, anthropic, or openrouter")
	Flags.StringVar(&Options.CredentialEnvironment, "api-key-env", "OPENAI_API_KEY", "credential variable name; empty for no authentication")
	Flags.IntVar(&Options.MaxTokens, "max-tokens", 16000, "maximum reply tokens")
	Flags.Float64Var(&Options.TimeoutSeconds, "timeout", 1800, "agent timeout in seconds")
	if Failure := Flags.Parse(Arguments); Failure != nil {
		return Options, Failure
	}
	if Flags.NArg() != 0 {
		return Options, fmt.Errorf("unexpected positional arguments")
	}
	for _, Required := range []struct{ Flag, Text string }{{"work", Options.WorkDirectory}, {"input-directory", Options.InputDirectory}, {"prompt", Options.PromptPath}, {"model", Options.Model}, {"upstream", Options.Upstream}} {
		if Required.Text == "" {
			return Options, fmt.Errorf("--%s is required", Required.Flag)
		}
	}
	if Options.Provider != "openai" && Options.Provider != "anthropic" && Options.Provider != "openrouter" {
		return Options, fmt.Errorf("unsupported provider")
	}
	if Options.MaxTokens <= 0 || Options.TimeoutSeconds <= 0 || math.IsNaN(Options.TimeoutSeconds) || math.IsInf(Options.TimeoutSeconds, 0) || Options.TimeoutSeconds >= float64(math.MaxInt64)/float64(time.Second) {
		return Options, fmt.Errorf("max-tokens and timeout must be positive finite values within range")
	}
	return Options, nil
}

func AgentInputsCopy(SourceDirectory, SandboxDirectory string) error {
	Entry, Failure := os.Lstat(SourceDirectory)
	if Failure != nil {
		return Failure
	}
	if !Entry.IsDir() {
		return fmt.Errorf("input-directory must be a real directory, not a symlink")
	}
	Root, Failure := os.OpenRoot(SourceDirectory)
	if Failure != nil {
		return Failure
	}
	defer func() { _ = Root.Close() }()
	Paths := []string{}
	Failure = fs.WalkDir(Root.FS(), ".", func(Relative string, Entry fs.DirEntry, Failure error) error {
		if Failure != nil {
			return Failure
		}
		if !Entry.IsDir() && !Entry.Type().IsRegular() {
			return fmt.Errorf("inputs must contain only regular files and directories: %s", Relative)
		}
		if Relative != "." {
			Paths = append(Paths, Relative)
		}
		return nil
	})
	if Failure != nil {
		return Failure
	}
	if Failure = os.Mkdir(SandboxDirectory, 0700); Failure != nil {
		return Failure
	}
	for _, Relative := range Paths {
		Entry, Failure := Root.Lstat(Relative)
		if Failure != nil {
			return Failure
		}
		Destination := filepath.Join(SandboxDirectory, filepath.FromSlash(Relative))
		if Entry.IsDir() {
			if Failure = os.Mkdir(Destination, 0700); Failure != nil {
				return Failure
			}
			continue
		}
		// Root confines ancestor traversal; no-follow rejects a swapped final symlink.
		// Nonblocking open also avoids hanging on an input replaced with a FIFO.
		Input, Failure := Root.OpenFile(Relative, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if Failure != nil {
			return Failure
		}
		Opened, Failure := Input.Stat()
		if Failure != nil || !Opened.Mode().IsRegular() {
			_ = Input.Close()
			return fmt.Errorf("input changed or is not a regular file: %s", Relative)
		}
		Output, Failure := os.OpenFile(Destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if Failure != nil {
			_ = Input.Close()
			return Failure
		}
		_, Failure = io.Copy(Output, Input)
		_ = Input.Close()
		CloseFailure := Output.Close()
		if Failure != nil {
			return Failure
		}
		if CloseFailure != nil {
			return CloseFailure
		}
	}
	return nil
}

func AgentCommandStart(Executable string, Arguments, Environment []string, Directory string, Output, ErrorOutput io.Writer) (*AgentCommandDef, error) {
	Command := exec.Command(Executable, Arguments...)
	Command.Dir = Directory
	Command.Env = Environment
	Command.Stdout = Output
	Command.Stderr = ErrorOutput
	Command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if Failure := Command.Start(); Failure != nil {
		return nil, Failure
	}
	Running := &AgentCommandDef{Command: Command, Finished: make(chan struct{})}
	go func() { Running.Failure = Command.Wait(); close(Running.Finished) }()
	return Running, nil
}

func AgentCommandStop(Running *AgentCommandDef) {
	if Running == nil {
		return
	}
	Group := -Running.Command.Process.Pid
	_ = syscall.Kill(Group, syscall.SIGTERM)
	select {
	case <-Running.Finished:
	case <-time.After(5 * time.Second):
	}
	// Also clean up descendants when their parent exited before them.
	_ = syscall.Kill(Group, syscall.SIGKILL)
	<-Running.Finished
}

func AgentBackendAddressWait(Context context.Context, Running *AgentCommandDef, AddressPath string) (string, error) {
	Timer := time.NewTimer(10 * time.Second)
	defer Timer.Stop()
	Ticker := time.NewTicker(50 * time.Millisecond)
	defer Ticker.Stop()
	for {
		if Bytes, Failure := os.ReadFile(AddressPath); Failure == nil && strings.TrimSpace(string(Bytes)) != "" {
			return strings.TrimSpace(string(Bytes)), nil
		}
		select {
		case <-Context.Done():
			return "", Context.Err()
		case <-Running.Finished:
			return "", fmt.Errorf("proxy failed; inspect backend.log")
		case <-Timer.C:
			return "", fmt.Errorf("proxy startup timed out")
		case <-Ticker.C:
		}
	}
}

func AgentRoleRun(Context context.Context, Options AgentRoleOptionsDef) (ExitCode int, Failure error) {
	ExitCode = 1
	Repository, Failure := filepath.Abs(Options.RepositoryDirectory)
	if Failure != nil {
		return ExitCode, Failure
	}
	RuntimePath := filepath.Join(Repository, "build/microagents/cx")
	BackendPath := filepath.Join(Repository, "build/microagents/backendstore")
	for _, Executable := range []string{RuntimePath, BackendPath} {
		if Entry, Failure := os.Stat(Executable); Failure != nil || !Entry.Mode().IsRegular() {
			return ExitCode, fmt.Errorf("run make cx tools first: %s", Executable)
		}
	}
	Prompt, Failure := os.ReadFile(Options.PromptPath)
	if Failure != nil {
		return ExitCode, Failure
	}
	ProviderKey := ""
	if Options.CredentialEnvironment != "" {
		ProviderKey = os.Getenv(Options.CredentialEnvironment)
		if ProviderKey == "" {
			return ExitCode, fmt.Errorf("missing credential environment variable: %s", Options.CredentialEnvironment)
		}
	}
	Work, Failure := filepath.Abs(Options.WorkDirectory)
	if Failure != nil {
		return ExitCode, Failure
	}
	Input, Failure := filepath.Abs(Options.InputDirectory)
	if Failure != nil {
		return ExitCode, Failure
	}
	// Resolve the existing input root before checking for recursive staging.
	InputResolved, Failure := filepath.EvalSymlinks(Input)
	if Failure != nil {
		return ExitCode, Failure
	}
	if Failure = os.MkdirAll(filepath.Dir(Work), 0700); Failure != nil {
		return ExitCode, Failure
	}
	Parent, Failure := filepath.EvalSymlinks(filepath.Dir(Work))
	if Failure != nil {
		return ExitCode, Failure
	}
	Work = filepath.Join(Parent, filepath.Base(Work))
	if Relative, Failure := filepath.Rel(InputResolved, Work); Failure == nil && Relative != ".." && !strings.HasPrefix(Relative, ".."+string(filepath.Separator)) {
		return ExitCode, fmt.Errorf("work directory must be outside input-directory")
	}
	if Failure = os.Mkdir(Work, 0700); Failure != nil {
		return ExitCode, Failure
	}
	Started := time.Now()
	Manifest := AgentRunManifestDef{Model: Options.Model, Provider: Options.Provider, MaxReplyTokens: Options.MaxTokens, ImagePaths: []string{}, Status: "failed"}
	defer func() {
		Manifest.ExitCode = ExitCode
		Manifest.ElapsedSeconds = time.Since(Started).Seconds()
		Bytes, EncodeFailure := json.MarshalIndent(Manifest, "", "  ")
		if EncodeFailure == nil {
			EncodeFailure = os.WriteFile(filepath.Join(Work, "run.json"), append(Bytes, '\n'), 0600)
		}
		if EncodeFailure != nil {
			Failure = errors.Join(Failure, EncodeFailure)
			if ExitCode == 0 {
				ExitCode = 1
			}
		}
	}()
	if Failure = AgentInputsCopy(Input, filepath.Join(Work, "spiffs")); Failure != nil {
		return ExitCode, Failure
	}
	for _, Relative := range Options.Images.Paths {
		if path.IsAbs(Relative) || strings.ContainsAny(Relative, ",\\") {
			return ExitCode, fmt.Errorf("image must be a relative staged path without '..', ',' or '\\'")
		}
		for _, Segment := range strings.Split(Relative, "/") {
			if Segment == ".." {
				return ExitCode, fmt.Errorf("image must not contain '..'")
			}
		}
		if Entry, Failure := os.Stat(filepath.Join(Work, "spiffs", Relative)); Failure != nil || !Entry.Mode().IsRegular() {
			return ExitCode, fmt.Errorf("image is not in staged inputs: %s", Relative)
		}
		Manifest.ImagePaths = append(Manifest.ImagePaths, "/spiffs/"+path.Clean(Relative))
	}
	Environment := AgentEnvironmentRead()
	BackendEnvironment := append(append([]string{}, Environment...), "CX_WORKFLOW_PROVIDER_KEY="+ProviderKey)
	BackendLog, Failure := os.OpenFile(filepath.Join(Work, "backend.log"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if Failure != nil {
		return ExitCode, Failure
	}
	defer func() { _ = BackendLog.Close() }()
	Backend, Failure := AgentCommandStart(BackendPath, []string{"serve", "-memo=false", "-provider", Options.Provider, "-upstream", Options.Upstream, "-model", Options.Model, "-api-key-env", "CX_WORKFLOW_PROVIDER_KEY", "-max-tokens", fmt.Sprint(Options.MaxTokens), "-listen", "127.0.0.1:0", "-address-file", filepath.Join(Work, "backend.address")}, BackendEnvironment, Work, BackendLog, BackendLog)
	if Failure != nil {
		return ExitCode, Failure
	}
	defer AgentCommandStop(Backend)
	Address, Failure := AgentBackendAddressWait(Context, Backend, filepath.Join(Work, "backend.address"))
	if Failure != nil {
		return ExitCode, Failure
	}
	// CX interprets this one argument as a command; quote the executable for its shell parser.
	BackendQuoted := "'" + strings.ReplaceAll(BackendPath, "'", "'\"'\"'") + "'"
	Arguments := []string{"--enable=file,net,osproc,clock", "--heap-max=256M", "--sandbox=" + Work, filepath.Join(Repository, "t0-cx-agent-cx"), "++task=" + string(Prompt), "++model-name=" + Options.Model, "++model-backend-url=" + Address, "++host-client-command=" + BackendQuoted, "++host-calls=record", "++recording-file=tape.txt", "++transcript-file=transcript.txt", "++round-timings-file=timings.txt"}
	if len(Manifest.ImagePaths) > 0 {
		Arguments = append(Arguments, "++image-paths="+strings.Join(Manifest.ImagePaths, ","))
	}
	Output, Failure := os.OpenFile(filepath.Join(Work, "stdout.txt"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if Failure != nil {
		return ExitCode, Failure
	}
	defer func() { _ = Output.Close() }()
	ErrorOutput, Failure := os.OpenFile(filepath.Join(Work, "stderr.txt"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if Failure != nil {
		return ExitCode, Failure
	}
	defer func() { _ = ErrorOutput.Close() }()
	AgentContext, Cancel := context.WithTimeout(Context, time.Duration(Options.TimeoutSeconds*float64(time.Second)))
	defer Cancel()
	Agent, Failure := AgentCommandStart(RuntimePath, Arguments, Environment, Work, Output, ErrorOutput)
	if Failure != nil {
		return ExitCode, Failure
	}
	defer AgentCommandStop(Agent)
	select {
	case <-AgentContext.Done():
		if errors.Is(AgentContext.Err(), context.DeadlineExceeded) {
			Manifest.Status = "timeout"
			return 124, AgentContext.Err()
		}
		Manifest.Status = "cancelled"
		return 130, AgentContext.Err()
	case <-Agent.Finished:
		Manifest.Status = "finished"
		if Agent.Failure != nil {
			var ExitFailure *exec.ExitError
			if errors.As(Agent.Failure, &ExitFailure) && ExitFailure.ExitCode() > 0 {
				return ExitFailure.ExitCode(), nil
			}
			return 1, Agent.Failure
		}
		return 0, nil
	}
}

func main() {
	Options, Failure := AgentArgumentsRead(os.Args[1:], os.Stderr)
	if errors.Is(Failure, flag.ErrHelp) {
		return
	}
	if Failure != nil {
		fmt.Fprintln(os.Stderr, "cx-role:", Failure)
		os.Exit(2)
	}
	Context, Cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	ExitCode, Failure := AgentRoleRun(Context, Options)
	Cancel()
	if Failure != nil {
		fmt.Fprintln(os.Stderr, "cx-role:", Failure)
	}
	os.Exit(ExitCode)
}
