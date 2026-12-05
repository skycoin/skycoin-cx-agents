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
	errorLine := h("div", attrs{"class": "error"})
	list := h("div", attrs{"class": "scroll-x"})
	refresh := func() bool {
		runs, err := client.RunList(api.RunListFilter{})
		errorShow(errorLine, err)
		active := false
		table := h("table", nil, h("tr", nil, h("th", nil, "Run"), h("th", nil, "Sandbox"), h("th", nil, "Agent"), h("th", nil, "State"),
			h("th", nil, "Turns"), h("th", attrs{"class": "hide-narrow"}, "Tokens"), h("th", nil, "Cost"), h("th", attrs{"class": "hide-narrow"}, "Updated")))
		for i := len(runs) - 1; i >= 0; i-- {
			r := runs[i]
			active = active || api.RunActive(r.State)
			mode := ""
			if r.Mode != api.ModeRecord {
				mode = " · " + r.Mode
			}
			row := h("tr", attrs{"class": "click", "data-test": "run-row"},
				h("td", attrs{"class": "mono small"}, r.ID), h("td", nil, r.Sandbox), h("td", nil, r.Agent+mode), h("td", nil, badge(r.State)),
				h("td", nil, fmt.Sprint(r.Turns)), h("td", attrs{"class": "hide-narrow"}, fmt.Sprintf("%d / %d", r.TokensIn, r.TokensOut)),
				h("td", nil, money(r.CostUSD)), h("td", attrs{"class": "hide-narrow muted"}, ago(r.Updated)))
			target := r.ID
			p.click(row, func() { navigate("#/runs/" + target) })
			childrenAdd(table, row)
		}
		clear(list)
		if len(runs) == 0 {
			childrenAdd(list, h("p", attrs{"class": "muted"}, "No run yet. Start one from Chat."))
		} else {
			childrenAdd(list, table)
		}
		return active
	}
	mainSet(h("div", attrs{"class": "page"}, h("div", attrs{"class": "card"}, h("h2", nil, "Runs"), list, errorLine)))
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

// runControls are the pause, resume and stop buttons of a run, shown for
// the states they fit.
func runControls(p *page, run *api.Run, errorLine js.Value, changed func()) js.Value {
	row := h("div", attrs{"class": "row"})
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
	id := run.ID
	if run.Mode != api.ModeReplay {
		switch run.State {
		case api.RunStateRunning, api.RunStateIdle:
			childrenAdd(row, act("Pause", "", "pause", func() (api.Run, error) { return client.RunPause(id) }))
		case api.RunStatePaused, api.RunStatePausing, api.RunStateCheckpointed:
			childrenAdd(row, act("Resume", "primary", "resume", func() (api.Run, error) { return client.RunResume(id, api.RunResume{}) }))
		}
		if api.RunActive(run.State) || run.State == api.RunStateIdle || run.State == api.RunStateCheckpointed {
			childrenAdd(row, act("Stop", "danger", "stop", func() (api.Run, error) { return client.RunStop(id, false) }))
		}
		if run.Reason == api.ReasonCostLimit {
			childrenAdd(row, act("Raise limit ×2", "", "raise", func() (api.Run, error) {
				limit := run.MaxCostUSD * 2
				return client.RunResume(id, api.RunResume{MaxCostUSD: &limit})
			}))
		}
	}
	return row
}

