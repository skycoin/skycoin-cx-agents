package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// replay replays a run's tapes as a new run, from its start snapshots in
// a scratch folder.
func replay(c *cli, args []string) error {
	flags := flag.NewFlagSet("replay", flag.ContinueOnError)
	executor := flags.String("executor", "", "auto, old, vm or wasm")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if err := positionalWant(positional, "RUN"); err != nil {
		return err
	}
	answer, err := c.client.RunReplay(positional[0], *executor)
	if err != nil {
		return err
	}
	return runPrint(c, answer)
}

// check starts a determinism check of a run.
func check(c *cli, args []string) error {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	executors := flags.String("executors", "", "comma separated executors (default old,vm and wasm when the server has cx.wasm)")
	repeats := flags.Int("repeats", 0, "replays per executor (default 2)")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if err := positionalWant(positional, "RUN"); err != nil {
		return err
	}
	request := api.CheckStart{Repeats: *repeats}
	if *executors != "" {
		request.Executors = strings.Split(*executors, ",")
	}
	answer, err := c.client.RunCheck(positional[0], request)
	if err != nil {
		return err
	}
	return checkPrint(c, answer)
}

func checkShow(c *cli, args []string) error {
	if err := positionalWant(args, "CHECK"); err != nil {
		return err
	}
	answer, err := c.client.RunCheckShow(args[0])
	if err != nil {
		return err
	}
	return checkPrint(c, answer)
}

func checkPrint(c *cli, answer api.Check) error {
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintf(w, "check\t%s of run %s\nstate\t%s\nverdict\t%s\nexecutors\t%s, %d repeats\n", answer.Identifier, answer.Run, answer.State, answer.Verdict, strings.Join(answer.Executors, ","), answer.Repeats)
		if f := answer.First; f != nil {
			fmt.Fprintf(w, "first difference\tturn %d, %s on %s repeat %d: want %s, got %s\n", f.Turn, f.ValueName, f.Executor, f.Repeat, shortHash(f.Want), shortHash(f.Got))
			if f.FailureText != "" {
				fmt.Fprintf(w, "agent says\t%s\n", f.FailureText)
			}
		}
		fmt.Fprintln(w, "EXECUTOR\tREPEAT\tTURN\tEXIT\tTAPE\tSTDOUT\tTREE\tCHAIN\tSAME\tSECONDS")
		for _, v := range append(append([]api.CheckValues{}, answer.Original...), answer.Results...) {
			tape := "read through"
			if !v.ReadThrough {
				tape = "stopped"
			}
			fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%s\t%s\t%s\t%s\t%v\t%.2f\n", v.Executor, v.Repeat, v.Turn, v.ExitCode, tape, shortHash(v.StdoutHash), shortHash(v.TreeHash), shortHash(v.ChainHash), v.Same || v.Executor == "original", v.Seconds)
		}
	})
}

// runExport writes the export of a run to a tar file.
func runExport(c *cli, args []string) error {
	flags := flag.NewFlagSet("export", flag.ContinueOnError)
	output := flags.String("o", "", "tar file to write")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if err := positionalWant(positional, "RUN"); err != nil {
		return err
	}
	if *output == "" {
		return fmt.Errorf("give -o FILE.tar")
	}
	body, err := c.client.RunExport(positional[0])
	if err != nil {
		return err
	}
	defer body.Close()
	file, err := os.OpenFile(*output, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(file, body); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "agent-server-cli: %s holds every model request and reply and every file the agent read; share it with care\n", *output)
	return nil
}

func runImport(c *cli, args []string) error {
	if err := positionalWant(args, "FILE.tar"); err != nil {
		return err
	}
	file, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer file.Close()
	answer, err := c.client.RunImport(file)
	if err != nil {
		return err
	}
	return runPrint(c, answer)
}
