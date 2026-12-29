package main

import (
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

func runStart(c *cli, args []string) error {
	flags := flag.NewFlagSet("run start", flag.ContinueOnError)
	var request api.RunStart
	flags.StringVar(&request.Sandbox, "sandbox", "", "sandbox to run in")
	flags.StringVar(&request.Agent, "agent", api.AgentNameDefault, "cx-agent, femtoclaw or zclaw")
	flags.StringVar(&request.UserRequestText, "message", "", "the first message")
	images := flags.String("image", "", "comma separated /spiffs/ paths of sandbox images the message attaches")
	flags.StringVar(&request.Mode, "mode", "", "record (default) or live")
	flags.StringVar(&request.Backend, "backend", "", "backend name (default stub)")
	flags.StringVar(&request.Model, "model", "", "model (default the backend's)")
	codeTools := flags.String("code-tools", "", "code tools, run_cx")
	flags.StringVar(&request.Executor, "executor", "", "auto, old or vm")
	flags.StringVar(&request.Cache, "cache", "", "use, refresh or off")
	maxCost := flags.Float64("max-cost-usd", -1, "cost limit in US dollars, 0 for none (default 1)")
	flags.IntVar(&request.MaxReplyTokens, "max-reply-tokens", 0, "reply limit of the forwarded requests")
	flags.StringVar(&request.Reasoning, "reasoning", "", "off, low or default (openrouter)")
	follow := flags.Bool("follow", false, "print the log until the turn is done")
	flags.IntVar(&request.WallSeconds, "wall-seconds", 0, "wall time limit of a turn (default 600)")
	clock := flags.String("clock", "", "comma separated epoch seconds the agent's clock reads, for a repeatable run")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if err := positionalWant(positional); err != nil {
		return err
	}
	if *codeTools != "" {
		request.CodeTools = strings.Split(*codeTools, ",")
	}
	if *images != "" {
		request.Images = strings.Split(*images, ",")
	}
	if *maxCost >= 0 {
		request.MaxCostUSD = maxCost
	}
	for _, part := range strings.Split(*clock, ",") {
		if part == "" {
			continue
		}
		clockValue, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return fmt.Errorf("-clock: %v", err)
		}
		request.Clock = append(request.Clock, clockValue)
	}
	answer, err := c.client.RunStart(request)
	if err != nil {
		return err
	}
	if *follow {
		return c.logStream(answer.Identifier, api.EventsFilter{}, true)
	}
	return runPrint(c, answer)
}

func runPrint(c *cli, answer api.Run) error {
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintf(w, "run\t%s\nstate\t%s", answer.Identifier, answer.State)
		if answer.Reason != "" {
			fmt.Fprintf(w, " (%s)", answer.Reason)
		}
		if answer.Boundary != "" {
			fmt.Fprintf(w, " at %s", answer.Boundary)
		}
		fmt.Fprintf(w, "\nsandbox\t%s\nagent\t%s %s\nmode\t%s, executor %s, cache %s\nbackend\t%s, model %s\n",
			answer.Sandbox, answer.Agent, answer.AgentTreeHash, answer.Mode, answer.Executor, answer.Cache, answer.Backend, answer.Model)
		if answer.ReplayOf != "" {
			fmt.Fprintf(w, "replay of\t%s\n", answer.ReplayOf)
		}
		totalsPrint(w, answer.Totals)
		for _, t := range answer.Turns {
			fmt.Fprintf(w, "turn %d\texit %d, %d rounds, %d tool runs, %s, $%.6f", t.TurnIndex, t.ExitCode, t.Totals.Rounds, t.Totals.ToolRuns, t.Totals.TokenCountsText(), t.Totals.CostUSD)
			if t.Interrupted {
				fmt.Fprint(w, ", interrupted")
			}
			fmt.Fprintf(w, "\n  message\t%s\n  answer\t%s\n", oneLine(t.UserRequestText), oneLine(t.Answer))
		}
		if answer.Replay != nil {
			fmt.Fprintf(w, "replay same\t%v\n", answer.Replay.Same)
			if answer.Replay.First != nil {
				fmt.Fprintf(w, "first difference\tturn %d %s: %s\n", answer.Replay.First.Turn, answer.Replay.First.ValueName, answer.Replay.First.FailureText)
			}
		}
	})
}

func totalsPrint(w io.Writer, t api.Totals) {
	cost := fmt.Sprintf("$%.6f", t.CostUSD)
	if t.CostUnknown {
		cost += " and unknown"
	}
	fmt.Fprintf(w, "totals\t%d rounds, %d tool runs, %s, cost %s, saved $%.6f, cache %d hits %d misses\n",
		t.Rounds, t.ToolRuns, t.TokenCountsText(), cost, t.CostSavedUSD, t.CacheHits, t.CacheMisses)
}

// oneLine shows a message on one line, cut at 200 bytes.
func oneLine(text string) string {
	text = strings.ReplaceAll(text, "\n", " / ")
	if len(text) > 200 {
		text = text[:200] + "..."
	}
	return text
}