func runStats(r api.Run) js.Value {
	t := r.Totals
	stat := func(statValue, label string) js.Value { return h("div", nil, h("b", nil, statValue), label) }
	return h("div", attrs{"class": "stats"},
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
func runPage(p *page, id string) {
	errorLine := h("div", attrs{"class": "error"})
	head := h("div", attrs{"class": "card"})
	body := h("div", attrs{"class": "card"})
	tabs := h("div", attrs{"class": "tabs"})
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
			h("div", attrs{"class": "row"}, h("h2", attrs{"class": "grow mono", "data-test": "run-id"}, run.ID), badge(run.State)),
			h("div", attrs{"class": "muted small"}, fmt.Sprintf("%s in %s · %s · %s on %s · executor %s · cache %s%s", run.Agent, run.Sandbox, run.Mode, run.Model, run.Backend, run.Executor, run.Cache, replay)))
		if run.Reason != "" || run.Boundary != "" {
			childrenAdd(head, h("div", attrs{"class": "small"}, strings.TrimSpace("held at "+run.Boundary+" ("+run.Reason+")")))
		}
		if run.Replay != nil {
			verdict := "same"
			if !run.Replay.Same {
				verdict = "differs"
			}
			line := h("div", attrs{"class": "row"}, h("span", nil, "replay"), badge(verdict))
			if f := run.Replay.First; f != nil {
				childrenAdd(line, h("span", attrs{"class": "small"}, fmt.Sprintf("turn %d %s: %s", f.Turn, f.ValueName, f.FailureText)))
			}
			childrenAdd(head, line)
		}
		childrenAdd(head, runStats(run))
		controls := runControls(p, &run, errorLine, func() { reload() })
		childrenAdd(controls,
			p.button("Replay", "", "replay", func() {
				replayed, err := client.RunReplay(run.ID, "")
				errorShow(errorLine, err)
				if err == nil {
					navigate("#/runs/" + replayed.ID)
				}
			}),
			p.button("Check", "", "check", func() {
				_, err := client.RunCheck(run.ID, api.CheckStart{})
				errorShow(errorLine, err)
				if err == nil {
					tab = "checks"
					reload()
				}
			}),
			p.button("Export", "", "export", func() { exportDownload(run.ID, errorLine) }),
			h("a", attrs{"href": "#/chat/" + run.ID}, h("button", nil, "Open in chat")))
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
			b := h("button", attrs{"type": "button", "class": class, "data-test": "tab-" + tabName}, tabName)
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
		run, err = client.RunShow(id)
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
	mainSet(h("div", attrs{"class": "page"}, head, tabs, body))
	reload()
	go func() {
		last := run.State + fmt.Sprint(len(run.Turns))
		for p.ctx.Err() == nil {
			select {
			case <-p.ctx.Done():
				return
			case <-time.After(time.Second):
			}
			shown, err := client.RunShow(id)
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
		childrenAdd(body, h("p", attrs{"class": "muted"}, "No turn yet."))
		return
	}
	for _, t := range run.Turns {
		head := fmt.Sprintf("turn %d · exit %d · %d rounds · %d tool runs · %s", t.N, t.ExitCode, t.Totals.Rounds, t.Totals.ToolRuns, money(t.Totals.CostUSD))
		if t.Interrupted {
			head += " · interrupted"
		}
		childrenAdd(body, h("div", attrs{"class": "card"},
			h("div", attrs{"class": "meta"}, head),
			h("div", attrs{"class": "msg user"}, t.UserRequestText),
			h("div", attrs{"class": "msg bot", "data-test": "answer"}, turnAnswerText(t))))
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
func revertConfirmed(runID, before, what string, errorLine js.Value) bool {
	planned, err := client.RunRevert(runID, api.RevertRequest{Before: before, DryRun: true})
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
	log := h("div", attrs{"class": "log", "data-test": "log"})
	kinds := map[string]bool{"llm": true, "tool": true, "file": true, "proc": true, "state": true}
	filters := h("div", attrs{"class": "row small"})
	for _, kind := range []string{"llm", "tool", "file", "proc", "state"} {
		k := kind
		box := h("input", attrs{"type": "checkbox", "checked": ""})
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
		childrenAdd(filters, h("label", attrs{"class": "row"}, box, h("span", attrs{"class": "kind " + kind}, kind)))
	}
	childrenAdd(body, filters, log)
	go p.eventsFollow(run.ID, 0, func(e agenttrace.Event) {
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
	detail := h("div", attrs{"class": "card"})
	detail.Get("style").Set("display", "none")
	ops, err := client.RunOperations(run.ID, api.EventsFilter{})
	if err != nil {
		errorShow(errorLine, err)
		return
	}
	reads := h("input", attrs{"type": "checkbox", "data-test": "show-reads"})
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
	table := h("table", nil, h("tr", nil, h("th", nil, "#"), h("th", nil, "Turn"), h("th", nil, "Kind"), h("th", nil, "What"), h("th", attrs{"class": "hide-narrow"}, "Time")))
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
		row := h("tr", attrs{"class": "click", "data-test": "op-row", "data-kind": o.Kind, "data-op": o.FileOp, "data-path": o.Path},
			h("td", attrs{"class": "mono small"}, fmt.Sprint(o.Sequence)), h("td", nil, fmt.Sprint(o.Turn)),
			h("td", nil, h("span", attrs{"class": "kind " + o.Kind}, o.Kind)), h("td", nil, what),
			h("td", attrs{"class": "hide-narrow muted small"}, time.Duration(o.DurationNS).Round(time.Microsecond).String()))
		if o.FileOp == "read" {
			row.Get("style").Set("display", "none")
		}
		p.click(row, func() { operationOpen(p, detail, run, o, errorLine) })
		childrenAdd(table, row)
	}
	childrenAdd(body, h("label", attrs{"class": "row small muted"}, reads, "show file reads"), detail, h("div", attrs{"class": "scroll-x"}, table))
}

func operationOpen(p *page, detail js.Value, run api.Run, op api.Operation, errorLine js.Value) {
	clear(detail)
	detail.Get("style").Set("display", "")
	childrenAdd(detail, h("h3", nil, fmt.Sprintf("operation %d · %s", op.Sequence, op.Kind)))
	if op.Kind == "file" && op.DiffPresent {
		diff, err := client.RunOperationDiff(run.ID, op.Sequence)
		if err != nil {
			errorShow(errorLine, err)
		} else {
			childrenAdd(detail, diffView(diff))
		}
	} else {
		event, err := client.RunOperationShow(run.ID, op.Sequence)
		if err == nil {
			childrenAdd(detail, h("pre", attrs{"class": "diff"}, string(event)))
		}
	}
	if op.Kind == "file" && op.Revertible {
		revertResultElement := h("div", attrs{"class": "small", "data-test": "revert-result"})
		revert := p.button(fmt.Sprintf("Revert the sandbox to before op %d", op.Sequence), "danger", "revert-op", func() {
			before := fmt.Sprintf("op:%d", op.Sequence)
			if !revertConfirmed(run.ID, before, fmt.Sprintf("op %d", op.Sequence), errorLine) {
				return
			}
			answer, err := client.RunRevert(run.ID, api.RevertRequest{Before: before})
			errorShow(errorLine, err)
			if err == nil {
				revertResultElement.Set("textContent", fmt.Sprintf("reverted %d files · tree %s · undo: revert to snapshot %s", len(answer.Changes), answer.TreeHash[:12], answer.HistoryEntry[:12]))
				statusSet("reverted")
			}
		})
		childrenAdd(detail, h("div", attrs{"class": "row"}, revert), revertResultElement)
	}
}

func runDiffView(p *page, body js.Value, run api.Run) {
	output := h("div", nil)
	turn := h("select", attrs{"aria-label": "Turn"}, h("option", attrs{"value": "0"}, "whole run"))
	for _, t := range run.Turns {
		childrenAdd(turn, h("option", attrs{"value": fmt.Sprint(t.N)}, fmt.Sprintf("turn %d", t.N)))
	}
	load := func() {
		n := 0
		fmt.Sscan(elementValueText(turn), &n)
		diff, err := client.RunDiff(run.ID, n, "")
		clear(output)
		if err != nil {
			errorShow(output, err)
			return
		}
		childrenAdd(output, diffView(diff))
	}
	p.on(turn, "change", func(js.Value) { load() })
	revert := p.button("Revert the sandbox to before this run", "danger", "revert-run", func() {
		if !revertConfirmed(run.ID, "run", "this run", output) {
			return
		}
		answer, err := client.RunRevert(run.ID, api.RevertRequest{Before: "run"})
		if err != nil {
			errorShow(output, err)
			return
		}
		statusSet(fmt.Sprintf("reverted %d files", len(answer.Changes)))
	})
	childrenAdd(body, h("div", attrs{"class": "row"}, turn, revert), output)
	go load()
}

func checksView(p *page, body js.Value, run api.Run) {
	if len(run.Checks) == 0 {
		childrenAdd(body, h("p", attrs{"class": "muted"}, "No check yet. Check replays every turn on the old loop, the vm and cx.wasm, twice, and compares them."))
		return
	}
	for i := len(run.Checks) - 1; i >= 0; i-- {
		check, err := client.CheckShow(run.Checks[i])
		if err != nil {
			continue
		}
		verdict := check.Verdict
		if verdict == "" {
			verdict = check.State
		}
		card := h("div", attrs{"class": "card", "data-test": "check"},
			h("div", attrs{"class": "row"}, h("span", attrs{"class": "mono grow"}, check.ID), badge(verdict)),
			h("div", attrs{"class": "small muted"}, fmt.Sprintf("%s · %d repeats · %d replays", strings.Join(check.Executors, ", "), check.Repeats, len(check.Results))))
		if f := check.First; f != nil {
			childrenAdd(card, h("div", attrs{"class": "small"}, fmt.Sprintf("first difference: turn %d %s on %s: %s", f.Turn, f.ValueName, f.Executor, f.FailureText)))
		}
		table := h("table", nil, h("tr", nil, h("th", nil, "Executor"), h("th", nil, "Repeat"), h("th", nil, "Turn"), h("th", nil, "Exit"), h("th", nil, "Tree"), h("th", nil, "Same"), h("th", attrs{"class": "hide-narrow"}, "Seconds")))
		for _, v := range check.Results {
			same := "same"
			if !v.Same {
				same = "differs"
			}
			tree := v.TreeHash
			if len(tree) > 12 {
				tree = tree[:12]
			}
			childrenAdd(table, h("tr", nil, h("td", nil, v.Executor), h("td", nil, fmt.Sprint(v.Repeat)), h("td", nil, fmt.Sprint(v.Turn)), h("td", nil, fmt.Sprint(v.ExitCode)),
				h("td", attrs{"class": "mono small"}, tree), h("td", nil, badge(same)), h("td", attrs{"class": "hide-narrow"}, fmt.Sprintf("%.1f", v.Seconds))))
		}
		childrenAdd(card, h("div", attrs{"class": "scroll-x"}, table))
		childrenAdd(body, card)
	}
}

// exportDownload fetches the export with the token and hands the browser
// the tar as a file.
func exportDownload(id string, errorLine js.Value) {
	archive, err := client.RunExport(id)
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
	link := h("a", attrs{"href": url.String(), "download": id + ".tar"})
	document.Get("body").Call("appendChild", link)
	link.Call("click")
	link.Call("remove")
	js.Global().Get("URL").Call("revokeObjectURL", url)
	statusSet("export saved; it holds every request, reply and file the agent read")
}
