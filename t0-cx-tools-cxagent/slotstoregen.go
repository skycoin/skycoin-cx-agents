// Command t0-cx-tools-cxagent writes the generated files of t0-cx-agent-cx. CX has
// no generics, so each managed kind of the agent gets its own Gid type and
// Mgn type from the table below, and the type tags of every Gid are one
// constant group. The Def type of each kind is written by hand. A manager
// gets only the operations the agent calls, each named for its object.
//
//	go run ./t0-cx-tools-cxagent          rewrite the generated files
//	go run ./t0-cx-tools-cxagent -check   exit 1 when a generated file differs
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
)

// The operations a manager can have. Each method name is the type prefix of
// its kind followed by the operation, such as AgentChatTurnGet, so a call
// says which manager it is on.
const (
	operationInitialize = "MgnInitialize"
	operationAllocate   = "Allocate"
	operationGet        = "Get"
	operationRelease    = "Release"
	operationGidCompose = "GidCompose"
	operationCountRead  = "MgnCountRead"
	operationFullRead   = "MgnFullRead"
)

// slotStoreKind is one managed kind of cx-agent: the prefix its Def, Gid and
// Mgn types start with, its type tag, its fixed capacity, its files (the
// Gid noun, the Mgn noun and the Mgn operations) and the operations the
// agent calls. An append-only store never releases, so its slot order is
// allocation order.
type slotStoreKind struct {
	TypePrefix     string
	TypeTag        int
	Capacity       int
	AppendOnly     bool
	GidFile        string
	StoreFile      string
	OperationsFile string
	Operations     []string
}

// Emits reports whether the manager of the kind has the operation.
func (kind slotStoreKind) Emits(operation string) bool {
	for _, emitted := range kind.Operations {
		if emitted == operation {
			return true
		}
	}
	return false
}

