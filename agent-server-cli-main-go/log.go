package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
)

// logShow prints the log of a run, one event per line, or the NDJSON as it
// is with -json. With -follow it stays until the run is done.
func logShow(c *cli, args []string) error {
	flags := flag.NewFlagSet("log", flag.ContinueOnError)
	kinds := flags.String("kind", "", "only these kinds, comma separated")
	turn := flags.Int("turn", 0, "only this turn")
	after := flags.Int("after", 0, "only events after this sequence number")
	follow := flags.Bool("follow", false, "stay and print new events until the run is done")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if err := positionalWant(positional, "RUN"); err != nil {
		return err
	}
	filter := api.EventsFilter{After: *after, Turn: *turn}
	if *kinds != "" {
		filter.Kinds = strings.Split(*kinds, ",")
	}
	return c.logStream(positional[0], filter, *follow)
}

func (c *cli) logStream(run string, filter api.EventsFilter, follow bool) error {
	body, err := c.client.RunEvents(run, filter, follow)
	if err != nil {
		return err
	}
	defer body.Close()
	if c.jsonChosen {
		_, err := io.Copy(c.out, body)
		return err
	}
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 1<<16), 1<<30)
	for scanner.Scan() {
		var e agenttrace.Event
		if err := json.Unmarshal(scanner.Bytes(), &e); err != nil {
			return err
		}
		fmt.Fprintln(c.out, eventLine(e))
	}
	return scanner.Err()
}

// eventLine is one event on one line: sequence, turn, time, kind and what
// happened.
func eventLine(e agenttrace.Event) string {
	at := time.Unix(0, e.StartNano).Format("15:04:05.000")
	head := fmt.Sprintf("%4d  t%d  %s  %-5s", e.Sequence, e.Turn, at, e.Kind)
	switch e.Kind {
	case agenttrace.KindLLM:
		cost := fmt.Sprintf("$%.6f", e.CostUSD)
		if e.Cache == "hit" {
			cost = fmt.Sprintf("saved $%.6f", e.CostSavedUSD)
		}
		return fmt.Sprintf("%s  %s %d, %d in %d out, cache %s, %s, %s", head, e.Model, e.Status, e.TokensIn, e.TokensOut, e.Cache, cost, time.Duration(e.DurationNano).Round(time.Millisecond))
	case agenttrace.KindTool:
		failed := ""
		if e.ToolFailed {
			failed = " FAILED"
		}
		return fmt.Sprintf("%s  %s %s%s -> %s", head, e.ToolName, oneLine(string(e.ToolInput)), failed, oneLine(e.ToolResult))
	case agenttrace.KindFile:
		line := fmt.Sprintf("%s  %s %s %d bytes", head, e.Operation, e.Path, e.Bytes)
		if e.Code != 0 {
			line += " code " + strconv.Itoa(e.Code)
		}
		if e.Delta != "" {
			line += "\n" + strings.TrimSuffix(indent(e.Delta), "\n")
		}
		return line
	case agenttrace.KindProc:
		return fmt.Sprintf("%s  %s exit %d: %s", head, e.Command, e.ExitCode, oneLine(e.Output))
	case agenttrace.KindState:
		return fmt.Sprintf("%s  %s %s", head, e.State, e.Output)
	}
	return head
}

func indent(text string) string {
	lines := strings.SplitAfter(text, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = "        " + line
		}
	}
	return strings.Join(lines, "")
}

// operationsShow lists the operations of a run, or prints one in full.
func operationsShow(c *cli, args []string) error {
	flags := flag.NewFlagSet("ops", flag.ContinueOnError)
	kinds := flags.String("kind", "", "only these kinds, comma separated")
	turn := flags.Int("turn", 0, "only this turn")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if len(positional) == 2 {
		seq, err := strconv.Atoi(positional[1])
		if err != nil {
			return fmt.Errorf("SEQ %q is not a number", positional[1])
		}
		event, err := c.client.RunOperationShow(positional[0], seq)
		if err != nil {
			return err
		}
		if c.jsonChosen {
			_, err = fmt.Fprintln(c.out, string(event))
			return err
		}
		var e agenttrace.Event
		if err := json.Unmarshal(event, &e); err != nil {
			return err
		}
		fmt.Fprintln(c.out, eventLine(e))
		for _, part := range []struct{ name, text string }{{"request", e.Request}, {"reply", e.Reply}, {"input", string(e.ToolInput)}, {"result", e.ToolResult}, {"output", e.Output}, {"stderr", e.Stderr}} {
			if part.text != "" {
				fmt.Fprintf(c.out, "%s:\n%s\n", part.name, part.text)
			}
		}
		return nil
	}
	if err := positionalWant(positional, "RUN"); err != nil {
		return err
	}
	filter := api.EventsFilter{Turn: *turn}
	if *kinds != "" {
		filter.Kinds = strings.Split(*kinds, ",")
	}
	rows, err := c.client.RunOperations(positional[0], filter)
	if err != nil {
		return err
	}
	return c.answerPrint(rows, func(w io.Writer) {
		fmt.Fprintln(w, "SEQ\tTURN\tKIND\tWHAT\tCOST\tDIFF\tREVERT")
		for _, op := range rows {
			what := ""
			switch op.Kind {
			case agenttrace.KindLLM:
				what = fmt.Sprintf("%s %d, %d in %d out, cache %s", op.Model, op.Status, op.TokensIn, op.TokensOut, op.Cache)
			case agenttrace.KindTool:
				what = op.ToolName
				if op.Failed {
					what += " FAILED"
				}
			case agenttrace.KindFile:
				what = fmt.Sprintf("%s %s %d bytes", op.FileOp, op.Path, op.Bytes)
			case agenttrace.KindProc:
				what = fmt.Sprintf("%s exit %d", op.Command, op.ExitCode)
			}
			fmt.Fprintf(w, "%d\t%d\t%s\t%s\t$%.6f\t%v\t%v\n", op.Sequence, op.Turn, op.Kind, oneLine(what), op.CostUSD, op.DiffPresent, op.Revertible)
		}
	})
}