func runSend(c *cli, args []string) error {
	flags := flag.NewFlagSet("run send", flag.ContinueOnError)
	follow := flags.Bool("follow", false, "print the log of the turn until it is done")
	images := flags.String("image", "", "comma separated /spiffs/ paths of sandbox images the message attaches")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if err := positionalWant(positional, "RUN", "MESSAGE"); err != nil {
		return err
	}
	var attached []string
	if *images != "" {
		attached = strings.Split(*images, ",")
	}
	answer, err := c.client.RunSend(positional[0], positional[1], attached...)
	if err != nil {
		return err
	}
	return runSentPrint(c, answer, *follow)
}

// runLLMRequestFailedRepeat sends the failed LLM request of the last turn again.
func runLLMRequestFailedRepeat(c *cli, args []string) error {
	flags := flag.NewFlagSet("run llm-request-failed-repeat", flag.ContinueOnError)
	follow := flags.Bool("follow", false, "print the log of the turn until it is done")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if err := positionalWant(positional, "RUN"); err != nil {
		return err
	}
	answer, err := c.client.RunLLMRequestFailedRepeat(positional[0])
	if err != nil {
		return err
	}
	return runSentPrint(c, answer, *follow)
}

// runSentPrint prints the turn that was started, or follows its log.
func runSentPrint(c *cli, answer api.RunSent, follow bool) error {
	if follow {
		return c.logStream(answer.Run.Identifier, api.EventsFilter{Turn: answer.Turn}, true)
	}
	if c.jsonChosen {
		return c.answerPrint(answer, nil)
	}
	fmt.Fprintf(c.out, "turn %d\n", answer.Turn)
	return runPrint(c, answer.Run)
}

func runStop(c *cli, args []string) error {
	flags := flag.NewFlagSet("run stop", flag.ContinueOnError)
	force := flags.Bool("force", false, "end the process now instead of at the next boundary")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if err := positionalWant(positional, "RUN"); err != nil {
		return err
	}
	answer, err := c.client.RunStop(positional[0], *force)
	if err != nil {
		return err
	}
	return runPrint(c, answer)
}

func runList(c *cli, args []string) error {
	flags := flag.NewFlagSet("run list", flag.ContinueOnError)
	var filter api.RunListFilter
	flags.StringVar(&filter.Sandbox, "sandbox", "", "only runs of this sandbox")
	flags.StringVar(&filter.Agent, "agent", "", "only runs of this agent")
	flags.StringVar(&filter.State, "state", "", "only runs in this state")
	flags.IntVar(&filter.Limit, "limit", 0, "at most this many")
	if _, err := flagsParse(flags, args); err != nil {
		return err
	}
	answer, err := c.client.RunList(filter)
	if err != nil {
		return err
	}
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintln(w, "RUN\tSANDBOX\tAGENT\tMODE\tSTATE\tTURNS\tTOKENS IN\tOUT\tCOST")
		for _, r := range answer {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%d\t%d\t%d\t$%.6f\n", r.Identifier, r.Sandbox, r.Agent, r.Mode, r.State, r.Turns, r.TokensIn, r.TokensOut, r.CostUSD)
		}
	})
}

func runShow(c *cli, args []string) error {
	if err := positionalWant(args, "RUN"); err != nil {
		return err
	}
	answer, err := c.client.RunShow(args[0])
	if err != nil {
		return err
	}
	return runPrint(c, answer)
}

func runRemove(c *cli, args []string) error {
	if err := positionalWant(args, "RUN"); err != nil {
		return err
	}
	answer, err := c.client.RunDelete(args[0])
	if err != nil {
		return err
	}
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintf(w, "deleted\t%s\n", args[0])
	})
}

func runResume(c *cli, args []string) error {
	flags := flag.NewFlagSet("run resume", flag.ContinueOnError)
	maxCost := flags.Float64("max-cost-usd", -1, "raise the cost limit to this many US dollars")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if err := positionalWant(positional, "RUN"); err != nil {
		return err
	}
	var request api.RunResume
	if *maxCost >= 0 {
		request.MaxCostUSD = maxCost
	}
	answer, err := c.client.RunResume(positional[0], request)
	if err != nil {
		return err
	}
	return runPrint(c, answer)
}

func cacheShow(c *cli, args []string) error {
	answer, err := c.client.CacheShow()
	if err != nil {
		return err
	}
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintf(w, "path\t%s\nentries\t%d (%d bytes, file %d bytes)\nhits\t%d\nmisses\t%d\nsaved\t$%.6f\n", answer.Path, answer.Entries, answer.Bytes, answer.FileBytes, answer.Hits, answer.Misses, answer.SavedUSD)
		if !answer.Oldest.IsZero() {
			fmt.Fprintf(w, "oldest\t%s\n", answer.Oldest.UTC().Format("2006-01-02 15:04:05"))
		}
	})
}

func cacheClear(c *cli, args []string) error {
	flags := flag.NewFlagSet("cache clear", flag.ContinueOnError)
	older := flags.Float64("older", 0, "only entries older than this many days")
	backend := flags.String("backend", "", "only entries of this backend")
	if _, err := flagsParse(flags, args); err != nil {
		return err
	}
	answer, err := c.client.CacheClear(*older, *backend)
	if err != nil {
		return err
	}
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintf(w, "removed\t%d\n", answer.Removed)
	})
}

func runPause(c *cli, args []string) error {
	if err := positionalWant(args, "RUN"); err != nil {
		return err
	}
	answer, err := c.client.RunPause(args[0])
	if err != nil {
		return err
	}
	return runPrint(c, answer)
}