// slotStoreKinds holds the type tags of the plan of skycoin-cx-agents #14.
// Tag 0x0B was the workspace file access log, which nothing read.
var slotStoreKinds = []slotStoreKind{
	{"AgentChatUserRequest", 0x01, 64, false, "N00605-agent-chat-user-request-gid.cx", "N00607-agent-chat-user-request-mgn.cx", "N00613-agent-chat-user-request-initialize-allocate-get-release-full-read.cx",
		[]string{operationInitialize, operationAllocate, operationGet, operationRelease, operationFullRead}},
	{"AgentChatTurn", 0x02, 1, false, "N01102-agent-chat-turn-gid.cx", "N01104-agent-chat-turn-mgn.cx", "N01109-agent-chat-turn-initialize-allocate-get-release.cx",
		[]string{operationInitialize, operationAllocate, operationGet, operationRelease}},
	{"AgentLlmConversationEntry", 0x03, 1024, false, "N01012-agent-llm-conversation-entry-gid.cx", "N01014-agent-llm-conversation-entry-mgn.cx", "N01027-agent-llm-conversation-entry-initialize-allocate-get-release-full-read.cx",
		[]string{operationInitialize, operationAllocate, operationGet, operationRelease, operationFullRead}},
	{"AgentBuiltinToolDefinition", 0x04, 8, true, "N00911-agent-builtin-tool-definition-gid.cx", "N00913-agent-builtin-tool-definition-mgn.cx", "N00915-agent-builtin-tool-definition-initialize-allocate-get-gid-compose-count-read.cx",
		[]string{operationInitialize, operationAllocate, operationGet, operationGidCompose, operationCountRead}},
	{"AgentBuiltinToolCall", 0x05, 2048, false, "N00908-agent-builtin-tool-call-gid.cx", "N00910-agent-builtin-tool-call-mgn.cx", "N00914-agent-builtin-tool-call-initialize-allocate-get-release-count-read-full-read.cx",
		[]string{operationInitialize, operationAllocate, operationGet, operationRelease, operationCountRead, operationFullRead}},
	{"AgentLlmRequest", 0x06, 1, false, "N01023-agent-llm-request-gid.cx", "N01025-agent-llm-request-mgn.cx", "N01030-agent-llm-request-initialize-allocate-get-release.cx",
		[]string{operationInitialize, operationAllocate, operationGet, operationRelease}},
	{"AgentLlmReply", 0x07, 1, false, "N01019-agent-llm-reply-gid.cx", "N01022-agent-llm-reply-mgn.cx", "N01029-agent-llm-reply-initialize-allocate-get-release.cx",
		[]string{operationInitialize, operationAllocate, operationGet, operationRelease}},
	{"AgentLlmHttpCallTiming", 0x08, 1024, true, "N01016-agent-llm-http-call-timing-gid.cx", "N01018-agent-llm-http-call-timing-mgn.cx", "N01028-agent-llm-http-call-timing-initialize-allocate-get-gid-compose-count-read-full-read.cx",
		[]string{operationInitialize, operationAllocate, operationGet, operationGidCompose, operationCountRead, operationFullRead}},
	{"AgentHostCallRecordingLine", 0x09, 4096, true, "N00306-agent-host-call-recording-line-gid.cx", "N00308-agent-host-call-recording-line-mgn.cx", "N00311-agent-host-call-recording-line-initialize-allocate-get-gid-compose-count-read-full-read.cx",
		[]string{operationInitialize, operationAllocate, operationGet, operationGidCompose, operationCountRead, operationFullRead}},
	{"AgentClockOverride", 0x0A, 256, true, "N00802-agent-clock-override-gid.cx", "N00804-agent-clock-override-mgn.cx", "N00805-agent-clock-override-initialize-allocate-get-gid-compose-count-read-full-read.cx",
		[]string{operationInitialize, operationAllocate, operationGet, operationGidCompose, operationCountRead, operationFullRead}},
	{"AgentChatReply", 0x0C, 64, false, "N00609-agent-chat-reply-gid.cx", "N00611-agent-chat-reply-mgn.cx", "N00614-agent-chat-reply-initialize-allocate-get-release-full-read.cx",
		[]string{operationInitialize, operationAllocate, operationGet, operationRelease, operationFullRead}},
	{"AgentChatTurnFailureEvent", 0x0D, 256, true, "N01106-agent-chat-turn-failure-event-gid.cx", "N01108-agent-chat-turn-failure-event-mgn.cx", "N01110-agent-chat-turn-failure-event-initialize-allocate-get-full-read.cx",
		[]string{operationInitialize, operationAllocate, operationGet, operationFullRead}},
}

const typeTagFile = "N00202-agent-gid-type-tags.cx"

const generatedNote = "// Generated by go run ./t0-cx-tools-cxagent from its table. Do not edit."

var typeTagTemplate = template.Must(template.New("tags").Parse(`package main

` + generatedNote + `

// The type tag of each Gid kind, bits 56 to 63 of the Gid. Agent Gids
// never leave the program, so the tags are local to cx-agent.
const (
{{- range .}}
	{{.TypePrefix}}GidTypeTag = {{printf "%d" .TypeTag}}L
{{- end}}
)
`))

var gidTemplate = template.Must(template.New("gid").Parse(`package main

` + generatedNote + `

// {{.TypePrefix}}Gid names one {{.TypePrefix}}Def
// in its {{.TypePrefix}}Mgn: the type tag in bits 56 to 63, the generation in
// bits 32 to 55 and the slot in bits 0 to 31. The zero Gid names nothing.
type {{.TypePrefix}}Gid struct {
	{{.TypePrefix}}GidI64 i64
}
`))

// fixedSlotCheck is the start of Get and Release of a fixed manager, written
// into both so neither adds a call level. Every method of a manager reads
// and writes the Gid bits in place and stops the run with run.Abort, so a
// manager call is always a leaf of t0-cx-agent-cx.
const fixedSlotCheck = `{{define "fixedSlotCheck"}}	var slot i32 = i64.i32(gid.{{.TypePrefix}}GidI64 & AgentGidIndexMask)
	var valid bool = (gid.{{.TypePrefix}}GidI64 >> AgentGidTypeTagShift) == {{.TypePrefix}}GidTypeTag && slot >= 0 && slot < {{.Capacity}}
	if valid {
		valid = mgn.live[slot] && i64.i32((gid.{{.TypePrefix}}GidI64 >> AgentGidGenerationShift) & AgentGidGenerationMask) == mgn.generations[slot]
	}
	if !valid {
		run.Abort(&mgn.runState, "stale {{.TypePrefix}}Gid")
	}{{end}}`

