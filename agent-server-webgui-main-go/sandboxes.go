//go:build js && wasm

package main

import (
	"fmt"
	"syscall/js"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// sandboxesPage lists the sandboxes and makes new ones.
func sandboxesPage(p *page) {
	list := h("div", attrs{"class": "scroll-x"})
	errorLine := h("div", attrs{"class": "error"})
	sandboxNameInput := h("input", attrs{"placeholder": "name, a-z 0-9 -", "data-test": "sandbox-name", "aria-label": "Sandbox name"})
	history := h("select", attrs{"data-test": "sandbox-history", "aria-label": "File history"},
		h("option", attrs{"value": "operations"}, "history: every operation"),
		h("option", attrs{"value": "snapshots"}, "history: snapshots per turn"),
		h("option", attrs{"value": "off"}, "history: off"))
	scope := h("select", attrs{"aria-label": "Model cache"},
		h("option", attrs{"value": "shared"}, "cache: shared"),
		h("option", attrs{"value": "private"}, "cache: private"))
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
		table := h("table", nil, h("tr", nil, h("th", nil, "Name"), h("th", nil, "State"), h("th", nil, "History"), h("th", nil, "Files"), h("th", attrs{"class": "hide-narrow"}, "Bytes"), h("th", nil, "Runs")))
		for _, s := range sandboxes {
			row := h("tr", attrs{"class": "click", "data-test": "sandbox-row"},
				h("td", nil, h("b", nil, s.SandboxName)), h("td", nil, badge(s.State)), h("td", nil, s.History),
				h("td", nil, fmt.Sprint(s.Files)), h("td", attrs{"class": "hide-narrow"}, fmt.Sprint(s.Bytes)), h("td", nil, fmt.Sprint(len(s.Runs))))
			target := s.SandboxName
			p.click(row, func() { navigate("#/sandboxes/" + target) })
			childrenAdd(table, row)
		}
		clear(list)
		if len(sandboxes) == 0 {
			childrenAdd(list, h("p", attrs{"class": "muted"}, "No sandbox yet. A sandbox is a folder an agent runs in, its /spiffs."))
		} else {
			childrenAdd(list, table)
		}
	}
	mainSet(h("div", attrs{"class": "page"},
		h("div", attrs{"class": "card"}, h("h2", nil, "New sandbox"), h("div", attrs{"class": "row"}, sandboxNameInput, history, scope, create), errorLine),
		h("div", attrs{"class": "card"}, h("h2", nil, "Sandboxes"), list)))
	refresh()
}

// sandboxPage shows the files of a sandbox, one file at a time, and its
// runs.
func sandboxPage(p *page, sandboxName string) {
	errorLine := h("div", attrs{"class": "error"})
	summary := h("div", attrs{"class": "stats"})
	files := h("div", attrs{"class": "scroll-x"})
	viewer := h("div", nil)
	runs := h("div", attrs{"class": "row"})
	path := h("input", attrs{"placeholder": "path below /spiffs", "aria-label": "File path"})
	upload := h("input", attrs{"type": "file", "aria-label": "File to upload"})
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
			h("div", nil, h("b", nil, shown.State), "state"),
			h("div", nil, h("b", nil, fmt.Sprint(shown.Files)), "files"),
			h("div", nil, h("b", nil, bytesText(shown.Bytes)), "in files"),
			h("div", nil, h("b", nil, shown.History), fmt.Sprintf("history, %s of %s", bytesText(shown.HistoryBytesUsed), bytesText(shown.HistoryBytes))),
			h("div", nil, h("b", attrs{"class": "mono"}, shown.TreeHash[:12]), "tree hash"))
		clear(runs)
		for _, id := range shown.Runs {
			target := id
			link := h("a", attrs{"href": "#/runs/" + target, "class": "mono small"}, target)
			childrenAdd(runs, link)
		}
		entries, err := client.FileList(sandboxName, "")
		errorShow(errorLine, err)
		table := h("table", nil, h("tr", nil, h("th", nil, "Path"), h("th", nil, "Bytes"), h("th", attrs{"class": "hide-narrow"}, "Hash"), h("th", nil, "")))
		for _, e := range entries {
			if e.Kind == api.FileKindDirectory {
				continue
			}
			entry := e
			open := h("tr", attrs{"class": "click", "data-test": "file-row"},
				h("td", attrs{"class": "mono"}, entry.Path), h("td", nil, fmt.Sprint(entry.Bytes)),
				h("td", attrs{"class": "mono small hide-narrow"}, entry.Hash[:12]))
			del := p.button("Delete", "danger", "file-delete", func() {
				_, err := client.FileDelete(sandboxName, entry.Path)
				errorShow(errorLine, err)
				refresh()
			})
			childrenAdd(open, h("td", nil, del))
			p.click(open, func() {
				content, err := client.FileRead(sandboxName, entry.Path)
				errorShow(errorLine, err)
				clear(viewer)
				childrenAdd(viewer, h("div", attrs{"class": "card"}, h("h3", nil, entry.Path), h("pre", attrs{"class": "diff"}, string(content))))
			})
			childrenAdd(table, open)
		}
		clear(files)
		childrenAdd(files, table)
	}
	mainSet(h("div", attrs{"class": "page"},
		h("div", attrs{"class": "row"}, h("h2", attrs{"class": "grow"}, "Sandbox "+sandboxName), h("a", attrs{"href": "#/chat"}, h("button", attrs{"class": "primary"}, "Chat in it")), remove),
		h("div", attrs{"class": "card"}, summary, h("h3", nil, "Runs"), runs),
		h("div", attrs{"class": "card"}, h("h3", nil, "Files in /spiffs"), files, h("div", attrs{"class": "row"}, upload, path, put), errorLine),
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
