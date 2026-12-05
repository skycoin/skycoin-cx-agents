//go:build js && wasm

// Command agent-server-webgui is the web GUI of the agent server: Go
// compiled to js/wasm, served by the server at / and calling the same API
// as agent-server-cli through agent-server-api-go. It holds only the API
// token, in the tab's sessionStorage.
package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"syscall/js"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

var (
	window   = js.Global()
	document = window.Get("document")
	client   *api.Client
	current  *page
)

// page is the page on screen: its context ends when another page opens,
// which stops its streams, and its callbacks are released then.
type page struct {
	ctx    context.Context
	cancel context.CancelFunc
	funcs  []js.Func
}

func (p *page) release() {
	p.cancel()
	for _, f := range p.funcs {
		f.Release()
	}
}

func main() {
	token := tokenTake()
	client = api.ClientMake(window.Get("location").Get("origin").String(), token)
	window.Call("addEventListener", "hashchange", js.FuncOf(func(this js.Value, args []js.Value) any {
		go route()
		return nil
	}))
	if token == "" {
		mainSet(elementCreate("div", attrs{"class": "page"}, elementCreate("p", attrs{"class": "empty"}, "Open the address the server printed, http://127.0.0.1:18090/#token=..., or put the token of DATA/api.token after #token=.")))
	} else {
		go route()
	}
	window.Set("agentServerReady", true)
	select {}
}

// tokenTake moves a token in the URL fragment to sessionStorage, so it is
// never sent to the server in a URL or kept in the history.
func tokenTake() string {
	storage := window.Get("sessionStorage")
	hash := window.Get("location").Get("hash").String()
	if rest, found := strings.CutPrefix(hash, "#token="); found {
		token, next, _ := strings.Cut(rest, "&")
		storage.Call("setItem", "agent-server-token", token)
		target := "#/chat"
		if strings.HasPrefix(next, "/") {
			target = "#" + next
		}
		window.Get("history").Call("replaceState", nil, "", window.Get("location").Get("pathname").String()+target)
		return token
	}
	if saved := storage.Call("getItem", "agent-server-token"); !saved.IsNull() {
		return saved.String()
	}
	return ""
}

// route opens the page the hash names: #/chat[/RUN], #/runs, #/runs/RUN,
// #/sandboxes, #/sandboxes/NAME.
func route() {
	if current != nil {
		current.release()
	}
	ctx, cancel := context.WithCancel(context.Background())
	current = &page{ctx: ctx, cancel: cancel}
	hash := strings.TrimPrefix(window.Get("location").Get("hash").String(), "#")
	parts := strings.Split(strings.Trim(hash, "/"), "/")
	pageName := parts[0]
	argument := ""
	if len(parts) > 1 {
		argument = parts[1]
	}
	navigationMark(pageName)
	switch pageName {
	case "runs":
		if argument != "" {
			runPage(current, argument)
		} else {
			runsPage(current)
		}
	case "sandboxes":
		if argument != "" {
			sandboxPage(current, argument)
		} else {
			sandboxesPage(current)
		}
	default:
		chatPage(current, argument)
	}
}

func navigationMark(pageName string) {
	if pageName == "" {
		pageName = "chat"
	}
	links := document.Call("querySelectorAll", "#nav a")
	for i := 0; i < links.Length(); i++ {
		link := links.Index(i)
		if link.Get("dataset").Get("page").String() == pageName {
			link.Get("classList").Call("add", "active")
		} else {
			link.Get("classList").Call("remove", "active")
		}
	}
}

func navigate(hash string) {
	window.Get("location").Set("hash", hash)
}

// attrs are the attributes of an element.
type attrs map[string]string

// elementCreate makes an element with attributes and children: elements, strings
// (text) or nil (skipped).
func elementCreate(tag string, a attrs, children ...any) js.Value {
	element := document.Call("createElement", tag)
	for attributeName, attributeValue := range a {
		element.Call("setAttribute", attributeName, attributeValue)
	}
	childrenAdd(element, children...)
	return element
}

