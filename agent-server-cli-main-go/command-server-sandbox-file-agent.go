package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// commands is the CLI table. Each command calls the one route it names.
var commands = []command{
	{"server", "", api.RouteServerShow, serverShow},
	{"backend list", "", api.RouteBackendList, backendList},
	{"sandbox create", "NAME [-backing os] [-profile test|desktop] [-policy FILE] [-history off|snapshots|operations] [-history-bytes N] [-cache-scope shared|private] [-from SANDBOX | -from-run RUN [-turn N]]", api.RouteSandboxCreate, sandboxCreate},
	{"sandbox list", "", api.RouteSandboxList, sandboxList},
	{"sandbox show", "NAME", api.RouteSandboxShow, sandboxShow},
	{"sandbox delete", "NAME [-force]", api.RouteSandboxDelete, sandboxDelete},
	{"file ls", "SANDBOX [PATH]", api.RouteFileList, fileList},
	{"file get", "SANDBOX PATH [-o FILE]", api.RouteFileRead, fileGet},
	{"file put", "SANDBOX PATH [FILE|-]", api.RouteFileWrite, filePut},
	{"file rm", "SANDBOX PATH", api.RouteFileDelete, fileRemove},
	{"agent list", "", api.RouteAgentList, agentList},
	{"agent show", "NAME", api.RouteAgentShow, agentShow},
	{"run start", "-sandbox S -agent A -message M [-image /spiffs/P,...] [-mode record|live] [-backend NAME] [-model M] [-code-tools run_cx] [-executor auto|old|vm] [-cache use|refresh|off] [-max-cost-usd D] [-max-reply-tokens N] [-reasoning off|low|default] [-wall-seconds N] [-clock EPOCH,...] [-follow]", api.RouteRunStart, runStart},
	{"run send", "RUN MESSAGE [-image /spiffs/P,...] [-follow]", api.RouteRunSend, runSend},
	{"run llm-request-failed-repeat", "RUN [-follow]", api.RouteRunLLMRequestFailedRepeat, runLLMRequestFailedRepeat},
	{"run pause", "RUN", api.RouteRunPause, runPause},
	{"run resume", "RUN [-max-cost-usd D]", api.RouteRunResume, runResume},
	{"log", "RUN [-kind llm,tool,file,proc,state] [-turn N] [-after SEQ] [-follow]", api.RouteRunEvents, logShow},
	{"ops", "RUN [SEQ] [-kind K] [-turn N]", api.RouteRunOperations, operationsShow},
	{"diff", "RUN [-op SEQ] [-turn N] [-path P]", api.RouteRunDiff, diffShow},
	{"revert", "RUN -before run|turn:N|op:SEQ|snapshot:ID [-path P]... [-dry-run] [-force]", api.RouteRunRevert, revert},
	{"replay", "RUN [-executor auto|old|vm|wasm]", api.RouteRunReplay, replay},
	{"check", "RUN [-executors old,vm,wasm] [-repeats 2]", api.RouteRunCheck, check},
	{"check show", "CHECK", api.RouteCheckShow, checkShow},
	{"export", "RUN -o FILE.tar", api.RouteRunExport, runExport},
	{"import", "FILE.tar", api.RouteRunImport, runImport},
	{"cache show", "", api.RouteCacheShow, cacheShow},
	{"cache clear", "[-older DAYS] [-backend NAME]", api.RouteCacheClear, cacheClear},
	{"run stop", "RUN [-force]", api.RouteRunStop, runStop},
	{"run list", "[-sandbox S] [-agent A] [-state S] [-limit N]", api.RouteRunList, runList},
	{"run show", "RUN", api.RouteRunShow, runShow},
	{"run rm", "RUN", api.RouteRunDelete, runRemove},
}

func serverShow(c *cli, args []string) error {
	answer, err := c.client.ServerShow()
	if err != nil {
		return err
	}
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintf(w, "version\t%s\nlisten\t%s\ndata\t%s\nagents\t%s\ncx\t%s\ncx version\t%s\nexecutors\t%s\ncx features\t%s\nruns active\t%d\ncache bytes\t%d\n",
			answer.Version, answer.Listen, answer.StateFolder, answer.AgentsDir, answer.CX, answer.CXVersion,
			strings.Join(answer.Executors, ","), strings.Join(answer.CXFeatures, ","), answer.RunsActive, answer.CacheBytes)
	})
}

