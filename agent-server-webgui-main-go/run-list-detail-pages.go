//go:build js && wasm

package main

import (
	"fmt"
	"io"
	"strings"
	"syscall/js"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
)

// runsPage lists the runs, newest first, and refreshes while any is
// active.
func runsPage(p *page) {
	errorLine := elementCreate("div", attrs{"class": "error"})
	list := elementCreate("div", attrs{"class": "scroll-x"})
	refresh := func() bool {
		runs, err := client.RunList(api.RunListFilter{})
		errorShow(errorLine, err)
		active := false
		table := elementCreate("table", nil, elementCreate("tr", nil, elementCreate("th", nil, "Run"), elementCreate("th", nil, "Sandbox"), elementCreate("th", nil, "Agent"), elementCreate("th", nil, "State"),
			elementCreate("th", nil, "Turns"), elementCreate("th", attrs{"class": "hide-narrow"}, "Tokens"), elementCreate("th", nil, "Cost"), elementCreate("th", attrs{"class": "hide-narrow"}, "Updated")))
		for i := len(runs) - 1; i >= 0; i-- {
			r := runs[i]
			active = active || api.RunActive(r.State)
			mode := ""
			if r.Mode != api.ModeRecord {
				mode = " · " + r.Mode
			}
			row := elementCreate("tr", attrs{"class": "click", "data-test": "run-row"},
				elementCreate("td", attrs{"class": "mono small"}, r.Identifier), elementCreate("td", nil, r.Sandbox), elementCreate("td", nil, r.Agent+mode), elementCreate("td", nil, badge(r.State)),
				elementCreate("td", nil, fmt.Sprint(r.Turns)), elementCreate("td", attrs{"class": "hide-narrow"}, fmt.Sprintf("%d / %d", r.TokensIn, r.TokensOut)),
				elementCreate("td", nil, money(r.CostUSD)), elementCreate("td", attrs{"class": "hide-narrow muted"}, ago(r.Updated)))
			target := r.Identifier
			p.click(row, func() { navigate("#/runs/" + target) })
			childrenAdd(table, row)
		}
		clear(list)
		if len(runs) == 0 {
			childrenAdd(list, elementCreate("p", attrs{"class": "muted"}, "No run yet. Start one from Chat."))
		} else {
			childrenAdd(list, table)
		}
		return active
	}
	mainSet(elementCreate("div", attrs{"class": "page"}, elementCreate("div", attrs{"class": "card"}, elementCreate("h2", nil, "Runs"), list, errorLine)))
	go func() {
		for p.ctx.Err() == nil {
			refresh()
			select {
			case <-p.ctx.Done():
			case <-time.After(2 * time.Second):
			}
		}
	}()
}

// runControls are the buttons that pause, resume and stop a run and that send
// its failed LLM request again, shown for the states they fit.
func runControls(p *page, run *api.Run, errorLine js.Value, changed func()) js.Value {
	row := elementCreate("div", attrs{"class": "row"})
	act := func(label, class, test string, f func() (api.Run, error)) js.Value {
		return p.button(label, class, test, func() {
			updated, err := f()
			errorShow(errorLine, err)
			if err == nil {
				*run = updated
				statusSet(label + ": " + updated.State)
			}
			changed()
		})
	}
	runIdentifier := run.Identifier
	if run.Mode != api.ModeReplay {
		switch run.State {
		case api.RunStateRunning, api.RunStateIdle:
			childrenAdd(row, act("Pause", "", "pause", func() (api.Run, error) { return client.RunPause(runIdentifier) }))
		case api.RunStatePaused, api.RunStatePausing, api.RunStateCheckpointed:
			childrenAdd(row, act("Resume", "primary", "resume", func() (api.Run, error) { return client.RunResume(runIdentifier, api.RunResume{}) }))
		}
		if api.RunActive(run.State) || run.State == api.RunStateIdle || run.State == api.RunStateCheckpointed {
			childrenAdd(row, act("Stop", "danger", "stop", func() (api.Run, error) { return client.RunStop(runIdentifier, false) }))
		}
		if event := turnLastFailureEvent(*run); event != nil && event.LLMRequestFailed && event.OutcomeCode != api.TurnOutcomeLLMContextFull {
			childrenAdd(row, act("Send the failed request again", "primary", "llm-request-failed-repeat", func() (api.Run, error) {
				sent, err := client.RunLLMRequestFailedRepeat(runIdentifier)
				return sent.Run, err
			}))
		}
		if run.Reason == api.ReasonCostLimit {
			childrenAdd(row, act("Raise limit ×2", "", "raise", func() (api.Run, error) {
				limit := run.MaxCostUSD * 2
				return client.RunResume(runIdentifier, api.RunResume{MaxCostUSD: &limit})
			}))
		}
	}
	return row
}