// mgnNounTemplate writes the Mgn type alone. Under the rule of the lead
// developer (skycoin-cx-agents #27), a noun file declares its type and no
// function.
var mgnNounTemplate = template.Must(template.New("mgn").Parse(`package main

import "run"

` + generatedNote + `

{{if .AppendOnly -}}
// {{.TypePrefix}}Mgn holds every {{.TypePrefix}}Def
// of a run, the only place one is allocated. It is append-only: nothing is
// released, so the slot order is the order of allocation. runState is the
// State of the run module its operations stop the run with. Its operations
// are in the file after the nouns.
type {{.TypePrefix}}Mgn struct {
	objects [{{.Capacity}}]{{.TypePrefix}}Def
	count i32
	runState run.State
}
{{- else -}}
// {{.TypePrefix}}Mgn holds the live {{.TypePrefix}}Def
// objects, the only place one is allocated and released. A released slot
// goes back on the free list and its generation moves on, so a Gid kept
// past its Release is caught. runState is the State of the run module its
// operations stop the run with. Its operations are in the file after the
// nouns.
type {{.TypePrefix}}Mgn struct {
	objects [{{.Capacity}}]{{.TypePrefix}}Def
	generations [{{.Capacity}}]i32
	live [{{.Capacity}}]bool
	freeSlots [{{.Capacity}}]i32
	freeCount i32
	runState run.State
}
{{- end}}
`))