func backendList(c *cli, args []string) error {
	answer, err := c.client.BackendList()
	if err != nil {
		return err
	}
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintln(w, "NAME\tPROVIDER\tMODEL\tKEY\tPRICES\tUPSTREAM")
		for _, b := range answer {
			fmt.Fprintf(w, "%s\t%s\t%s\t%v\t%v\t%s\n", b.BackendName, b.Provider, b.Model, b.KeyPresent, b.PricesKnown, b.Upstream)
		}
	})
}

func sandboxCreate(c *cli, args []string) error {
	flags := flag.NewFlagSet("sandbox create", flag.ContinueOnError)
	var request api.SandboxCreate
	flags.StringVar(&request.Backing, "backing", "", "os or memory")
	flags.StringVar(&request.Profile, "profile", "", "test or desktop")
	policyFile := flags.String("policy", "", ".cxpolicy file")
	flags.StringVar(&request.History, "history", "", "off, snapshots or operations")
	flags.Int64Var(&request.HistoryBytes, "history-bytes", 0, "history cap in bytes")
	flags.StringVar(&request.CacheScope, "cache-scope", "", "shared (default) or private model cache")
	flags.StringVar(&request.From, "from", "", "copy the files of this sandbox")
	flags.StringVar(&request.FromRun, "from-run", "", "copy the files of this run's snapshot")
	flags.IntVar(&request.Turn, "turn", 0, "turn of -from-run, 0 for its end")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if err := positionalWant(positional, "NAME"); err != nil {
		return err
	}
	request.SandboxName = positional[0]
	if *policyFile != "" {
		policy, err := os.ReadFile(*policyFile)
		if err != nil {
			return err
		}
		request.Policy = string(policy)
	}
	answer, err := c.client.SandboxCreate(request)
	if err != nil {
		return err
	}
	return sandboxPrint(c, answer)
}

func sandboxPrint(c *cli, answer api.Sandbox) error {
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintf(w, "name\t%s\nstate\t%s\nbacking\t%s\nprofile\t%s\nhistory\t%s (%d of %d bytes)\nfiles\t%d (%d bytes)\ntree hash\t%s\nruns\t%s\n",
			answer.SandboxName, answer.State, answer.Backing, answer.Profile, answer.History, answer.HistoryBytesUsed, answer.HistoryBytes,
			answer.Files, answer.Bytes, answer.TreeHash, strings.Join(answer.Runs, " "))
		if answer.ActiveRun != "" {
			fmt.Fprintf(w, "active run\t%s\n", answer.ActiveRun)
		}
		if answer.Folder != "" {
			fmt.Fprintf(w, "folder\t%s\n", answer.Folder)
		}
		if answer.PolicyHash != "" {
			fmt.Fprintf(w, "policy hash\t%s\n", answer.PolicyHash)
		}
	})
}

func sandboxList(c *cli, args []string) error {
	answer, err := c.client.SandboxList()
	if err != nil {
		return err
	}
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintln(w, "NAME\tSTATE\tHISTORY\tFILES\tBYTES\tRUNS\tACTIVE")
		for _, s := range answer {
			fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%d\t%d\t%s\n", s.SandboxName, s.State, s.History, s.Files, s.Bytes, len(s.Runs), s.ActiveRun)
		}
	})
}

func sandboxShow(c *cli, args []string) error {
	if err := positionalWant(args, "NAME"); err != nil {
		return err
	}
	answer, err := c.client.SandboxShow(args[0])
	if err != nil {
		return err
	}
	return sandboxPrint(c, answer)
}