// turnLastFailureEvent is the failure event of the last turn of a run that
// takes a new turn, else nil.
func turnLastFailureEvent(run api.Run) *api.TurnFailureEvent {
	if len(run.Turns) == 0 || (run.State != api.RunStateIdle && run.State != api.RunStateStopped && run.State != api.RunStateFailed) {
		return nil
	}
	return run.Turns[len(run.Turns)-1].FailureEvent
}

func runStats(r api.Run) js.Value {
	t := r.Totals
	stat := func(statValue, label string) js.Value {
		return elementCreate("div", nil, elementCreate("b", nil, statValue), label)
	}
	return elementCreate("div", attrs{"class": "stats"},
		stat(fmt.Sprint(len(r.Turns)), "turns"),
		stat(fmt.Sprint(t.Rounds), "model rounds"),
		stat(fmt.Sprint(t.ToolRuns), "tool runs"),
		stat(fmt.Sprintf("%d / %d", t.TokensIn, t.TokensOut), "tokens in / out"),
		stat(money(t.CostUSD), "cost"),
		stat(money(t.CostSavedUSD), "saved by the cache"),
		stat(fmt.Sprintf("%d / %d", t.CacheHits, t.CacheMisses), "cache hits / misses"))
}

// runPage shows one run: state, controls, totals and the tabs turns, log,
// operations, diff and checks.
func runPage(p *page, runIdentifier string) {
	errorLine := elementCreate("div", attrs{"class": "error"})
	head := elementCreate("div", attrs{"class": "card"})
	body := elementCreate("div", attrs{"class": "card"})
	tabs := elementCreate("div", attrs{"class": "tabs"})
	var run api.Run
	tab := "turns"
	var show, tabsRender func()
	headRender := func() {
		clear(head)
		replay := ""
		if run.ReplayOf != "" {
			replay = " · of " + run.ReplayOf
		}
		childrenAdd(head,
			elementCreate("div", attrs{"class": "row"}, elementCreate("h2", attrs{"class": "grow mono", "data-test": "run-id"}, run.Identifier), badge(run.State)),
			elementCreate("div", attrs{"class": "muted small"}, fmt.Sprintf("%s in %s · %s · %s on %s · executor %s · cache %s%s", run.Agent, run.Sandbox, run.Mode, run.Model, run.Backend, run.Executor, run.Cache, replay)))
		if run.Reason != "" || run.Boundary != "" {
			childrenAdd(head, elementCreate("div", attrs{"class": "small"}, strings.TrimSpace("held at "+run.Boundary+" ("+run.Reason+")")))
		}
		if run.Replay != nil {
			verdict := "same"
			if !run.Replay.Same {
				verdict = "differs"
			}
			line := elementCreate("div", attrs{"class": "row"}, elementCreate("span", nil, "replay"), badge(verdict))
			if f := run.Replay.First; f != nil {
				childrenAdd(line, elementCreate("span", attrs{"class": "small"}, fmt.Sprintf("turn %d %s: %s", f.Turn, f.ValueName, f.FailureText)))
			}
			childrenAdd(head, line)
		}
		childrenAdd(head, runStats(run))
		controls := runControls(p, &run, errorLine, func() { reload() })
		childrenAdd(controls,
			p.button("Replay", "", "replay", func() {
				replayed, err := client.RunReplay(run.Identifier, "")
				errorShow(errorLine, err)
				if err == nil {
					navigate("#/runs/" + replayed.Identifier)
				}
			}),
			p.button("Check", "", "check", func() {
				_, err := client.RunCheck(run.Identifier, api.CheckStart{})
				errorShow(errorLine, err)
				if err == nil {
					tab = "checks"
					reload()
				}
			}),
			p.button("Export", "", "export", func() { exportDownload(run.Identifier, errorLine) }),
			elementCreate("a", attrs{"href": "#/chat/" + run.Identifier}, elementCreate("button", nil, "Open in chat")))
		childrenAdd(head, controls, errorLine)
	}
	tabsRender = func() {
		clear(tabs)
		for _, tabName := range []string{"turns", "log", "operations", "diff", "checks"} {
			target := tabName
			class := ""
			if tabName == tab {
				class = "active"
			}
			b := elementCreate("button", attrs{"type": "button", "class": class, "data-test": "tab-" + tabName}, tabName)
			p.click(b, func() { tab = target; tabsRender(); show() })
			childrenAdd(tabs, b)
		}
	}
	show = func() {
		clear(body)
		switch tab {
		case "turns":
			turnsView(body, run)
		case "log":
			logView(p, body, run)
		case "operations":
			operationsView(p, body, run, errorLine)
		case "diff":
			runDiffView(p, body, run)
		case "checks":
			checksView(p, body, run)
		}
	}
	reload = func() {
		var err error
		run, err = client.RunShow(runIdentifier)
		errorShow(errorLine, err)
		if err != nil {
			return
		}
		headRender()
		tabsRender()
		if tab != "log" || body.Get("childElementCount").Int() == 0 {
			show()
		}
	}
	mainSet(elementCreate("div", attrs{"class": "page"}, head, tabs, body))
	reload()
	go func() {
		last := run.State + fmt.Sprint(len(run.Turns))
		for p.ctx.Err() == nil {
			select {
			case <-p.ctx.Done():
				return
			case <-time.After(time.Second):
			}
			shown, err := client.RunShow(runIdentifier)
			if err == nil && shown.State+fmt.Sprint(len(shown.Turns)) != last {
				last = shown.State + fmt.Sprint(len(shown.Turns))
				reload()
			}
		}
	}()
}