// mgnOperationsTemplate writes the object operations of one Mgn, its
// methods, in a file of their own. Only the operations of the kind's list
// are written.
var mgnOperationsTemplate = template.Must(template.Must(template.New("operations").Parse(fixedSlotCheck)).Parse(`package main

import "run"

` + generatedNote + `
{{if .AppendOnly}}
// {{.TypePrefix}}MgnInitialize empties the manager and keeps runState to
// stop the run with.
func (mgn *{{.TypePrefix}}Mgn) {{.TypePrefix}}MgnInitialize(runState run.State) {
	mgn.count = 0
	mgn.runState = runState
}

// {{.TypePrefix}}Allocate takes the next slot, zeroed, and returns its Gid.
{{- if .Emits "MgnFullRead"}} A caller with
// its own message for a full manager checks {{.TypePrefix}}MgnFullRead first.{{end}}
func (mgn *{{.TypePrefix}}Mgn) {{.TypePrefix}}Allocate() (gid {{.TypePrefix}}Gid) {
	if mgn.count >= {{.Capacity}} {
		run.Abort(&mgn.runState, "{{.TypePrefix}}Mgn is full")
	}
	var slot i32 = mgn.count
	var empty {{.TypePrefix}}Def
	mgn.objects[slot] = empty
	mgn.count = slot + 1
	gid.{{.TypePrefix}}GidI64 = ({{.TypePrefix}}GidTypeTag << AgentGidTypeTagShift) | (i32.i64(AgentGidGenerationFirst) << AgentGidGenerationShift) | i32.i64(slot)
}

// {{.TypePrefix}}Get returns the object gid names, and stops the run on a
// Gid of another kind or of a slot not allocated. The pointer is borrowed:
// keep it in a local only.
func (mgn *{{.TypePrefix}}Mgn) {{.TypePrefix}}Get(gid {{.TypePrefix}}Gid) (object *{{.TypePrefix}}Def) {
	var slot i32 = i64.i32(gid.{{.TypePrefix}}GidI64 & AgentGidIndexMask)
	if (gid.{{.TypePrefix}}GidI64 >> AgentGidTypeTagShift) != {{.TypePrefix}}GidTypeTag || i64.i32((gid.{{.TypePrefix}}GidI64 >> AgentGidGenerationShift) & AgentGidGenerationMask) != AgentGidGenerationFirst || slot < 0 || slot >= mgn.count {
		run.Abort(&mgn.runState, "stale {{.TypePrefix}}Gid")
	}
	object = &mgn.objects[slot]
}
{{- if .Emits "GidCompose"}}

// {{.TypePrefix}}GidCompose returns the Gid of the object allocated
// slot-th.
func (mgn *{{.TypePrefix}}Mgn) {{.TypePrefix}}GidCompose(slot i32) (gid {{.TypePrefix}}Gid) {
	if slot < 0 || slot >= mgn.count {
		run.Abort(&mgn.runState, "{{.TypePrefix}}Mgn has no such slot")
	}
	gid.{{.TypePrefix}}GidI64 = ({{.TypePrefix}}GidTypeTag << AgentGidTypeTagShift) | (i32.i64(AgentGidGenerationFirst) << AgentGidGenerationShift) | i32.i64(slot)
}
{{- end}}
{{- if .Emits "MgnCountRead"}}

// {{.TypePrefix}}MgnCountRead is the number of objects allocated.
func (mgn *{{.TypePrefix}}Mgn) {{.TypePrefix}}MgnCountRead() (count i32) {
	count = mgn.count
}
{{- end}}
{{- if .Emits "MgnFullRead"}}

// {{.TypePrefix}}MgnFullRead reports that {{.TypePrefix}}Allocate has no
// slot left.
func (mgn *{{.TypePrefix}}Mgn) {{.TypePrefix}}MgnFullRead() (full bool) {
	full = mgn.count >= {{.Capacity}}
}
{{- end}}
{{else}}
// {{.TypePrefix}}MgnInitialize empties the manager and keeps runState to
// stop the run with. Slot 0 is the first one {{.TypePrefix}}Allocate takes.
func (mgn *{{.TypePrefix}}Mgn) {{.TypePrefix}}MgnInitialize(runState run.State) {
	for slot := 0; slot < {{.Capacity}}; slot++ {
		mgn.generations[slot] = AgentGidGenerationFirst
		mgn.live[slot] = false
		mgn.freeSlots[slot] = {{.Capacity}} - 1 - slot
	}
	mgn.freeCount = {{.Capacity}}
	mgn.runState = runState
}

// {{.TypePrefix}}Allocate takes a free slot, zeroed, and returns its Gid.
{{- if .Emits "MgnFullRead"}} A caller with
// its own message for a full manager checks {{.TypePrefix}}MgnFullRead first.{{end}}
func (mgn *{{.TypePrefix}}Mgn) {{.TypePrefix}}Allocate() (gid {{.TypePrefix}}Gid) {
	if mgn.freeCount <= 0 {
		run.Abort(&mgn.runState, "{{.TypePrefix}}Mgn is full")
	}
	mgn.freeCount = mgn.freeCount - 1
	var slot i32 = mgn.freeSlots[mgn.freeCount]
	var empty {{.TypePrefix}}Def
	mgn.objects[slot] = empty
	mgn.live[slot] = true
	gid.{{.TypePrefix}}GidI64 = ({{.TypePrefix}}GidTypeTag << AgentGidTypeTagShift) | (i32.i64(mgn.generations[slot]) << AgentGidGenerationShift) | i32.i64(slot)
}

// {{.TypePrefix}}Get returns the object gid names, and stops the run on a
// Gid of another kind or of a released object. The pointer is borrowed:
// keep it in a local only, never across a {{.TypePrefix}}Release of gid.
func (mgn *{{.TypePrefix}}Mgn) {{.TypePrefix}}Get(gid {{.TypePrefix}}Gid) (object *{{.TypePrefix}}Def) {
{{template "fixedSlotCheck" .}}
	object = &mgn.objects[slot]
}

// {{.TypePrefix}}Release frees the object gid names, and stops the run as
// {{.TypePrefix}}Get does.
func (mgn *{{.TypePrefix}}Mgn) {{.TypePrefix}}Release(gid {{.TypePrefix}}Gid) {
{{template "fixedSlotCheck" .}}
	mgn.live[slot] = false
	if mgn.generations[slot] >= AgentGidGenerationLast {
		mgn.generations[slot] = AgentGidGenerationFirst
	} else {
		mgn.generations[slot] = mgn.generations[slot] + 1
	}
	mgn.freeSlots[mgn.freeCount] = slot
	mgn.freeCount = mgn.freeCount + 1
}
{{- if .Emits "MgnCountRead"}}

// {{.TypePrefix}}MgnCountRead is the number of live objects.
func (mgn *{{.TypePrefix}}Mgn) {{.TypePrefix}}MgnCountRead() (count i32) {
	count = {{.Capacity}} - mgn.freeCount
}
{{- end}}
{{- if .Emits "MgnFullRead"}}

// {{.TypePrefix}}MgnFullRead reports that {{.TypePrefix}}Allocate has no
// slot left.
func (mgn *{{.TypePrefix}}Mgn) {{.TypePrefix}}MgnFullRead() (full bool) {
	full = mgn.freeCount <= 0
}
{{- end}}
{{end -}}
`))

