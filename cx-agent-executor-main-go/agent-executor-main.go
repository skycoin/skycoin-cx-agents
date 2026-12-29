// Command cx-agent-executor runs a CX program that uses the asynchronous mode of an
// LLM, sys/cx_host_abi_llm_asynchronous. When a request requires attention it names
// the cause and waits until a person repaired it and presses Enter.
//
//	cx-agent-executor -stub program.cx
//	cx-agent-executor -provider anthropic -upstream-url URL -model M -api-key-file F program.cx [cx arguments]
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"

	cxagentexecutor "github.com/skycoin/skycoin-cx-agents/cx-agent-executor-go"
	cxprogramhost "github.com/skycoin/skycoin-cx-agents/cxprogramhost-go"
	llmexecutor "github.com/skycoin/skycoin-cx-agents/llmexecutor-go"
	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
	modelstub "github.com/skycoin/skycoin-cx-agents/modelstub-go"
)

const programLibrariesArgument = "--enable=cx-host-abi-llm-context,cx-host-abi-llm-asynchronous"

func main() {
	os.Exit(programArgumentsRun(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// programArgumentsRun runs the program of arguments and returns its exit code.
func programArgumentsRun(arguments []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := flag.NewFlagSet("cx-agent-executor", flag.ContinueOnError)
	flags.SetOutput(stderr)
	stub := flags.Bool("stub", false, "answer with the stub model, without a network")
	provider := flags.String("provider", modelbackend.ProviderAnthropic, "anthropic, openai or openrouter")
	upstreamURL := flags.String("upstream-url", "", "URL of the server that takes the requests")
	model := flags.String("model", "stub", "model of each request")
	apiKeyPath := flags.String("api-key-file", "", "file with the key, read again for each request")
	logPath := flags.String("log-file", "", "file that takes the log of the requests with times")
	answerTokensMaximum := flags.Int("answer-tokens-maximum", 0, "max_tokens of a request, 4096 when 0")
	if err := flags.Parse(arguments); err != nil {
		return 2
	}
	fail := func(problem any) int {
		_, _ = fmt.Fprintln(stderr, "cx-agent-executor:", problem)
		return 2
	}
	if flags.NArg() == 0 {
		return fail("name a CX program")
	}
	if *upstreamURL == "" && !*stub {
		return fail("give -upstream-url or -stub")
	}
	attention := make(chan struct{}, 1)
	options := llmexecutor.ExecutorOptions{
		ExecutorOptionsModel: *model, ExecutorOptionsAnswerTokensMaximum: *answerTokensMaximum,
		ExecutorOptionsEscalationTake: func(escalation llmexecutor.Escalation) {
			if escalation.EscalationKind == llmexecutor.EscalationKindError {
				_, _ = fmt.Fprintf(stderr, "cx-agent-executor: run %d ended with the error %s of request %d: %s\n", escalation.EscalationRunGid, escalation.EscalationCause, escalation.EscalationRequestGid, escalation.EscalationExplanationText)
				return
			}
			select {
			case attention <- struct{}{}:
			default:
			}
		},
		ExecutorOptionsRequestSend: llmexecutor.ProviderRequestSender(http.DefaultClient, *provider, *upstreamURL, "2023-06-01", func() string {
			// A missing file sends no key, which the server refuses, and that requires attention.
			apiKey, _ := os.ReadFile(*apiKeyPath)
			return strings.TrimSpace(string(apiKey))
		}),
	}
	if *stub {
		options.ExecutorOptionsRequestSend = func(_ context.Context, body []byte) (modelbackend.ProviderReply, error) {
			status, reply, err := modelstub.ReplyFor(body)
			return modelbackend.ProviderReply{Status: status, Reply: reply}, err
		}
	}
	if *logPath != "" {
		logFile, err := os.OpenFile(*logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return fail(err)
		}
		defer func() { _ = logFile.Close() }()
		options.ExecutorOptionsLogWriter = logFile
	}
	stopContext, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	executor := cxagentexecutor.AgentExecutorMake(options)
	runGid := executor.AgentExecutorRunStart(append([]string{programLibrariesArgument}, flags.Args()...), cxprogramhost.RunOptions{RunOptionsStdoutWriter: stdout, RunOptionsStderrWriter: stderr, RunOptionsStopContext: stopContext})
	go attentionServe(executor, attention, stdin, stderr)
	programRun, _ := executor.AgentExecutorRunWait(runGid)
	return programRun.ProgramRunExitCode
}

// attentionServe names what requires attention and sends it again after Enter.
func attentionServe(executor *cxagentexecutor.AgentExecutor, attention <-chan struct{}, stdin io.Reader, stderr io.Writer) {
	input := bufio.NewReader(stdin)
	for range attention {
		escalations := executor.AgentExecutorAttentionList()
		if len(escalations) == 0 {
			continue
		}
		for _, escalation := range escalations {
			_, _ = fmt.Fprintf(stderr, "cx-agent-executor: request %d of run %d requires attention: %s, %s\n", escalation.EscalationRequestGid, escalation.EscalationRunGid, escalation.EscalationCause, escalation.EscalationExplanationText)
		}
		_, _ = fmt.Fprintln(stderr, "cx-agent-executor: repair the cause and press Enter, or stop with Ctrl-C")
		if _, err := input.ReadString('\n'); err != nil {
			return
		}
		for _, escalation := range executor.AgentExecutorAttentionList() {
			executor.AgentExecutorRequestSendAgain(escalation.EscalationRunGid, escalation.EscalationRequestGid)
		}
	}
}