// reload is the reload of the run page on screen.
var reload func()

func turnsView(body js.Value, run api.Run) {
	if len(run.Turns) == 0 {
		childrenAdd(body, elementCreate("p", attrs{"class": "muted"}, "No turn yet."))
		return
	}
	for _, t := range run.Turns {
		head := fmt.Sprintf("turn %d · exit %d · %d rounds · %d tool runs · %s", t.TurnIndex, t.ExitCode, t.Totals.Rounds, t.Totals.ToolRuns, money(t.Totals.CostUSD))
		if t.Interrupted {
			head += " · interrupted"
		}
		childrenAdd(body, elementCreate("div", attrs{"class": "card"},
			elementCreate("div", attrs{"class": "meta"}, head),
			elementCreate("div", attrs{"class": "msg user"}, t.UserRequestText),
			elementCreate("div", attrs{"class": "msg bot", "data-test": "answer"}, turnAnswerText(t))))
	}
}

// turnAnswerText is what the agent printed in a turn, or why it printed
// nothing.
func turnAnswerText(t api.Turn) string {
	if t.Answer != "" {
		return t.Answer
	}
	return fmt.Sprintf("(no answer, exit %d)", t.ExitCode)
}

// revertConfirmed asks the server what reverting the run to before would
// change and asks the user to confirm it. It returns false on a no.
func revertConfirmed(runIdentifier, before, what string, errorLine js.Value) bool {
	planned, err := client.RunRevert(runIdentifier, api.RevertRequest{Before: before, DryRun: true})
	if err != nil {
		errorShow(errorLine, err)
		return false
	}
	paths := []string{}
	for _, c := range planned.Changes {
		paths = append(paths, c.Path)
	}
	question := fmt.Sprintf("Revert the sandbox to before %s? %d files change", what, len(planned.Changes))
	if len(paths) > 0 {
		question += ": " + strings.Join(paths, ", ")
	}
	question += ". The revert prints a snapshot that undoes it."
	return window.Call("confirm", question).Bool()
}

