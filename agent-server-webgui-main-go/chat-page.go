//go:build js && wasm

package main

import (
	"fmt"
	"strings"
	"syscall/js"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
)

// chatPage is a conversation with an agent in a sandbox: a new run on the
// first message, the same run for each next one, the agent's work live
// beside it.
func chatPage(p *page, runIdentifier string) {
	errorLine := elementCreate("div", attrs{"class": "error", "data-test": "error"})
	bubbles := elementCreate("div", attrs{"class": "bubbles", "data-test": "bubbles"})
	activity := elementCreate("div", attrs{"class": "log", "data-test": "activity"})
	controls := elementCreate("div", nil)
	runLine := elementCreate("div", attrs{"class": "small muted"})
	text := elementCreate("textarea", attrs{"rows": "2", "placeholder": "Message the agent", "aria-label": "Message", "data-test": "message"})

	sandbox := elementCreate("select", attrs{"data-test": "chat-sandbox", "aria-label": "Sandbox"})
	newSandbox := elementCreate("input", attrs{"placeholder": "or a new sandbox name", "data-test": "chat-new-sandbox", "aria-label": "New sandbox"})
	agent := elementCreate("select", attrs{"data-test": "chat-agent", "aria-label": "Agent"})
	backend := elementCreate("select", attrs{"data-test": "chat-backend", "aria-label": "Backend"})
	codeTools := elementCreate("input", attrs{"type": "checkbox", "data-test": "chat-code-tools", "aria-label": "Code tools"})
	cache := elementCreate("select", attrs{"aria-label": "Saved model answers", "data-test": "chat-cache", "title": "A saved model answer is reused when the agent sends exactly the same request again, so it costs nothing."},
		elementCreate("option", attrs{"value": "use"}, "reuse a saved answer"),
		elementCreate("option", attrs{"value": "refresh"}, "ask the model again, save the new answer"),
		elementCreate("option", attrs{"value": "off"}, "ask the model, save nothing"))
	setup := elementCreate("div", attrs{"class": "fields"},
		elementCreate("label", nil, "sandbox"), sandbox, elementCreate("label", nil, ""), newSandbox,
		elementCreate("label", nil, "agent"), agent, elementCreate("label", nil, "backend"), backend,
		elementCreate("label", nil, "run_cx tool"), elementCreate("span", nil, codeTools), elementCreate("label", nil, "model answers"), cache)

	var run api.Run
	following := false
	var render func()

	bubblesRender := func() {
		clear(bubbles)
		if run.Identifier == "" {
			childrenAdd(bubbles, elementCreate("p", attrs{"class": "empty"}, "Pick a sandbox and an agent, then send a message. The stub backend answers for free; try [[tool write_file {\"path\":\"/spiffs/a.txt\",\"content\":\"hi\"}]]."))
			return
		}
		for _, t := range run.Turns {
			childrenAdd(bubbles, elementCreate("div", attrs{"class": "msg user"}, t.UserRequestText))
			if t.End.IsZero() && api.RunActive(run.State) {
				childrenAdd(bubbles, elementCreate("div", attrs{"class": "msg bot working", "data-test": "working"}, fmt.Sprintf("working · %d rounds · %d tool runs", t.Totals.Rounds, t.Totals.ToolRuns)))
				continue
			}
			answer := t.Answer
			if answer == "" {
				answer = fmt.Sprintf("(no answer, exit %d)", t.ExitCode)
			}
			childrenAdd(bubbles, elementCreate("div", attrs{"class": "msg bot", "data-test": "answer"}, answer),
				elementCreate("div", attrs{"class": "meta"}, fmt.Sprintf("turn %d · %d rounds · %s · %s", t.TurnIndex, t.Totals.Rounds, t.Totals.TokenCountsText(), money(t.Totals.CostUSD))))
		}
		main := document.Call("getElementById", "main")
		main.Set("scrollTop", main.Get("scrollHeight"))
	}

	follow := func() {
		if following || run.Identifier == "" {
			return
		}
		following = true
		after := 0
		go func() {
			defer func() { following = false }()
			after = p.eventsFollow(run.Identifier, after, func(e agenttrace.Event) {
				childrenAdd(activity, eventRow(e))
				activity.Set("scrollTop", activity.Get("scrollHeight"))
				if e.Kind == agenttrace.KindState || e.Kind == agenttrace.KindLLM {
					render()
				}
			})
			render()
		}()
	}

	render = func() {
		if run.Identifier != "" {
			if shown, err := client.RunShow(run.Identifier); err == nil {
				run = shown
			}
		}
		bubblesRender()
		clear(controls)
		clear(runLine)
		if run.Identifier == "" {
			setup.Get("style").Set("display", "")
			return
		}
		setup.Get("style").Set("display", "none")
		childrenAdd(runLine, elementCreate("a", attrs{"href": "#/runs/" + run.Identifier, "class": "mono"}, run.Identifier), " · ", run.Agent+" in "+run.Sandbox+" · "+run.Backend+" · ", badge(run.State))
		if run.Boundary != "" {
			childrenAdd(runLine, " held at "+run.Boundary+" ("+run.Reason+")")
		} else if run.Reason != "" {
			childrenAdd(runLine, " "+run.Reason)
		}
		childrenAdd(controls, runControls(p, &run, errorLine, func() { render(); follow() }))
		newChat := p.button("New chat", "", "new-chat", func() { navigate("#/chat/new-" + fmt.Sprint(time.Now().UnixNano())) })
		childrenAdd(controls, elementCreate("div", attrs{"class": "row"}, newChat))
		if api.RunActive(run.State) {
			follow()
		}
	}

	send := p.button("Send", "primary", "send", func() {
		userRequestText := strings.TrimSpace(elementValueText(text))
		if userRequestText == "" {
			return
		}
		var err error
		if run.Identifier == "" {
			sandboxName := strings.TrimSpace(elementValueText(newSandbox))
			if sandboxName != "" {
				if _, err = client.SandboxCreate(api.SandboxCreate{SandboxName: sandboxName}); err != nil {
					errorShow(errorLine, err)
					return
				}
			} else {
				sandboxName = elementValueText(sandbox)
			}
			request := api.RunStart{Sandbox: sandboxName, Agent: elementValueText(agent), Backend: elementValueText(backend), UserRequestText: userRequestText, Cache: elementValueText(cache)}
			if codeTools.Get("checked").Bool() {
				request.CodeTools = []string{"run_cx"}
			}
			run, err = client.RunStart(request)
			if err == nil {
				window.Get("history").Call("replaceState", nil, "", "#/chat/"+run.Identifier)
			}
		} else {
			var sent api.RunSent
			sent, err = client.RunSend(run.Identifier, userRequestText)
			run = sent.Run
		}
		errorShow(errorLine, err)
		if err == nil {
			text.Set("value", "")
			render()
			follow()
		}
	})
	keys := js.FuncOf(func(this js.Value, args []js.Value) any {
		event := args[0]
		if event.Get("key").String() == "Enter" && !event.Get("shiftKey").Bool() {
			event.Call("preventDefault")
			send.Call("click")
		}
		return nil
	})
	p.funcs = append(p.funcs, keys)
	text.Call("addEventListener", "keydown", keys)

	mainSet(elementCreate("div", attrs{"class": "page chat"},
		elementCreate("div", attrs{"class": "card"}, runLine, bubbles, elementCreate("div", attrs{"class": "composer"}, text, send), errorLine),
		elementCreate("div", attrs{"class": "card"}, elementCreate("h3", nil, "Run"), setup, controls, elementCreate("h3", nil, "Activity"), activity)))

	go func() {
		var loadErrors []string
		sandboxes, err := client.SandboxList()
		if err != nil {
			loadErrors = append(loadErrors, "sandboxes: "+err.Error())
		}
		for _, s := range sandboxes {
			option := elementCreate("option", nil, s.SandboxName)
			if s.SandboxName == api.SandboxNameDefault {
				option.Set("selected", true)
			}
			childrenAdd(sandbox, option)
		}
		if err == nil && len(sandboxes) == 0 {
			newSandbox.Set("value", api.SandboxNameDefault)
		}
		agents, err := client.AgentList()
		if err != nil {
			loadErrors = append(loadErrors, "agents: "+err.Error())
		}
		for _, a := range agents {
			option := elementCreate("option", nil, a.AgentName)
			if a.AgentName == api.AgentNameDefault {
				option.Set("selected", true)
			}
			childrenAdd(agent, option)
		}
		backends, err := client.BackendList()
		if err != nil {
			loadErrors = append(loadErrors, "backends: "+err.Error())
		}
		for _, b := range backends {
			childrenAdd(backend, elementCreate("option", attrs{"value": b.BackendName}, fmt.Sprintf("%s (%s)", b.BackendName, b.Model)))
		}
		if len(loadErrors) > 0 {
			errorLine.Set("textContent", "The agent server at "+client.Base+" did not answer, so the lists are empty. Check that agent-server is running. "+strings.Join(loadErrors, "; "))
		}
		if strings.HasPrefix(runIdentifier, "r-") {
			run.Identifier = runIdentifier
		}
		render()
	}()
}
