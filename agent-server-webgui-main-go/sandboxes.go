//go:build js && wasm

package main

import (
	"fmt"
	"syscall/js"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// sandboxesPage lists the sandboxes and makes new ones.
func sandboxesPage(p *page) {
	list := elementCreate("div", attrs{"class": "scroll-x"})
	errorLine := elementCreate("div", attrs{"class": "error"})
	sandboxNameInput := elementCreate("input", attrs{"placeholder": "name, a-z 0-9 -", "data-test": "sandbox-name", "aria-label": "Sandbox name"})
	history := elementCreate("select", attrs{"data-test": "sandbox-history", "aria-label": "File history"},
		elementCreate("option", attrs{"value": "operations"}, "history: every operation"),
		elementCreate("option", attrs{"value": "snapshots"}, "history: snapshots per turn"),
		elementCreate("option", attrs{"value": "off"}, "history: off"))
	scope := elementCreate("select", attrs{"aria-label": "Model cache"},
		elementCreate("option", attrs{"value": "shared"}, "cache: shared"),
		elementCreate("option", attrs{"value": "private"}, "cache: private"))
	var refresh func()
	create := p.button("Create", "primary", "sandbox-create", func() {
		_, err := client.SandboxCreate(api.SandboxCreate{SandboxName: elementValueText(sandboxNameInput), History: elementValueText(history), CacheScope: elementValueText(scope)})
		errorShow(errorLine, err)
		if err == nil {
			sandboxNameInput.Set("value", "")
			statusSet("sandbox created")
			refresh()
		}
	})
	refresh = func() {
		sandboxes, err := client.SandboxList()
		errorShow(errorLine, err)
		table := elementCreate("table", nil, elementCreate("tr", nil, elementCreate("th", nil, "Name"), elementCreate("th", nil, "State"), elementCreate("th", nil, "History"), elementCreate("th", nil, "Files"), elementCreate("th", attrs{"class": "hide-narrow"}, "Bytes"), elementCreate("th", nil, "Runs")))
		for _, s := range sandboxes {
			row := elementCreate("tr", attrs{"class": "click", "data-test": "sandbox-row"},
				elementCreate("td", nil, elementCreate("b", nil, s.SandboxName)), elementCreate("td", nil, badge(s.State)), elementCreate("td", nil, s.History),
				elementCreate("td", nil, fmt.Sprint(s.Files)), elementCreate("td", attrs{"class": "hide-narrow"}, fmt.Sprint(s.Bytes)), elementCreate("td", nil, fmt.Sprint(len(s.Runs))))
			target := s.SandboxName
			p.click(row, func() { navigate("#/sandboxes/" + target) })
			childrenAdd(table, row)
		}
		clear(list)
		if len(sandboxes) == 0 {
			childrenAdd(list, elementCreate("p", attrs{"class": "muted"}, "No sandbox yet. A sandbox is a folder an agent runs in, its /spiffs."))
		} else {
			childrenAdd(list, table)
		}
	}
	mainSet(elementCreate("div", attrs{"class": "page"},
		elementCreate("div", attrs{"class": "card"}, elementCreate("h2", nil, "New sandbox"), elementCreate("div", attrs{"class": "row"}, sandboxNameInput, history, scope, create), errorLine),
		elementCreate("div", attrs{"class": "card"}, elementCreate("h2", nil, "Sandboxes"), list)))
	refresh()
}

// sandboxPage shows the files of a sandbox, one file at a time, and its
// runs.
func sandboxPage(p *page, sandboxName string) {
	errorLine := elementCreate("div", attrs{"class": "error"})
	summary := elementCreate("div", attrs{"class": "stats"})
	files := elementCreate("div", attrs{"class": "scroll-x"})
	viewer := elementCreate("div", nil)
	runs := elementCreate("div", attrs{"class": "row"})
	path := elementCreate("input", attrs{"placeholder": "path below /spiffs", "aria-label": "File path"})
	upload := elementCreate("input", attrs{"type": "file", "aria-label": "File to upload"})
	var refresh func()
	put := p.button("Upload", "", "file-put", func() {
		chosen := upload.Get("files")
		if chosen.Length() == 0 {
			return
		}
		file := chosen.Index(0)
		target := elementValueText(path)
		if target == "" {
			target = file.Get("name").String()
		}
		content := awaitBytes(file.Call("arrayBuffer"))
		_, err := client.FileWrite(sandboxName, target, content)
		errorShow(errorLine, err)
		if err == nil {
			statusSet("uploaded " + target)
			refresh()
		}
	})
	remove := p.button("Delete sandbox", "danger", "sandbox-delete", func() {
		if !window.Call("confirm", "Delete sandbox "+sandboxName+"? Its runs stay replayable.").Bool() {
			return
		}
		_, err := client.SandboxDelete(sandboxName, false)
		errorShow(errorLine, err)
		if err == nil {
			navigate("#/sandboxes")
		}
	})
	refresh = func() {
		shown, err := client.SandboxShow(sandboxName)
		errorShow(errorLine, err)
		if err != nil {
			return
		}
		clear(summary)
		childrenAdd(summary,
			elementCreate("div", nil, elementCreate("b", nil, shown.State), "state"),
			elementCreate("div", nil, elementCreate("b", nil, fmt.Sprint(shown.Files)), "files"),
			elementCreate("div", nil, elementCreate("b", nil, bytesText(shown.Bytes)), "in files"),
			elementCreate("div", nil, elementCreate("b", nil, shown.History), fmt.Sprintf("history, %s of %s", bytesText(shown.HistoryBytesUsed), bytesText(shown.HistoryBytes))),
			elementCreate("div", nil, elementCreate("b", attrs{"class": "mono"}, shown.TreeHash[:12]), "tree hash"))
		clear(runs)
		for _, runIdentifier := range shown.Runs {
			target := runIdentifier
			link := elementCreate("a", attrs{"href": "#/runs/" + target, "class": "mono small"}, target)
			childrenAdd(runs, link)
		}
		entries, err := client.FileList(sandboxName, "")
		errorShow(errorLine, err)
		table := elementCreate("table", nil, elementCreate("tr", nil, elementCreate("th", nil, "Path"), elementCreate("th", nil, "Bytes"), elementCreate("th", attrs{"class": "hide-narrow"}, "Hash"), elementCreate("th", nil, "")))
		for _, e := range entries {
			if e.Kind == api.FileKindDirectory {
				continue
			}
			entry := e
			open := elementCreate("tr", attrs{"class": "click", "data-test": "file-row"},
				elementCreate("td", attrs{"class": "mono"}, entry.Path), elementCreate("td", nil, fmt.Sprint(entry.Bytes)),
				elementCreate("td", attrs{"class": "mono small hide-narrow"}, entry.Hash[:12]))
			del := p.button("Delete", "danger", "file-delete", func() {
				_, err := client.FileDelete(sandboxName, entry.Path)
				errorShow(errorLine, err)
				refresh()
			})
			childrenAdd(open, elementCreate("td", nil, del))
			p.click(open, func() {
				content, err := client.FileRead(sandboxName, entry.Path)
				errorShow(errorLine, err)
				clear(viewer)
				childrenAdd(viewer, elementCreate("div", attrs{"class": "card"}, elementCreate("h3", nil, entry.Path), elementCreate("pre", attrs{"class": "diff"}, string(content))))
			})
			childrenAdd(table, open)
		}
		clear(files)
		childrenAdd(files, table)
	}
	mainSet(elementCreate("div", attrs{"class": "page"},
		elementCreate("div", attrs{"class": "row"}, elementCreate("h2", attrs{"class": "grow"}, "Sandbox "+sandboxName), elementCreate("a", attrs{"href": "#/chat"}, elementCreate("button", attrs{"class": "primary"}, "Chat in it")), remove),
		elementCreate("div", attrs{"class": "card"}, summary, elementCreate("h3", nil, "Runs"), runs),
		elementCreate("div", attrs{"class": "card"}, elementCreate("h3", nil, "Files in /spiffs"), files, elementCreate("div", attrs{"class": "row"}, upload, path, put), errorLine),
		viewer))
	refresh()
}

// awaitBytes waits for a promise of an ArrayBuffer and copies it.
func awaitBytes(promise js.Value) []byte {
	done := make(chan []byte, 1)
	var then, fail js.Func
	then = js.FuncOf(func(this js.Value, args []js.Value) any {
		array := js.Global().Get("Uint8Array").New(args[0])
		content := make([]byte, array.Get("length").Int())
		js.CopyBytesToGo(content, array)
		done <- content
		return nil
	})
	fail = js.FuncOf(func(this js.Value, args []js.Value) any {
		done <- nil
		return nil
	})
	promise.Call("then", then, fail)
	content := <-done
	then.Release()
	fail.Release()
	return content
}