func sandboxDelete(c *cli, args []string) error {
	flags := flag.NewFlagSet("sandbox delete", flag.ContinueOnError)
	force := flags.Bool("force", false, "also delete the sandbox's runs")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if err := positionalWant(positional, "NAME"); err != nil {
		return err
	}
	answer, err := c.client.SandboxDelete(positional[0], *force)
	if err != nil {
		return err
	}
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintf(w, "deleted\t%s\nruns deleted\t%d\n", positional[0], answer.RunsDeleted)
	})
}

func fileList(c *cli, args []string) error {
	if len(args) < 1 || len(args) > 2 {
		return fmt.Errorf("want SANDBOX [PATH]")
	}
	path := ""
	if len(args) == 2 {
		path = args[1]
	}
	answer, err := c.client.FileList(args[0], path)
	if err != nil {
		return err
	}
	return c.answerPrint(answer, func(w io.Writer) {
		for _, e := range answer {
			if e.Kind == api.FileKindDirectory {
				fmt.Fprintf(w, "%s/\t\t\n", e.Path)
				continue
			}
			fmt.Fprintf(w, "%s\t%d\t%s\n", e.Path, e.Bytes, e.Hash)
		}
	})
}

func fileGet(c *cli, args []string) error {
	flags := flag.NewFlagSet("file get", flag.ContinueOnError)
	output := flags.String("o", "", "write to this file instead of stdout")
	positional, err := flagsParse(flags, args)
	if err != nil {
		return err
	}
	if err := positionalWant(positional, "SANDBOX", "PATH"); err != nil {
		return err
	}
	content, err := c.client.FileRead(positional[0], positional[1])
	if err != nil {
		return err
	}
	if *output != "" {
		return os.WriteFile(*output, content, 0o600)
	}
	_, err = c.out.Write(content)
	return err
}

func filePut(c *cli, args []string) error {
	if len(args) < 2 || len(args) > 3 {
		return fmt.Errorf("want SANDBOX PATH [FILE|-]")
	}
	var content []byte
	var err error
	if len(args) == 2 || args[2] == "-" {
		content, err = io.ReadAll(os.Stdin)
	} else {
		content, err = os.ReadFile(args[2])
	}
	if err != nil {
		return err
	}
	answer, err := c.client.FileWrite(args[0], args[1], content)
	if err != nil {
		return err
	}
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintf(w, "%s\t%d\t%s\n", answer.Path, answer.Bytes, answer.Hash)
	})
}

func fileRemove(c *cli, args []string) error {
	if err := positionalWant(args, "SANDBOX", "PATH"); err != nil {
		return err
	}
	answer, err := c.client.FileDelete(args[0], args[1])
	if err != nil {
		return err
	}
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintf(w, "deleted\t%s\n", args[1])
	})
}

func agentList(c *cli, args []string) error {
	answer, err := c.client.AgentList()
	if err != nil {
		return err
	}
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintln(w, "NAME\tTOOLS\tCODE TOOLS\tCX TESTED\tTREE HASH")
		for _, a := range answer {
			fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\n", a.AgentName, len(a.Tools), strings.Join(a.CodeTools, ","), a.CXTested, a.TreeHash)
		}
	})
}

func agentShow(c *cli, args []string) error {
	if err := positionalWant(args, "NAME"); err != nil {
		return err
	}
	answer, err := c.client.AgentShow(args[0])
	if err != nil {
		return err
	}
	return c.answerPrint(answer, func(w io.Writer) {
		fmt.Fprintf(w, "name\t%s\nversion\t%s\ntree hash\t%s\ncx tested\t%s\ntools\t%s\ncode tools\t%s\narguments\t%s\n",
			answer.AgentName, answer.Version, answer.TreeHash, answer.CXTested, strings.Join(answer.Tools, ","),
			strings.Join(answer.CodeTools, ","), strings.Join(answer.Arguments, ","))
	})
}

// commandRoutesMore are the other routes a command calls, by a flag or a
// second argument.
var commandRoutesMore = map[string][]api.Route{
	"ops":                           {api.RouteRunOperationShow},
	"diff":                          {api.RouteRunOperationDiff},
	"run start":                     {api.RouteRunEvents},
	"run send":                      {api.RouteRunEvents},
	"run llm-request-failed-repeat": {api.RouteRunEvents},
}