// logView follows the log of a run live.
func logView(p *page, body js.Value, run api.Run) {
	log := elementCreate("div", attrs{"class": "log", "data-test": "log"})
	kinds := map[string]bool{"llm": true, "tool": true, "file": true, "proc": true, "state": true}
	filters := elementCreate("div", attrs{"class": "row small"})
	for _, kind := range []string{"llm", "tool", "file", "proc", "state"} {
		k := kind
		box := elementCreate("input", attrs{"type": "checkbox", "checked": ""})
		p.on(box, "change", func(js.Value) {
			kinds[k] = box.Get("checked").Bool()
			rows := log.Call("querySelectorAll", "[data-kind="+k+"]")
			for i := 0; i < rows.Length(); i++ {
				display := ""
				if !kinds[k] {
					display = "none"
				}
				rows.Index(i).Get("style").Set("display", display)
			}
		})
		childrenAdd(filters, elementCreate("label", attrs{"class": "row"}, box, elementCreate("span", attrs{"class": "kind " + kind}, kind)))
	}
	childrenAdd(body, filters, log)
	go p.eventsFollow(run.Identifier, 0, func(e agenttrace.Event) {
		row := eventRow(e)
		if !kinds[e.Kind] {
			row.Get("style").Set("display", "none")
		}
		stick := log.Get("scrollTop").Float()+log.Get("clientHeight").Float() >= log.Get("scrollHeight").Float()-20
		childrenAdd(log, row)
		if stick {
			log.Set("scrollTop", log.Get("scrollHeight"))
		}
	})
}

// operationsView lists the operations; a file op opens its diff with a
// revert to before it.
func operationsView(p *page, body js.Value, run api.Run, errorLine js.Value) {
	detail := elementCreate("div", attrs{"class": "card"})
	detail.Get("style").Set("display", "none")
	ops, err := client.RunOperations(run.Identifier, api.EventsFilter{})
	if err != nil {
		errorShow(errorLine, err)
		return
	}
	reads := elementCreate("input", attrs{"type": "checkbox", "data-test": "show-reads"})
	p.on(reads, "change", func(js.Value) {
		display := "none"
		if reads.Get("checked").Bool() {
			display = ""
		}
		rows := body.Call("querySelectorAll", "[data-op=read]")
		for i := 0; i < rows.Length(); i++ {
			rows.Index(i).Get("style").Set("display", display)
		}
	})
	table := elementCreate("table", nil, elementCreate("tr", nil, elementCreate("th", nil, "#"), elementCreate("th", nil, "Turn"), elementCreate("th", nil, "Kind"), elementCreate("th", nil, "What"), elementCreate("th", attrs{"class": "hide-narrow"}, "Time")))
	for _, op := range ops {
		o := op
		what := ""
		switch o.Kind {
		case "llm":
			what = fmt.Sprintf("%s %d · %d in %d out · %s · %s", o.Model, o.Status, o.TokensIn, o.TokensOut, o.Cache, money(o.CostUSD))
		case "tool":
			what = o.ToolName
			if o.Failed {
				what += " FAILED"
			}
		case "file":
			what = fmt.Sprintf("%s %s %d bytes", o.FileOp, strings.TrimPrefix(o.Path, "spiffs/"), o.Bytes)
		case "proc":
			what = fmt.Sprintf("%s → exit %d", short(o.Command, 80), o.ExitCode)
		}
		row := elementCreate("tr", attrs{"class": "click", "data-test": "op-row", "data-kind": o.Kind, "data-op": o.FileOp, "data-path": o.Path},
			elementCreate("td", attrs{"class": "mono small"}, fmt.Sprint(o.Sequence)), elementCreate("td", nil, fmt.Sprint(o.Turn)),
			elementCreate("td", nil, elementCreate("span", attrs{"class": "kind " + o.Kind}, o.Kind)), elementCreate("td", nil, what),
			elementCreate("td", attrs{"class": "hide-narrow muted small"}, time.Duration(o.DurationNS).Round(time.Microsecond).String()))
		if o.FileOp == "read" {
			row.Get("style").Set("display", "none")
		}
		p.click(row, func() { operationOpen(p, detail, run, o, errorLine) })
		childrenAdd(table, row)
	}
	childrenAdd(body, elementCreate("label", attrs{"class": "row small muted"}, reads, "show file reads"), detail, elementCreate("div", attrs{"class": "scroll-x"}, table))
}

