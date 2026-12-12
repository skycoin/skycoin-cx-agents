// Command agent-server-cli calls the agent server API. Every operation is
// one API call, some a call and a stream. It reads only the API token file.
//
//	agent-server-cli [-server URL] [-token-file F] [-json] COMMAND [ARGUMENTS]
//
// agent-server-cli help lists the commands.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// cli is one invocation: the client, the output and the -json choice.
type cli struct {
	client     *api.Client
	out        io.Writer
	jsonChosen bool
}

// command is one CLI command and the API route it calls.
type command struct {
	commandName string
	usage       string
	route       api.Route
	run         func(c *cli, args []string) error
}

func main() {
	if err := cliMain(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "agent-server-cli:", err)
		var apiError *api.Error
		if errors.As(err, &apiError) && apiError.Status/100 == 4 {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

func cliMain(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("agent-server-cli", flag.ContinueOnError)
	server := flags.String("server", "http://"+api.ListenDefault, "server URL")
	tokenFile := flags.String("token-file", api.TokenFileDefault(), "API token file")
	jsonOut := flags.Bool("json", false, "print the API answer as it is")
	flags.Usage = func() { commandsHelp(flags.Output()) }
	if err := flags.Parse(args); err != nil {
		return err
	}
	rest := flags.Args()
	if len(rest) == 0 || rest[0] == "help" {
		commandsHelp(out)
		return nil
	}
	if rest[0] == "mcp" {
		token, err := os.ReadFile(*tokenFile)
		if err != nil {
			return fmt.Errorf("API token: %v", err)
		}
		c := &cli{client: api.ClientMake(*server, strings.TrimSpace(string(token))), out: out}
		mcpFlags := flag.NewFlagSet("mcp", flag.ContinueOnError)
		listenAddress := mcpFlags.String("listen", "", "serve MCP over HTTP at /mcp of this address in place of stdio")
		if err := mcpFlags.Parse(rest[1:]); err != nil {
			return err
		}
		if *listenAddress != "" {
			return c.mcpHTTPServe(*listenAddress)
		}
		return c.mcpServe()
	}
	found, args := commandFind(rest)
	if found == nil {
		return fmt.Errorf("unknown command %q, see agent-server-cli help", strings.Join(rest, " "))
	}
	token, err := os.ReadFile(*tokenFile)
	if err != nil {
		return fmt.Errorf("API token: %v", err)
	}
	c := &cli{client: api.ClientMake(*server, strings.TrimSpace(string(token))), out: out, jsonChosen: *jsonOut}
	return found.run(c, args)
}

// commandFind matches the longest command name at the start of args.
func commandFind(args []string) (*command, []string) {
	var best *command
	bestWords := 0
	for i := range commands {
		words := strings.Fields(commands[i].commandName)
		if len(words) > len(args) || len(words) <= bestWords {
			continue
		}
		if strings.Join(args[:len(words)], " ") == commands[i].commandName {
			best = &commands[i]
			bestWords = len(words)
		}
	}
	if best == nil {
		return nil, nil
	}
	return best, args[bestWords:]
}

func commandsHelp(w io.Writer) {
	fmt.Fprintln(w, "usage: agent-server-cli [-server URL] [-token-file F] [-json] COMMAND [ARGUMENTS]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  mcp [-listen ADDRESS]\n        serve the Model Context Protocol on stdin and stdout, or over HTTP at /mcp, for agents such as Crush")
	sorted := append([]command(nil), commands...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].commandName < sorted[j].commandName })
	for _, c := range sorted {
		routes := c.route.Pattern()
		for _, more := range commandRoutesMore[c.commandName] {
			routes += ", " + more.Pattern()
		}
		fmt.Fprintf(w, "  %s\n        %s\n", strings.TrimSpace(c.commandName+" "+c.usage), routes)
	}
}

// flagsParse parses flags placed anywhere among the arguments and returns
// the positional ones, so "sandbox create NAME -history off" works.
func flagsParse(flags *flag.FlagSet, args []string) ([]string, error) {
	flags.SetOutput(io.Discard)
	var positional []string
	for {
		if err := flags.Parse(args); err != nil {
			return nil, err
		}
		args = flags.Args()
		if len(args) == 0 {
			return positional, nil
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
}

func positionalWant(args []string, names ...string) error {
	if len(args) != len(names) {
		return fmt.Errorf("want %s, got %d argument(s)", strings.Join(names, " "), len(args))
	}
	return nil
}

// answerPrint prints an API answer: as JSON with -json, else as text.
func (c *cli) answerPrint(answer any, text func(w io.Writer)) error {
	if c.jsonChosen {
		encoder := json.NewEncoder(c.out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(answer)
	}
	table := tabwriter.NewWriter(c.out, 0, 4, 2, ' ', 0)
	text(table)
	return table.Flush()
}