func childrenAdd(element js.Value, children ...any) {
	for _, child := range children {
		switch c := child.(type) {
		case nil:
		case js.Value:
			if !c.IsUndefined() && !c.IsNull() {
				element.Call("appendChild", c)
			}
		case string:
			element.Call("appendChild", document.Call("createTextNode", c))
		case []js.Value:
			for _, each := range c {
				element.Call("appendChild", each)
			}
		}
	}
}

// clear removes every child of an element.
func clear(element js.Value) {
	element.Set("textContent", "")
}

func mainSet(content js.Value) {
	main := document.Call("getElementById", "main")
	clear(main)
	main.Call("appendChild", content)
}

// on calls f in its own goroutine for each event, so f may call the API.
func (p *page) on(element js.Value, event string, f func(js.Value)) {
	callback := js.FuncOf(func(this js.Value, args []js.Value) any {
		if event == "submit" {
			args[0].Call("preventDefault")
		}
		go f(args[0])
		return nil
	})
	p.funcs = append(p.funcs, callback)
	element.Call("addEventListener", event, callback)
}

func (p *page) click(element js.Value, f func()) {
	p.on(element, "click", func(js.Value) { f() })
}

// button makes a button that runs f, disabled while it runs.
func (p *page) button(label, class, test string, f func()) js.Value {
	b := elementCreate("button", attrs{"type": "button", "class": class, "data-test": test}, label)
	p.click(b, func() {
		b.Set("disabled", true)
		defer b.Set("disabled", false)
		f()
	})
	return b
}

func elementValueText(element js.Value) string {
	return element.Get("value").String()
}

// statusSet shows a short message in the header, cleared after a while.
func statusSet(text string) {
	status := document.Call("getElementById", "status")
	status.Set("textContent", text)
	go func() {
		time.Sleep(6 * time.Second)
		if status.Get("textContent").String() == text {
			status.Set("textContent", "")
		}
	}()
}

// errorShow shows an API error in an element.
func errorShow(element js.Value, err error) {
	if err == nil {
		element.Set("textContent", "")
		return
	}
	var apiError *api.Error
	if errors.As(err, &apiError) {
		element.Set("textContent", apiError.Code+": "+apiError.ErrorText)
	} else {
		element.Set("textContent", err.Error())
	}
}

func badge(state string) js.Value {
	return elementCreate("span", attrs{"class": "badge " + state, "data-test": "state"}, state)
}

func money(usd float64) string {
	if usd == 0 {
		return "$0"
	}
	if usd < 0.01 {
		return fmt.Sprintf("$%.6f", usd)
	}
	return fmt.Sprintf("$%.4f", usd)
}

func short(text string, most int) string {
	text = strings.ReplaceAll(text, "\n", " ")
	if len(text) > most {
		return text[:most] + "..."
	}
	return text
}

func ago(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	}
	return t.Format("2006-01-02")
}

// diffView renders a unified diff with its lines colored.
func diffView(text string) js.Value {
	pre := elementCreate("pre", attrs{"class": "diff", "data-test": "diff"})
	if text == "" {
		pre.Set("textContent", "No change.")
		return pre
	}
	for _, line := range strings.SplitAfter(text, "\n") {
		if line == "" {
			continue
		}
		class := ""
		switch {
		case strings.HasPrefix(line, "+++"), strings.HasPrefix(line, "---"), strings.HasPrefix(line, "#"), strings.HasPrefix(line, "diff "):
			class = "head"
		case strings.HasPrefix(line, "@@"):
			class = "hunk"
		case strings.HasPrefix(line, "+"):
			class = "add"
		case strings.HasPrefix(line, "-"):
			class = "del"
		}
		if class == "" {
			childrenAdd(pre, line)
			continue
		}
		childrenAdd(pre, elementCreate("span", attrs{"class": class}, line))
	}
	return pre
}

// bytesText is a byte count for people: 1.4 KiB, 256 MiB.
func bytesText(n int64) string {
	units := []string{"B", "KiB", "MiB", "GiB"}
	scaledByteCount := float64(n)
	unit := 0
	for scaledByteCount >= 1024 && unit < len(units)-1 {
		scaledByteCount /= 1024
		unit++
	}
	if unit == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f %s", scaledByteCount, units[unit])
}