func operationOpen(p *page, detail js.Value, run api.Run, op api.Operation, errorLine js.Value) {
	clear(detail)
	detail.Get("style").Set("display", "")
	childrenAdd(detail, elementCreate("h3", nil, fmt.Sprintf("operation %d · %s", op.Sequence, op.Kind)))
	if op.Kind == "file" && op.DiffPresent {
		diff, err := client.RunOperationDiff(run.Identifier, op.Sequence)
		if err != nil {
			errorShow(errorLine, err)
		} else {
			childrenAdd(detail, diffView(diff))
		}
	} else {
		event, err := client.RunOperationShow(run.Identifier, op.Sequence)
		if err == nil {
			childrenAdd(detail, elementCreate("pre", attrs{"class": "diff"}, string(event)))
		}
	}
	if op.Kind == "file" && op.Revertible {
		revertResultElement := elementCreate("div", attrs{"class": "small", "data-test": "revert-result"})
		revert := p.button(fmt.Sprintf("Revert the sandbox to before op %d", op.Sequence), "danger", "revert-op", func() {
			before := fmt.Sprintf("op:%d", op.Sequence)
			if !revertConfirmed(run.Identifier, before, fmt.Sprintf("op %d", op.Sequence), errorLine) {
				return
			}
			answer, err := client.RunRevert(run.Identifier, api.RevertRequest{Before: before})
			errorShow(errorLine, err)
			if err == nil {
				revertResultElement.Set("textContent", fmt.Sprintf("reverted %d files · tree %s · undo: revert to snapshot %s", len(answer.Changes), answer.TreeHash[:12], answer.HistoryEntry[:12]))
				statusSet("reverted")
			}
		})
		childrenAdd(detail, elementCreate("div", attrs{"class": "row"}, revert), revertResultElement)
	}
}

func runDiffView(p *page, body js.Value, run api.Run) {
	output := elementCreate("div", nil)
	turn := elementCreate("select", attrs{"aria-label": "Turn"}, elementCreate("option", attrs{"value": "0"}, "whole run"))
	for _, t := range run.Turns {
		childrenAdd(turn, elementCreate("option", attrs{"value": fmt.Sprint(t.TurnIndex)}, fmt.Sprintf("turn %d", t.TurnIndex)))
	}
	load := func() {
		n := 0
		fmt.Sscan(elementValueText(turn), &n)
		diff, err := client.RunDiff(run.Identifier, n, "")
		clear(output)
		if err != nil {
			errorShow(output, err)
			return
		}
		childrenAdd(output, diffView(diff))
	}
	p.on(turn, "change", func(js.Value) { load() })
	revert := p.button("Revert the sandbox to before this run", "danger", "revert-run", func() {
		if !revertConfirmed(run.Identifier, "run", "this run", output) {
			return
		}
		answer, err := client.RunRevert(run.Identifier, api.RevertRequest{Before: "run"})
		if err != nil {
			errorShow(output, err)
			return
		}
		statusSet(fmt.Sprintf("reverted %d files", len(answer.Changes)))
	})
	childrenAdd(body, elementCreate("div", attrs{"class": "row"}, turn, revert), output)
	go load()
}