// slotStoreKindCheck reports an operation the templates cannot write for
// the kind: every manager is initialized, allocates and gets, only a fixed
// manager releases and only an append-only one composes the Gid of a slot.
func slotStoreKindCheck(kind slotStoreKind) error {
	for _, required := range []string{operationInitialize, operationAllocate, operationGet} {
		if !kind.Emits(required) {
			return fmt.Errorf("%s: every manager has %s", kind.TypePrefix, required)
		}
	}
	if kind.AppendOnly && kind.Emits(operationRelease) {
		return fmt.Errorf("%s: an append-only manager has no %s", kind.TypePrefix, operationRelease)
	}
	if !kind.AppendOnly && kind.Emits(operationGidCompose) {
		return fmt.Errorf("%s: a fixed manager has no %s", kind.TypePrefix, operationGidCompose)
	}
	return nil
}

// generatedFilesFormat returns the content of every generated file by name.
func generatedFilesFormat() (map[string][]byte, error) {
	files := map[string][]byte{}
	var tags bytes.Buffer
	if err := typeTagTemplate.Execute(&tags, slotStoreKinds); err != nil {
		return nil, err
	}
	files[typeTagFile] = tags.Bytes()
	for _, kind := range slotStoreKinds {
		if err := slotStoreKindCheck(kind); err != nil {
			return nil, err
		}
		var gid, store, operations bytes.Buffer
		if err := gidTemplate.Execute(&gid, kind); err != nil {
			return nil, err
		}
		if err := mgnNounTemplate.Execute(&store, kind); err != nil {
			return nil, err
		}
		if err := mgnOperationsTemplate.Execute(&operations, kind); err != nil {
			return nil, err
		}
		files[kind.GidFile] = gid.Bytes()
		files[kind.StoreFile] = store.Bytes()
		files[kind.OperationsFile] = operations.Bytes()
	}
	return files, nil
}

// generatedFilesStale returns the generated files of dir that differ from
// the table.
func generatedFilesStale(dir string) ([]string, error) {
	files, err := generatedFilesFormat()
	if err != nil {
		return nil, err
	}
	var stale []string
	for fileName, content := range files {
		current, err := os.ReadFile(filepath.Join(dir, fileName))
		if err != nil || !bytes.Equal(current, content) {
			stale = append(stale, fileName)
		}
	}
	sort.Strings(stale)
	return stale, nil
}

func main() {
	check := flag.Bool("check", false, "exit 1 when a generated file differs, and write nothing")
	dir := flag.String("dir", "t0-cx-agent-cx", "the cx-agent folder")
	flag.Parse()
	if *check {
		stale, err := generatedFilesStale(*dir)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		if len(stale) > 0 {
			fmt.Println("stale generated files, run go run ./t0-cx-tools-cxagent:", strings.Join(stale, " "))
			os.Exit(1)
		}
		return
	}
	files, err := generatedFilesFormat()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	for fileName, content := range files {
		if err := os.WriteFile(filepath.Join(*dir, fileName), content, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
}