func checksView(p *page, body js.Value, run api.Run) {
	if len(run.Checks) == 0 {
		childrenAdd(body, elementCreate("p", attrs{"class": "muted"}, "No check yet. Check replays every turn on the old loop, the vm and cx.wasm, twice, and compares them."))
		return
	}
	for i := len(run.Checks) - 1; i >= 0; i-- {
		check, err := client.RunCheckShow(run.Checks[i])
		if err != nil {
			continue
		}
		verdict := check.Verdict
		if verdict == "" {
			verdict = check.State
		}
		card := elementCreate("div", attrs{"class": "card", "data-test": "check"},
			elementCreate("div", attrs{"class": "row"}, elementCreate("span", attrs{"class": "mono grow"}, check.Identifier), badge(verdict)),
			elementCreate("div", attrs{"class": "small muted"}, fmt.Sprintf("%s · %d repeats · %d replays", strings.Join(check.Executors, ", "), check.Repeats, len(check.Results))))
		if f := check.First; f != nil {
			childrenAdd(card, elementCreate("div", attrs{"class": "small"}, fmt.Sprintf("first difference: turn %d %s on %s: %s", f.Turn, f.ValueName, f.Executor, f.FailureText)))
		}
		table := elementCreate("table", nil, elementCreate("tr", nil, elementCreate("th", nil, "Executor"), elementCreate("th", nil, "Repeat"), elementCreate("th", nil, "Turn"), elementCreate("th", nil, "Exit"), elementCreate("th", nil, "Tree"), elementCreate("th", nil, "Same"), elementCreate("th", attrs{"class": "hide-narrow"}, "Seconds")))
		for _, v := range check.Results {
			same := "same"
			if !v.Same {
				same = "differs"
			}
			tree := v.TreeHash
			if len(tree) > 12 {
				tree = tree[:12]
			}
			childrenAdd(table, elementCreate("tr", nil, elementCreate("td", nil, v.Executor), elementCreate("td", nil, fmt.Sprint(v.Repeat)), elementCreate("td", nil, fmt.Sprint(v.Turn)), elementCreate("td", nil, fmt.Sprint(v.ExitCode)),
				elementCreate("td", attrs{"class": "mono small"}, tree), elementCreate("td", nil, badge(same)), elementCreate("td", attrs{"class": "hide-narrow"}, fmt.Sprintf("%.1f", v.Seconds))))
		}
		childrenAdd(card, elementCreate("div", attrs{"class": "scroll-x"}, table))
		childrenAdd(body, card)
	}
}

// exportDownload fetches the export with the token and hands the browser
// the tar as a file.
func exportDownload(runIdentifier string, errorLine js.Value) {
	archive, err := client.RunExport(runIdentifier)
	if err != nil {
		errorShow(errorLine, err)
		return
	}
	content, err := io.ReadAll(archive)
	archive.Close()
	if err != nil {
		errorShow(errorLine, err)
		return
	}
	array := js.Global().Get("Uint8Array").New(len(content))
	js.CopyBytesToJS(array, content)
	blob := js.Global().Get("Blob").New([]any{array}, map[string]any{"type": "application/x-tar"})
	url := js.Global().Get("URL").Call("createObjectURL", blob)
	link := elementCreate("a", attrs{"href": url.String(), "download": runIdentifier + ".tar"})
	document.Get("body").Call("appendChild", link)
	link.Call("click")
	link.Call("remove")
	js.Global().Get("URL").Call("revokeObjectURL", url)
	statusSet("export saved; it holds every request, reply and file the agent read")
}
