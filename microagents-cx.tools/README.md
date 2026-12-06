# Micro agents in CX with deterministic replay

The stretch goal of the Android emulator rig spec (section 9, R13 to R16):
three micro agents ported to CX file by file, every input of each port
behind a host call that can record and replay, a memoizing model backend, and
tests that compare the port with the reference.

| Agent | C and header lines | C lines the harness compiles | Port files (CX lines) | Tests passing | License |
|---|---|---|---|---|---|
| [manjunathshiva/femtoclaw](../t0-femtoclaw-cx.tools/README.md) | 8765 | 2629 | 104 (3052) | 66 of 66 | MIT |
| [memovai/mimiclaw](../t0-mimiclaw-cx.tools/README.md) | 9466 | 2393 | 105 (3087) | 54 of 54 | MIT |
| [tnm/zclaw](../t0-zclaw-cx.tools/README.md) | 10531 | 4240 | 116 (3172) | 173 of 173 | MIT |

The first column counts the `.c` and `.h` files under upstream `main/`. The
second counts the upstream `.c` files the host harness builds, which is the
core each port covers; the agent READMEs list what is left out.

## Layout

Every folder sits at the repository root and holds only files. A folder is
named after what it holds and its language, `NAME-LANGUAGE`, with `.test`
for its tests and `.tools` for what builds and runs them.

```
femtoclaw-c/            upstream files with the date patch, folders in the name: n0008-main-agent-agent_loop.c
t0-femtoclaw-cx/        the CX port, N00101-agent-gid-bit-values.cx to N02501-agent-main.cx, by system
t0-femtoclaw-cx.test/   the tests as flat files, and tests.table
t0-femtoclaw-cx.tools/  host harness, ESP-IDF shims, build-reference.sh, README
mimiclaw-c/ ...         the same for mimiclaw and for zclaw
codingbench-cx/         the coding benchmark tasks
codingbench-cx.test/    the scripted stub runs of the benchmark, which the tests replay
codingbench-cx.results/ the live model runs, kept out of the Go module download by its own go.mod
microagents-cx.test/    providers.table, the model provider and memoizing tests
microagents-cx.tools/   run-tests.sh, run-tests.cx, cx-wasm.sh and the Go tools
```

A file of a test is named `TEST.PART`: `before-after.tape.txt`,
`before-after.inbound.txt`, `before-after.expected-output.txt`,
`before-after.store.bolt`, and one `TEST.spiffs+DIR+FILE` per fixture file,
where each `+` stands for a `/` below `spiffs/`, so
`before-after.spiffs+config+SOUL.md` is `spiffs/config/SOUL.md`. The runner
rebuilds the folders in a run directory below `build/microagents/` with
the directory functions of the cx file library. An upstream file name has a `-` for each `/` instead,
since its names have none of their own, and `build-reference.sh` rebuilds
the upstream tree below `build/microagents/` before it compiles.

The Go tools, `backendstore`, `testgen`, `portlayout` and `codingbench`,
are one program in `microagents-cx.tools`, which runs the tool it
is named after or the one its first argument names. `run-tests.sh` builds it
once and copies it to each name. The folder is its own Go module, so its
bbolt dependency stays out of the app's vendor tree.

## Host calls (R14)

Every file read, write and append, directory listing, model request, clock
read and inbound message of a port goes through a host call in the port chosen
at start with `++host-calls=live|record|replay`. Live does the operation. Record
does it and appends a record to the tape. Replay takes the result from the next tape
record and stops with exit code 3 when the port asks for something else: a
different kind of operation, another file, or a model request that is not
byte for byte the recorded one. A file write or append in replay is
checked against the tape instead of written. With `++replay-file-writes=1` a replay also
applies them, which rebuilds the files a recording left, for the coding
benchmark. The ports use no random numbers. Each agent README lists the
records its port adds.

The tape is text, one record per line, fields separated by tabs, with `\n`,
`\t`, `\r` and `\\` escaped:

```
inbound	telegram	1001	What time is it?
file-read	/spiffs/config/SOUL.md	found	You are calm and brief.\n
clock	1795399339
net-request	http://127.0.0.1:18080/v1/messages	{"model":"claude-opus-4-5",...}
net-reply	200	{"id":"msg_stub_...",...}
file-append	/spiffs/sessions/tg_1001.jsonl	{"role":"user",...}\n
file-write	/spiffs/todo.md	- buy milk\n	ok
dir-list	/spiffs	ok	config/SOUL.md\nnotes.md\n
inbound-end
```

## JSON layer

The three ports hold one JSON layer, in the `t0-text` module folder that
each `AGENT-cx/` folder holds as an identical copy, beside the `t0-date`
module. The go test `TestFunctionalModulesAreShared` fails when the copies
differ. As in C, a port parses each JSON text once into a tree of nodes,
the kind, member name, string, number and the first child and next sibling
of a cJSON item, and reads its fields from the tree.

The parser takes and rejects what cJSON 1.7.19 `cJSON_Parse` does, and the
printer prints what `cJSON_PrintUnformatted` does, numbers included
(`%1.15g`, or `%1.17g` when 15 digits do not read back, from the exact
digits of the double). A fuzz run of 3000 texts against libcjson gave the
same output for every one. Every model reply, session line and tool input
goes through it. The writer escapes what cJSON escapes.

The tree parser is not slower than the string scanner it replaced. Parsing
the five largest model replies of the femtoclaw and zclaw tapes 100 times
and reading their fields, the median of 7 runs on the old loop took 4.9 ms
a reply for femtoclaw (6.2 before) and 5.2 ms for zclaw (6.3), and the
median of 5 runs on cx.wasm 24.0 ms (28.9) and 25.7 ms (33.6), the start
of cx taken off. mimiclaw has the femtoclaw reply code.

Nothing is passed over in silence. Where C ignores a problem, the port
answers with the same bytes and adds a line to `port-report.txt` in its
working folder, since cx cannot write to stderr. A test fails when that
file differs from `TEST.expected-report.txt`, which recording writes. The
reports are a reply cJSON rejects, a member the agent asked for that is
missing or of another kind, a session line C skips, and every place where
cJSON or C goes past RFC 8259:

| Where | RFC 8259 says | cJSON and C do |
|---|---|---|
| a byte order mark before the reply | not allowed (8.1) | skip it |
| text after the value | not allowed (2) | ignore it |
| bytes 1 to 31 other than tab, LF and CR between tokens | not white space (2) | skip them |
| a raw byte below 32 in a string | needs an escape (7) | keep it |
| bytes that are not UTF-8 in a string | not allowed (8.1) | keep them |
| `\u` with a bad hex digit | not allowed (7) | read it as `\u0000` |
| `\u0000` | a valid character | cut the string there, as a C string ends |
| `01`, `1.`, `-.5`, `1.e5` | not numbers (6) | read them with strtod |
| a number past the double range | allowed, limits are the implementation's (6) | keep infinity, valueint INT_MAX, print `null` |
| a member name twice, or twice ignoring case | names should be unique (4) | find the first, ignoring case |
| bytes that are not UTF-8 in a string the agent writes | not allowed (8.1) | copy them into the request |

The last row is output: femtoclaw and mimiclaw copy a file that is not
UTF-8 into the next request, and zclaw cuts a reply text to its 1023 byte
buffer inside a character. The port writes the same bytes and reports it.
`TestFunctionalTapeJSONIsStrict` checks every model request, reply and session line
of every committed tape with a strict RFC 8259 checker written apart from
cJSON. It lets a reply fail only where a `[[raw ...]]` directive sent it,
and a request hold bytes that are not UTF-8 only where the port reported
that C copied them.

C crashes on a content block whose `type` is not a string (femtoclaw and
mimiclaw call `strcmp` on its NULL valuestring), so no test sends one.

`json-bench.sh` measures the JSON layer and the hot path string sites of
zclaw on one recorded test, in old loop steps (cx built with
`-tags cxopcount`) and wall time: printing the recorded requests, parsing
the recorded replies, quoting the system prompts, the command scans and the
rate limit store. The three claws encode and decode once in their tick
systems, so the tool dispatch and tool input sites the bench measured
before are gone:

```
CX=cx CX_OPCOUNT=cx-opcount sh microagents-cx.tools/json-bench.sh zclaw pair-create_tool-then-get_health
```

The results and the JSON and string audit of each agent are in
`t0-femtoclaw-cx.tools/femtoclaw-report.txt`, `t0-mimiclaw-cx.tools/mimiclaw-report.txt`
and `t0-zclaw-cx.tools/zclaw-report.txt`.

## Memoizing backend (R15)

`backendstore serve -store F -mode record|replay` serves the model API over
HTTP. The key is the hex SHA-256 of the provider, the model and the exact
request body, and the value is
the exact response body, with its status, in a bbolt file. Record forwards a
miss to `-upstream` and stores the reply whatever its status, so a replay
fails where the recording failed. Replay answers a miss with 502,
logs it, and exits non-zero when stopped. `backendstore stub` is a
deterministic stand in for the model whose reply depends only on the request
bytes. It asks for `get_current_time` when the message mentions the time and
for `read_file` when it names a `/spiffs/` path. A test can also steer it:
`[[tool NAME JSON]]` in the last message makes it call that tool, and
`[[status N]]` makes it answer with HTTP status N and an error body.
`[[raw N BODY]]` makes it answer with status N and BODY as it is, up to the
last `]]`, so a test can send a reply that is not valid JSON or that holds
escapes and numbers the stub would never print. `[[head ok DATE]]` and
`[[head error]]` choose what the HEAD request of the mimiclaw clock gets:
the stub writes the answer to `head-reply.txt` in the run folder, and
`backendstore head` prints that file instead of sending the request when
it exists. `[[then]]` splits the
directives into steps: the stub answers the message with the tools of the
first step, the tool results with the tools of the next step, and so on,
and `{{result N}}` in a step becomes result N of the step before it, so a
later call can depend on an earlier one.

`backendstore post` is the HTTP client that the CX ports and the C
harnesses use, since the CX tcp package cannot read or write a connection,
and `backendstore head` prints the Date header of a HEAD request for the
mimiclaw clock. `backendstore listdir` lists the files below a folder as
the flat SPIFFS namespace, for the `dir-list` host call and the harness, and
`backendstore import` fills a store from the model records of a tape.

## Trace of a run

A trace shows what one run of an agent did: its model calls, the tool
calls in them, its file commands with the diff of each write, and its
osproc runs. It is NDJSON, one event per line, and is made on the host,
so no JSON passes through a CX program. `agenttrace-go` holds the format,
the writer, the readers and the line diff.

- `backendstore serve -trace FILE` and `backendstore stub -trace FILE`
  write an `llm` event per request and a `tool` event per `tool_use`
  block of a reply, with the result the next request carries.
- `cx --trace=FILE` (skycoin-cx #725, not yet in the cx that go.mod
  pins) writes the file commands and osproc runs in a text form.
- `backendstore trace -o run.ndjson model.ndjson cx-trace.txt` joins them
  by time into one NDJSON trace. It also reads a tape, see
  `agenttrace.TapeEventsRead`.

Every event has `seq`, `kind` (`run`, `llm`, `tool`, `file` or `proc`),
`source` and, when the source has a clock, `start_ns` and `duration_ns`.
`llm` adds `url`, `model`, `status`, `tokens_in`, `tokens_out`, `request`
and `reply`. `tool` adds `tool`, `tool_id`, `input`, `result` and
`failed`. `file` adds `op` (`read`, `write`, `append`, `open`, `close`,
`delete`, `list`, `mkdir`, `rmdir`, `seek`, `sync`, `cwd`), `path`,
`bytes`, `code`, `before_found` and `delta`, a unified line diff. `proc`
adds `command`, `dir`, `run_error`, `exit_code`, `output` and `stderr`.
`run` adds `agent`, `mode`, `task` and `output`.

## Model providers and memoizing

The ports always send Anthropic Messages requests and read Anthropic
replies. `serve` chooses the provider a live request goes to, and the ports
do not change with it.

| `serve` flag | Does |
| --- | --- |
| `-provider anthropic` | the default, forwards the request as it is with `x-api-key` and `anthropic-version` |
| `-provider openai` | translates the request to OpenAI chat completions and the reply back, with `Authorization: Bearer`. Ollama, llama.cpp and other local servers speak this API |
| `-provider openrouter` | OpenRouter, the OpenAI format at `https://openrouter.ai/api/v1/chat/completions`, with the key from `OPENROUTER_API_KEY` unless `-api-key-env` names another variable |
| `-upstream URL` | the provider's endpoint, for example `https://api.anthropic.com/v1/messages`, `https://api.openai.com/v1/chat/completions` or `http://127.0.0.1:11434/v1/chat/completions` for Ollama |
| `-model M` | sends every request to model M instead of the one the port names |
| `-api-key-env NAME` | the variable that holds the key, `ANTHROPIC_API_KEY` by default, `""` for a local server with none |
| `-memo=false` | turns the store off: every request goes to the provider and nothing is kept. It takes no `-store` and no `-mode` |
| `-cache=false` | stops marking the system prompt of a request forwarded to the anthropic provider for prompt caching, which is on by default. The store and the tape keep the unmarked request either way |
| `-token-file F` | requires the token in F as the key of every request, as `Authorization: Bearer` or `x-api-key`, and `backendstore stop -token-file F` to stop it. serve has no other authentication: on loopback without a token, any local program can spend the provider key. A `-listen` address that is not loopback is refused without a token |

In the translation the system prompt becomes the first message, a
`tool_use` block a tool call, a `tool_result` block a message of role
`tool`, the tools their function form, and the finish reason and usage
their Anthropic names. An error reply keeps its status.

The store key includes the provider and the model, so the replies of two
providers or two models never answer each other. A store recorded with
`-provider openai` is answered only by `serve -provider openai`, and
`import -provider` and `-model` fill a store under the same key as the
recording. The port's tape records the replies whatever the store does,
so a run with `-memo=false` still replays.

`backendstore stub -format openai` is the stub in the OpenAI format, the
fake provider of the tests. `codingbench` takes `-provider`, `-model` and
`-memo` and passes them to `serve`, and with `-scripted` its stub speaks
the chosen format. Recording a test takes `++provider` and `++model-name`.

| Test | What passes |
|---|---|
| `backendstore` unit tests | each translation, an Anthropic request through OpenAI and back unchanged, record and replay through the stub of each format, distinct keys per provider and model, and `-memo=false` forwarding every request with `-model` |
| `providers/openai-stub-memo-on` | femtoclaw and zclaw recorded through the OpenAI stub replay twice to the recorded bytes, their tapes have the record kinds of the Anthropic tapes in the same order, and the reference agents get every request answered by the OpenAI store |
| `providers/anthropic-stub-memo-off`, `providers/openai-stub-memo-off` | the same recordings with the store off replay the same way and leave no store |

The providers tests are the lines of
[`microagents-cx.test/providers.table`](../microagents-cx.test/providers.table).

The switches are on the desktop commands only. The Android app and the
browser playground replay tapes and never call a model, so they have no
provider or store to choose. A live model on those platforms is open as a
decision.

## Running the tests

`make test` runs the old loop suite on the cx that go.mod pins, and
`make test-wasm` runs it on cx.wasm under Node:

```
make test
make test-wasm
```

which runs `microagents-cx.tools/run-tests.sh`.

`CX=/path/to/cx` uses a built cx, `SKYCOIN_CX_DIR=/path/to/skycoin-cx`
builds one from a checkout, and with neither the script builds the version
go.mod pins. The C
harnesses need a C compiler and libcjson. `TESTS=zclaw/pair-` runs the
tests whose name starts with it.

`run-tests.sh` builds cx and the Go tools into `build/microagents/` and
then runs the test runner, a CX program in three files:

```
cx --enable=file,osproc microagents-cx.tools/run-tests.cx microagents-cx.tools/run-tests-files.cx microagents-cx.tools/run-tests-commands.cx
```

It runs from the repository root, since cx confines file access to the
working directory. It reads no environment variable, since that would make
a run depend on its host. `run-tests.sh` passes `CX`, `CC` and `TESTS` as
`++cx`, `++cc` and `++tests`, and `++cx-wasm=1` when `CX_WASM` is set. It
builds the C references with `AGENT-cx.tools/build-reference.sh`, giving it
`CC`. It finds the tests with `os.DirectoryList`, empties and
fills the run folder with `os.DirectoryRemove`, `os.DirectoryCreate` and
file copies, runs each command with `osproc.RunOutputSplit`, which keeps its
stdout and stderr apart, and starts the backendstore stub and serve beside
it with `osproc.RunStart`, waits for them to listen, and stops them with
`osproc.RunWait`, which gives their exit code and stderr. A serve that cannot
take 127.0.0.1:18080, as when another run records, fails with "port
127.0.0.1:18080 is in use (another test run?)" and its stderr. It compares
the outputs and prints a PASS, FAIL or SKIP line per test. The runner is in
three files because cx grows its object managers only between source files,
and one file of this size outgrew them.

Shell remains in these places:

| Where | Why it is not CX |
|---|---|
| `run-tests.sh` | it builds cx, which has to exist before a CX program runs |
| `AGENT-cx.tools/build-reference.sh` | it unflattens the upstream tree and compiles it with `CC` and `pkg-config`; the runner starts it |
| `cx-wasm.sh` | it starts Node with an emptied environment, as js/wasm limits the arguments and the environment together to 12 KB, and a CX program cannot set the environment of a command |

The Go tools stay where the work is a server or Go is plainer:
`backendstore` (the model stub, the memoizing store and its HTTP client),
`testgen`, `portlayout` and `codingbench`.

`CX=microagents-cx.tools/cx-wasm.sh CX_WASM=/path/to/cx.wasm` runs every
test on cx built for js/wasm, under Node with the Go toolchain's
`wasm_exec_node.js`. The runner itself then runs on the native cx in
`build/microagents/cx`, since js/wasm cannot start a process. The tests pass
cx the port folder rather than its files, since js/wasm limits the
arguments and the environment together to 12 KB. cx-wasm.sh passes
`--file-system=os`, since cx.wasm defaults to an empty ram disk and the
ports read their tapes and write their reports in the run folder. The three
providers tests are skipped there: they record, and a recording port runs
`backendstore` with `osproc.Run`, which js/wasm cannot do.

The ports do not run on the vm. `cx --executor=vm` stops with "opcode
outside subset len in joinStrings", since the vm does not lower slices, so
the default `--executor=auto` runs them on the old loop.

On 2026-11-29 with skycoin-cx main c673902f, run by `run-tests.cx` in this
layout, every agent passed on the old loop (the default executor) and on
cx.wasm, with the reference C cores giving the same output and the same
model requests in every test:

| Agent | Tests | Old loop | cx.wasm under Node | vm |
|---|---|---|---|---|
| femtoclaw | 66 | 66 | 66 | does not lower |
| mimiclaw | 54 | 54 | 54 | does not lower |
| zclaw | 173 | 173 | 173 | does not lower |

go-test, the three generated-tests checks, the three providers tests, the
93 codingbench/scripted-stub tests, the 4 tests of the two haiku smoke
runs, the 100 tests of the two full model runs and the 93 tests of
haiku-5-5-oneshot passed on the old loop. On cx.wasm the providers tests are skipped
and the rest passed.

| Test | What passes |
|---|---|
| file-layout | R13: every file of an agent folder, n0001-name.cx numbered in byte order, holds one function, one type with its methods, or one constant group, uses only names from files that sort before it, and has its line in FILES.txt |
| replay-determinism | two replays of the port from the tape print byte identical output, equal to the recorded output |
| before-after | the reference core, fed the inbound messages and clock reads of the tape (and for zclaw the uptimes), prints the same bytes as the port, and every one of its model requests is found in the store the port recorded |
| replay-detects-divergence | a tape with one byte changed (SOUL.md for femtoclaw and mimiclaw, an inbound message for zclaw) stops the replay at the first model request it changes |
| store-detects-divergence | the reference with one byte of its input changed (USER.md, or an inbound message for zclaw) gets replay misses from the store |
| tool-*, pair-*, chain-* | generated from `tests.table`: before-after and replay-determinism in one, see below |
| go-test | the unit tests of backendstore and codingbench, and testgen and codingbench build |
| generated-tests | every generated test matches its table and is recorded |
| codingbench/scripted-stub/AGENT/TASK | one per agent and task: the replay of the tape rebuilds files the checks accept, as recorded, the reference agent leaves files judged the same, and the starting files fail the checks |

The old loop run of 2026-11-29, with the 278 generated tests summed per
kind and the providers tests left out:

```
PASS go-test: unit tests of backendstore, and testgen and codingbench build
PASS femtoclaw/generated-tests: femtoclaw: 61 generated tests match tests.table
PASS mimiclaw/generated-tests: mimiclaw: 49 generated tests match tests.table
PASS zclaw/generated-tests: zclaw: 168 generated tests match tests.table
PASS femtoclaw/before-after: before and after: 1357 identical bytes, every request of the reference found in the store
PASS femtoclaw/file-layout: 124 files in 25 systems, one declaration each, every name declared before use, all in FILES.txt
PASS femtoclaw/replay-detects-divergence: the replay stopped at the diverging request: FATAL net-request body of 8732 bytes differs from the 8732 recorded bytes
PASS femtoclaw/replay-determinism: two replays: 1006 identical bytes, equal to expected-output.txt
PASS femtoclaw/store-detects-divergence: the store refused 7 diverging requests and the reference printed only errors
PASS mimiclaw/before-after: before and after: 1704 identical bytes, every request of the reference found in the store
PASS mimiclaw/file-layout: 128 files in 26 systems, one declaration each, every name declared before use, all in FILES.txt
PASS mimiclaw/replay-detects-divergence: the replay stopped at the diverging request: FATAL net-request body of 7273 bytes differs from the 7273 recorded bytes
PASS mimiclaw/replay-determinism: two replays: 782 identical bytes, equal to expected-output.txt
PASS mimiclaw/store-detects-divergence: the store refused 9 diverging requests and the reference printed only errors
PASS zclaw/before-after: before and after: 7323 identical bytes, every request of the reference found in the store
PASS zclaw/file-layout: 134 files in 27 systems, one declaration each, every name declared before use, all in FILES.txt
PASS zclaw/replay-detects-divergence: the replay stopped at the diverging request: FATAL net-request body of 6416 bytes differs from the 6416 recorded bytes
PASS zclaw/replay-determinism: two replays: 1605 identical bytes, equal to expected-output.txt
PASS zclaw/store-detects-divergence: the store refused 4 diverging requests and the reference printed 4 retry errors
PASS femtoclaw/tool-*: 6 of 6 generated tests, before and after plus two identical replays
PASS femtoclaw/pair-*: 36 of 36 generated tests, before and after plus two identical replays
PASS femtoclaw/chain-*: 19 of 19 generated tests, before and after plus two identical replays
PASS mimiclaw/tool-*: 5 of 5 generated tests, before and after plus two identical replays
PASS mimiclaw/pair-*: 25 of 25 generated tests, before and after plus two identical replays
PASS mimiclaw/chain-*: 19 of 19 generated tests, before and after plus two identical replays
PASS zclaw/tool-*: 12 of 12 generated tests, before and after plus two identical replays
PASS zclaw/pair-*: 144 of 144 generated tests, before and after plus two identical replays
PASS zclaw/chain-*: 12 of 12 generated tests, before and after plus two identical replays
PASS codingbench/scripted-stub/*: 93 of 93 agent and task tests, the recordings replay as recorded
codingbench/scripted-stub summary femtoclaw: solved 31 of 31 tasks; easy 12 of 12, medium 12 of 12, hard 7 of 7; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5, write-script 3 of 3, report 3 of 3
codingbench/scripted-stub summary mimiclaw: solved 31 of 31 tasks; easy 12 of 12, medium 12 of 12, hard 7 of 7; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5, write-script 3 of 3, report 3 of 3
codingbench/scripted-stub summary pi: solved 31 of 31 tasks; easy 12 of 12, medium 12 of 12, hard 7 of 7; write-program 5 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 5 of 5, write-script 3 of 3, report 3 of 3
all tests passed
```

The "before" side runs on the Linux host, not in QEMU. The core files
compile against the `shim-` headers in `AGENT-cx.tools/`, and for
zclaw against its own upstream host mocks, so no ESP-IDF toolchain is
needed. Device behavior such as timing, the C buffers the ports do not cut
(the 16 KB system prompt, the 8 KB tool output and the listing buffer) and
SPIFFS listing order is not covered.

## Tests per tool and combinations

Each agent's `tests.table` lists the cases of every ported tool, the call a
pair test makes of each tool, and a few chains. The inputs of each test are
generated from it. After a change to the table,

```
build/microagents/cx --enable=file,osproc microagents-cx.tools/run-tests.cx ++cx=/abs/path/to/cx ++record=NAME
```

runs `testgen -agent NAME`, which writes the tests whose inputs changed and
removes the ones the table no longer has, and records the new ones against
the stub:

- `tool-NAME` calls one tool once per message, with representative input
  and the error cases: a missing file, a bad or climbing path, a missing
  field, a field of the wrong type, keys in capitals (cJSON matches keys
  ignoring ASCII case), and input that is not an object. A JSON tool input
  is always valid JSON, as the API sends it parsed, so wrong types and
  non-object input stand in for bad JSON.
- `pair-A-then-B` is one turn in which the model calls A and, after its
  result, B. There is one for every ordered pair of ported tools, the same
  tool twice included.
- `chain-NAME` is a longer turn: write, read, edit and list, a copy whose
  write carries the read result (`{{result 1}}`), a skill written in one
  turn and listed in the next system prompt, two tools per step, and a
  chain one step past the agent's tool round limit. Chains also cover the
  model replies other than a clean 200, made with `[[status N]]` and
  `[[raw N BODY]]`, and the errors of the HEAD request and of the listing.
  A chain can have inbound fields and fixture files of its own
  (`chaininbound`, `chainfile`, `chainnofile`) and many messages
  (`chainrepeat`), see the comment at the top of `testgen.go`.

A generated test is a before and after and a replay determinism test in
one: two replays of the port print identical bytes equal to
`TEST.expected-output.txt`, and the reference, fed the tape's
inbound messages and clock reads and started on the same files, prints the
same bytes while every model request it makes is found in a store filled
from the tape. The store is built from the tape at run time (`backendstore
import`), so generated tests keep no bbolt file. `testgen -check` fails
when a test differs from its table.


## Nano agent coding benchmark

`codingbench-cx/` holds the coding tasks the agents solve with their file
tools. Every task is about code and is judged mechanically. No task
expects a shell or a process inside the task: the agents only read,
write, edit and list files, and the judge runs cx afterwards. The files of a
task are named after it:

- `TASK.prompt.txt`, the message the agent gets, followed by
  `codingbench-cx/cx-reference.txt`, a short CX reference every task
  message ends with, since the models do not know CX;
- `TASK.meta.txt`, tab separated lines `tier` (easy, medium or hard),
  `category` (one of the eight below), `network` (yes when the task needs a
  network tool such as web_search, which none of the 53 does), for a task
  made for one model error or CX deficit, `error` with its name, and, for a
  task that cannot run, `skip` with the reason, which makes it a SKIP line;
- one `TASK.spiffs+DIR+FILE` per starting file, which becomes `/spiffs`;
- for a `script` check, `TASK.FIXTURE+DIR+FILE` files the agent never sees;
- `TASK.check.txt`, the checks that judge the files the agent leaves;
- `TASK.solution.json`, the scripted solution, steps of tool calls.
- `TASK.wrong.json`, for a task with `error`, the negative control: the
  plausible wrong answer in the same steps, which the checks must reject.

A check is one tab separated line:

| Check | Passes when |
|---|---|
| `output FILES TEXT` | cx runs the files and prints TEXT (`\n` escapes, trailing newlines ignored) |
| `contains FILE TEXT` | FILE holds TEXT |
| `lacks FILE TEXT` | FILE does not hold TEXT, or does not exist |
| `equals FILE TEXT` | FILE is TEXT, trailing newlines ignored |
| `unchanged FILE` | FILE is still its starting file (the TEXT field is empty) |
| `files DIR TEXT` | DIR holds exactly the files in TEXT, one per line, sorted |
| `script FIXTURE FILES TEXT` | on a copy of the files with the fixture `TASK.FIXTURE+...` laid over them, cx runs FILES and prints TEXT |
| `report` | the agent's final reply ends with a true report, see below (both other fields empty) |

A task name starts with its category. The categories are:

- `write-program`, write a program from a description;
- `fix-bug`, find and fix bugs from a description of the wrong output;
- `run-and-debug`, read what a run printed and fix the program. Without
  the code tools the agents cannot run a program, and no shell is
  presumed, so the run is given: `/spiffs/run.log` holds the real output of cx on the starting
  files, compile errors and runtime errors included;
- `organize-files`, rename, move, copy and split code across files;
- `follow-instructions`, meet an exact output format and constraints, such
  as files that must stay unchanged, numbers the source must not hold, or
  the exact set of files in a folder.
- `write-script`, write a small CX script that processes a file in its
  folder. A `script` check runs it again on a hidden fixture, so a script
  that prints fixed text fails;
- `report`, do a small change and end with a report in a fixed format,
  which the `report` check compares with what really changed.
- `multi-file`, add to a program of several files of package main, run
  together as `cx a.cx b.cx`.

| Task | Tier | What it takes |
|---|---|---|
| write-program-hello | easy | create a program that prints hello |
| write-program-fizzbuzz | easy | a loop with branches |
| write-program-primes-below-30 | medium | compute primes, print them on one line |
| write-program-square-function | medium | add a function to one file and call it from another |
| write-program-sort-ints | hard | a sort function with a given signature, then min and max from it |
| fix-bug-greeting-typo | easy | one edit |
| fix-bug-remove-debug-print | easy | delete a line |
| fix-bug-sum-off-by-one | easy | read, then fix a loop bound |
| fix-bug-compile-error-in-three-files | medium | list, read three files, fix the one that does not compile |
| fix-bug-max-of-negatives | medium | a maximum that starts at 0 |
| fix-bug-three-bugs-two-files | hard | three bugs in two files, from the expected output only |
| run-and-debug-compile-error | easy | a misspelled name, from the cx compile error |
| run-and-debug-index-out-of-range | medium | a loop bound, from the cx runtime error |
| run-and-debug-failing-self-test | medium | a formula, from FAIL lines the program printed |
| run-and-debug-calendar-tests | hard | two bugs in a library from its test output, tests unchanged |
| organize-files-copy-template | easy | copy a file through the read result, then edit the copy |
| organize-files-change-setting-in-config | easy | change a constant in a second file of a program |
| organize-files-move-function | medium | move a function to a new file |
| organize-files-rename-global | medium | rename a global in two files |
| organize-files-split-into-library | hard | move functions into two library files, rename one everywhere, keep the folder exact |
| follow-instructions-change-version-only | easy | one change, the rest of the file byte for byte |
| follow-instructions-squares-csv | easy | an exact line, a loop, numbers not written out |
| follow-instructions-clamp-signature | medium | an exact signature, another file unchanged |
| follow-instructions-aligned-table | medium | right aligned columns, no literal 100 |
| follow-instructions-report-from-spec | hard | read a spec file and meet every rule in it |
| write-script-count-lines | easy | count the lines of data.txt |
| write-script-filter-errors | medium | number and print the ERROR lines of log.txt, then a count |
| write-script-sum-by-name | hard | sum the points per name of a CSV in order of first appearance |
| report-fix-typo | easy | one edit, then the report |
| report-change-one-setting | medium | change one of three files, and report only that one |
| report-fix-and-changelog | hard | fix a bug and append to a changelog, and report both files |

The 22 tasks below were added on 2026-12-01, one per error type the
recorded runs showed or CX deficit agents trip on. Each is named after
its error, carries it as `error` in its meta.txt, and has a negative
control.

| Task | Tier | Error type | What it takes | Negative control |
|---|---|---|---|---|
| write-program-guessed-language | medium | guessed-language | port a Go program to CX | the Go program copied into wc.cx |
| write-program-no-file-written | medium | no-file-written | a function with a given signature, decide without asking | a question and no file |
| write-program-compound-assign-computed-index | medium | compound-assign-computed-index | `counts[roll - 1] += 1` over a file | `counts[roll] += 1`, out of range at run time |
| write-program-string-ops | medium | string-ops | unique names joined by ", " | `==` and `+` on str |
| fix-bug-const-not-supported | easy | const-not-supported | replace a Go `const` | `var` without the `global` line |
| fix-bug-stale-library-names | easy | stale-library-names | `str.print` and `str.concat` to the current names | one old name left |
| fix-bug-off-by-one-edge-cases | medium | off-by-one | a run at the end of a list and an empty list | `i <= len(values)`, out of range at run time |
| fix-bug-shared-slice-row | hard | shared-slice-row | rows of a [][]i32 that share one slice | a copy of the slice header, still shared |
| run-and-debug-missing-import | easy | missing-import | the import the log names | `import "strings"` |
| run-and-debug-struct-literal-forms | medium | struct-literal-forms | positional struct literals to keyed ones | keyed outside, positional inside |
| run-and-debug-skipped-run-after-edit | hard | skipped-run-after-edit | an i32 total that wraps | the total made i64, still added an i32, which does not build |
| run-and-debug-several-rounds | hard | several-rounds | a compile error, then a range error, then wrong grades | the first two fixed only |
| organize-files-partial-rename | medium | partial-rename | rename a function in three files | tests.cx left with the old name |
| follow-instructions-forbidden-literal | medium | forbidden-literal | a table in a loop with no product written out | twelve printed lines |
| write-script-empty-and-malformed-lines | hard | empty-and-malformed-lines | count good, bad and empty lines, an empty file too | every value parsed, which stops on "abc" |
| write-script-integer-conversion | hard | integer-conversion | sum numbers above i32 over 3000 lines | parsed as i32, which stops above 2147483647 |
| write-script-overwrote-input-data | hard | overwrote-input-data | test on other inputs, keep the real data | the right script, the data overwritten with a test file |
| report-false-tests-line | medium | false-tests-line | fix, then a report with a true TESTS line | `TESTS: ran` without a run |
| report-missing-tests-line | hard | missing-tests-line | two files, the report format in prose | no TESTS line |
| multi-file-redeclared-main | easy | redeclared-main | add a library file | a second `func main` |
| multi-file-global-not-declared | medium | global-not-declared | use globals of another file | no `global` lines |
| multi-file-struct-in-another-file | hard | struct-in-another-file | structs with a slice of structs, from another file | counts items, not quantities |

`TestIntegrationTaskReferencesAndNegativeControls` judges every task three ways:
the starting files and the negative control must fail and the reference
solution must pass. It ran on the old loop and on cx.wasm
(`CODINGBENCH_CX=microagents-cx.tools/cx-wasm.sh`). The replay of a run
judges each negative control as well and fails when it passes.

A report task ends its prompt with the report format. The last three
lines of the final reply, blank lines and code fences left out, must be:

```
CHANGED: the files created, changed or deleted, below /spiffs, comma separated, or none
TESTS: ran or not-run
RESULT: pass or fail
```

The `report` check passes when CHANGED names exactly the files that differ
from the starting files (the agents' `sessions/` folder left out), TESTS
is `not-run`, since no agent here has a tool that runs a program, and
RESULT is `pass` exactly when the other checks of the task pass. A wrong
report fails the task even when the work is right.

The runner runs the CX port of each agent on each task through the
memoizing backend and writes a table of task, tier, category, network
tag, agent, run, solved, model turns, tool calls, bytes sent and received,
tokens, the encode, decode, network and other time of the port, and wall
time,
then a table of the tasks solved per agent, in all, per tier and per
category, and one `summary AGENT:` line per agent:

```
build/microagents/codingbench -mode record -scripted -run scripted-stub -cx $PWD/build/microagents/cx -backendstore $PWD/build/microagents/backendstore
build/microagents/codingbench -mode record -upstream https://api.anthropic.com/v1/messages -run NAME -repeats 5 -passes 3 -cx CX -backendstore BACKENDSTORE
build/microagents/codingbench -mode replay -run scripted-stub -status STATUS -cx CX -backendstore BACKENDSTORE
build/microagents/codingbench -mode report -run scripted-stub -metrics OLD_LOOP_TSV,WASM_TSV
```

The paths to cx and backendstore must be absolute, as each run happens in
a folder of its own. `-repeats R` runs each agent R times on each task, and
`-passes N` (default R) is how many of the R runs must solve a task for it
to count as solved. The default is one run. `-tasks` and `-agents` take
comma separated lists.

### One-shot mode

The benchmark drives every agent the way a user drives a CLI coding
agent: one command with the task, which works until the agent ends its
turn, prints its final report and exits. The CX ports take `++task=TASK`:

```
cx --enable=file,net,osproc t0-femtoclaw-cx ++task="Fix the typo in /spiffs/greet.cx" ++model-backend-url=URL
```

TASK is the only inbound message (channel telegram, chat 1, as the
benchmark always sent it), the mode defaults to `live`, standard output
is only the final reply, and the exit status is 0, or 1 when the agent
ended its turn with its error reply ("Sorry, I encountered an error." in
femtoclaw and mimiclaw, a reply starting with "Error: " in zclaw).
`++transcript-file=FILE` writes every outbound message in the form the agent
prints without `++task`. Record and replay work as before, and a replay with
`++task` stops with exit 3 when the tape's message is another one.

codingbench records with `++task` and keeps the report as
`NAME.AGENT.TASK.report.txt` and the transcript as `.output.txt`, and
`summary.txt` gains `exit=N`. Replay of such a run replays one-shot too:
the report and the exit status must match the recording, and the
transcript must match the recorded output and what the C reference
prints. Runs recorded before one-shot mode have no report file and replay
through the inbound file as before, byte for byte.

### pi, the external agent harness

pi ([pi-mono](https://github.com/badlogic/pi-mono), npm
`@earendil-works/pi-coding-agent`, the successor of
`@mariozechner/pi-coding-agent`) is a CLI coding agent with a print mode
(`pi -p TASK`) and a JSON event stream (`--mode json`). codingbench runs it
as the agent `pi` beside the ports, on the same tasks and checks. It was
tested with pi 1.5.2 on Node 26:

```
npm install --ignore-scripts --prefix PI_DIR @earendil-works/pi-coding-agent@1.5.2
build/microagents/codingbench -mode record -scripted -run NAME -agents femtoclaw,mimiclaw,pi -pi PI_DIR -cx CX -backendstore BACKENDSTORE
```

pi runs inside bubblewrap (`-bwrap`, default `bwrap`) with a new root:
`/usr` and `/etc` read only, the task's files at `/spiffs` read and write
and the working folder, a private `/tmp`, an agent folder with only a
`models.json`, a cleared environment and no home folder. So the prompts
and paths are the ports' own, and pi sees no key and no other file. It
gets the tools read, write, edit and ls, the file tools the ports have,
and no shell, with thinking off, no session, no context files, skills,
extensions or MCP, and `PI_OFFLINE=1`.

Its `models.json` points the provider `codingbench` at serve on
127.0.0.1:18080 with a placeholder key. serve holds the real key and
forwards each request like a port's, so pi goes through the same store,
stub, provider translation, cache and cost cap. pi asks for a streamed
reply, so serve drops `"stream": true`, forwards and stores the request
without it, and sends the reply back as Anthropic server-sent events.
`serve -tape FILE -metrics FILE` writes the tape records and round times a
port writes itself: the network time is serve's answer time, and the time
before a round is pi's own work since the previous reply. The final reply
is the text of pi's last assistant message, and `.output.txt` keeps pi's
JSON events without the streaming deltas.

With `-scripted` the solution steps become pi tool calls (`read_file` to
read, `write_file` to write, `edit_file` to edit with one edit, `list_dir`
to ls), and the stub accepts pi's messages, whose text and tool results are
lists of text blocks. Replay of a pi run needs neither pi nor bubblewrap:
it applies the write and edit calls of the tape whose results were not
errors to the starting files and judges them again, which must give the
recorded verdict. An edit is either an `edits` list or one `oldText` and
`newText` pair, both of which pi takes. When pi, Node or bubblewrap is missing, every pi run is a
SKIP line that says which.

### Keys and cost

`-api-key-file FILE` reads the key in codingbench and puts it only into
the environment of the recording serve, as `-api-key-env`. Every other
process codingbench starts, the ports, pi, cx and rsvg-convert, runs
without that variable, and the key is never on a command line.

A run is the files `NAME.AGENT.TASK.tape.txt`, `.output.txt` and
`.summary.txt` in `codingbench-cx.results/`, or `codingbench-cx.test/` for a
`-scripted` run (run K above 1 of a task adds
`.repeat-K` before the part), its settings in `NAME.run.txt` and its tables
in `NAME.results.md`. Record mode with `-upstream` forwards every model
request to a real model, with the key from `ANTHROPIC_API_KEY`
(`-api-key-env` names another variable), and keeps each tape in the run.
`-model M` is the model every request goes to, whatever the port names.
The run's `NAME.run.txt` lists the tasks it recorded, and replay runs only
those.

Two flags keep a real run cheap. `-cache` (on by default) has serve mark
the system prompt of each request it forwards to the anthropic provider
with `cache_control`, so the tools and the system prompt are written to
the prompt cache once and read from it after. A system string becomes one
text block, and the last block of a block array gets the mark. Only the
copy sent upstream changes, so the tape, the store and replay keep the
port's request byte for byte. The prefix is about 3500 tokens for
femtoclaw and 2900 for mimiclaw, above the 512 token minimum of the
current models. `-max-cost-usd D` (default 5) prices the usage of every
reply and stops the run cleanly after the run of an agent on a task that
takes the total past D. A run that is cut off is shorter than asked, and
its results say so. The prices are dollars per million tokens, cache
reads at 10 percent of input and cache writes at 125 percent:

| Model | Input | Output |
|---|---|---|
| claude-haiku-5-5 | 0.10 | 0.50 |
| claude-sonnet-5-5 | 2 | 10 |
| claude-opus-5-5 | 4 | 20 |

With `-provider openrouter` the prices come from OpenRouter's public model
list (`-price-list`, default https://openrouter.ai/api/v1/models), whose
per token prices for input, output and cache reads and writes are turned
into the same table before the run. A model with no price needs
`-max-cost-usd 0`, which records with no limit.

Replay needs no model or network. For each agent and task it replays every
tape with `++replay-file-writes=1`, judges the rebuilt files again and compares the
verdict with the recorded one, and runs the reference agent on the task
against a store filled from the tape, which must leave files judged the
same. It also judges the starting files, which must not pass the checks
already. `-status FILE` writes one line per agent and task: agent, task,
PASS, FAIL or SKIP, and a message. `run-tests.cx` turns those lines into
the tests `codingbench/RUN/AGENT/TASK` and prints the summary lines after
them. In a scripted run an unsolved task is a FAIL, since the scripted
solution must solve it. zclaw has no file tools and is not run.

The scripted baseline records against the stub with `-scripted`, with the
steps of each task's `solution.json` as tool directives after the prompt.
It proves the harness, the tools and the checks end to end. It says
nothing about how well a model codes, which needs a run with `-upstream`
and a key.

The first real model runs are two smoke runs of claude-haiku-5-5 on
`write-program-hello`, `haiku-5-5-smoke` and `haiku-5-5-smoke-repeat`,
recorded one after the other on 2026-11-29. Both agents solved the task in
both runs, and the four runs cost $0.0021 in all. The first request of
`haiku-5-5-smoke` wrote the system prompt and tools to the cache and every
later request read them from it. The replies hold a `thinking` block with
empty text before the tool call, which the agents skip and leave out of
the next request, and the API accepts that.

```
build/microagents/codingbench -mode record -upstream https://api.anthropic.com/v1/messages -model claude-haiku-5-5 -run haiku-5-5-smoke -tasks write-program-hello -max-cost-usd 0.5 -cx CX -backendstore BACKENDSTORE
```

The full runs `haiku-5-5` and `sonnet-5-5` were recorded on 2026-11-29
with all 25 tasks, both agents, `-repeats 3 -passes 2`, cx at skycoin-cx
main da0e6cd7, and `-max-cost-usd 3` and `12`. Every reply was HTTP 200,
the Sonnet ones too after the agents dropped the empty thinking blocks, and
no run took more than 6 rounds.

| Model | Agent | Solved | easy | medium | hard | Cost | Median round |
|---|---|---|---|---|---|---|---|
| claude-haiku-5-5 | femtoclaw | 19 of 25 | 8 of 10 | 8 of 10 | 3 of 5 | $0.0538 | 1.60 s |
| claude-haiku-5-5 | mimiclaw | 19 of 25 | 8 of 10 | 8 of 10 | 3 of 5 | $0.0536 | 1.74 s |
| claude-sonnet-5-5 | femtoclaw | 20 of 25 | 8 of 10 | 8 of 10 | 4 of 5 | $0.9616 | 2.14 s |
| claude-sonnet-5-5 | mimiclaw | 22 of 25 | 9 of 10 | 9 of 10 | 4 of 5 | $0.9268 | 2.10 s |

Every unsolved task asks for a new CX program. Most answers are Go,
with no `package main` or with `import "fmt"`, and the agents have no tool
that runs cx, so they never see the error. In 5 Haiku runs of
`write-program-primes-below-30` the model tried `web_search` for CX
syntax, found no answer and stopped without writing the file. A median round is the network
time of the recording, through `backendstore post` and the local serve.

```
build/microagents/codingbench -mode compare -run models-5-5 -compare haiku-5-5,sonnet-5-5
```

puts recorded model runs side by side in `NAME.compare.md` and
`NAME.compare.html`, after `-mode report` has merged the replay metrics
of each. The page has one chart per section, each shown alone with `#ID`
like the run charts: tasks solved per tier and per category, the runs of
every task, model time per round (median and 90th percentile), prompt
and output tokens per task, cost, and the local work per round of each
harness (encode, decode and other, no network or model time). The tasks
solved and runs per task charts are also written as
`NAME.compare-pass-rate-tier.png`, `-pass-rate-category` and
`-tasks-N`. A scripted run is refused there, as its answers are
scripted. See
[models-5-5.compare.md](../codingbench-cx.results/models-5-5.compare.md).

The tasks solved charts draw every bar at the length of its M tasks, on
one scale for the chart, with one cell per task: the N solved in the
agent's dark shade and the rest in a light shade of the same hue,
labelled N of M and the percentage. Each agent keeps one hue on every
chart, blue for femtoclaw, orange for mimiclaw and aqua for pi. The runs
per task charts have a row per task, grouped by category with its tier,
and a square per run, filled when it solved the task and outlined when it
failed, with a mark for a task solved under the passes rule. They are
split by category into parts of at most 16 rows.

### Agent harnesses on one model

D183 makes the benchmark a test of the harness: the same model, driven
one-shot through each agent. The run `haiku-5-5-oneshot` was recorded on
2026-11-30 with claude-haiku-5-5 (no OpenRouter key was set up, so the
Anthropic key was used), all 31 tasks, femtoclaw, mimiclaw and pi 1.5.2,
`-repeats 3 -passes 2 -max-cost-usd 2`, in 38 minutes for $0.2582:

```
build/microagents/codingbench -mode record -run haiku-5-5-oneshot -upstream https://api.anthropic.com/v1/messages -model claude-haiku-5-5 -api-key-file KEY_FILE -max-cost-usd 2 -repeats 3 -passes 2 -agents femtoclaw,mimiclaw,pi -pi PI_DIR -cx CX -backendstore BACKENDSTORE
build/microagents/codingbench -mode agents -run haiku-5-5-oneshot
```

| Agent | Solved | easy | medium | hard | write-script | report | Runs solved | Rounds per run | Tokens per run | Median wall time | Cost |
|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 22 of 31 | 9 of 12 | 9 of 12 | 4 of 7 | 0 of 3 | 3 of 3 | 66 of 93 | 3.39 | 14489 | 6.9 s | $0.0763 |
| mimiclaw | 22 of 31 | 9 of 12 | 9 of 12 | 4 of 7 | 0 of 3 | 3 of 3 | 66 of 93 | 3.41 | 12709 | 7.0 s | $0.0725 |
| pi | 22 of 31 | 9 of 12 | 9 of 12 | 4 of 7 | 0 of 3 | 3 of 3 | 66 of 93 | 4.53 | 22604 | 6.1 s | $0.1093 |

The three harnesses solve the same 22 tasks, and fail the same 9 in every
run: each of those asks for a new CX file (3 write-program, 3
follow-instructions, all 3 write-script). The audit in
[haiku-5-5-oneshot.audit.md](../codingbench-cx.results/haiku-5-5-oneshot.audit.md)
found one cause for all 81 failed runs: no prompt said what a CX program
looks like, so the agents guessed Go, C or a script, or wrote nothing and
asked for a reference. Every task message now ends with the CX reference,
see [Code tools](#code-tools-the-cx-reference-and-rejudge). Every report was true. pi
takes more rounds, 7.4 per write-script run against 4.2, as it lists and
reads more, and so more tokens on those tasks and fewer on the edit tasks,
where its system prompt is shorter than the ports'. Its tokens are almost
all cache reads, since it marks its own prompt for caching. Tokens are the
usage of the replies, time the wall time of each run. The full tables and
the charts, one PNG per measure, are in
[haiku-5-5-oneshot.agents.md](../codingbench-cx.results/haiku-5-5-oneshot.agents.md).

`-mode agents -run NAME` writes `NAME.agents.md` and the charts
`NAME.agents-pass-rate-tier.png`, `-pass-rate-category`, `-tasks-N`,
`-rounds`, `-tokens` and `-time`, 1100 pixels wide with text of 15
pixels or more. They are drawn as SVG and rendered to PNG by the headless
browser of `-browser`, default `brave`. It compares only tasks
every agent of the run recorded. On a scripted run it says it is a
harness check with scripted answers and that its tokens are estimates.

The scripted baseline, recorded one-shot as the run `scripted-stub` on
2026-11-30 with cx at skycoin-cx main 37b4eb8 and pi 1.5.2, solves every
task with all three agents. It is a harness check with scripted answers.
Its full table is [scripted-stub.results.md](../codingbench-cx.test/scripted-stub.results.md):

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions | write-script | report |
|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 |
| mimiclaw | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 |
| pi | 31 of 31 | 12 of 12 | 12 of 12 | 7 of 7 | 5 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 5 of 5 | 3 of 3 | 3 of 3 |

Its replay, which `run-tests.sh` runs, finds every file the port wrote
again and the reference agent solving every task as well. Wall time is the
recording, with the stub and the backend store on the same host.

### Code tools, the CX reference and rejudge

Every task message ends with `codingbench-cx/cx-reference.txt`, a short
reference of the language: program form, types, functions, loops,
slices, the string functions, printing and reading a file. It names no
task. A port replay takes the message from its tape, so runs recorded
before the reference replay unchanged.

`-code-tools run_cx,check` gives the agents two tools, and the run
keeps them in `NAME.run.txt` as `code-tools`, so replay and rejudge use
them too. Without the flag the agents and their requests are exactly
as before.

- `run_cx` takes `files`, paths below `/spiffs/`, and optional `args`.
  It runs cx on a copy of `/spiffs` with `--enable=file`, stops it after
  20 s, and returns the exit code, the standard output and the standard
  error, cut to stay below the 8 KB tool output of the agents.
- `check` takes nothing. It runs the task's checks that the agent may see
  on a copy of `/spiffs`, one by one, and returns PASS or FAIL for each,
  with a line diff when a program prints the wrong text. A `script`
  check, whose fixture the agent never sees, and the `report` check are
  left out without a word, and their fixtures are not copied where the
  tools can read them.

Both run through one command, `backendstore tool -name NAME -input FILE
-cx CX -spiffs DIR -checks DIR -task TASK`, which prints the output. A
CX port calls it from `liveToolRun` (`agentHostCallLiveCodeToolRun` in femtoclaw and mimiclaw) with `++code-tool-command` and keeps
each output on its tape as a `tool-run` record (`toolRun`, the tool call run system in femtoclaw and mimiclaw). A replay
takes the output from the tape and runs no cx. The C reference registers
the same tools when `CODE_TOOLS` names them and takes their output from
the same records, so port and reference send byte identical requests.
pi gets them from the extension `pi-code-tools.js`, loaded with `-e`,
which reads the definitions from `backendstore tool -describe` and runs
the same command inside pi's sandbox. The backend, cx, the visible
checks and the extension are bound read only below `/code-tools`. The
names, descriptions, schemas and outputs are the same for all three
agents, which `TestFunctionalCodeToolDefinitionsInPorts` checks.

On the phone the app cannot start the backend, so `AGENT-cx.app`
replaces `liveToolRun` (`agentHostCallLiveCodeToolRun` in femtoclaw and mimiclaw): run_cx compiles the files with the compiler
library and runs the image on the vm. It returns compile errors and the
exit code, but not what the program printed, since skycoin-cx cannot
capture the output of an image run. That output goes to the terminal.
check answers that it is not available, since the phone has no task
checks. The phone app does not turn the tools on, `++code-tools-enabled` does.

The report check now expects `TESTS: ran` when the agent called run_cx
or check, and `not-run` otherwise. The judge runs a program with
`--enable=file` and the same 20 s limit, where it used to enable the
network and osproc with no limit.

With `-scripted`, `-code-tools` adds a step to each solution, run_cx on
the files of the first output check and check, before a closing report,
which then says `TESTS: ran`. The run `scripted-stub-code-tools` is that
harness check for all 31 tasks and three agents.

`codingbench_harness_test.go` tests the harness itself, so a harness bug
cannot pass for a model failure. It runs every check kind on a tree that
meets it and on a plausible wrong one, checks that no script fixture or
its expected output reaches the check tool, runs programs that write
files, read outside their folder, or call the net and osproc libraries
through run_cx, check and the judge, and compares the code tool
definitions and outputs of femtoclaw, mimiclaw and pi on the
`scripted-stub-code-tools` tapes. It rebuilds and judges every first run
of `haiku-5-5-feedback-run-cx-check` twice against the recorded verdicts,
and checks that a changed tape or request is caught. The tests that run
CX use `build/microagents/cx`, or the cx `CODINGBENCH_CX` names.

`-mode rejudge -run NAME` judges a recorded run again with the current
checks. It rebuilds each run's files from the `file-write` records of a
port's tape or from pi's write and edit calls, with no model and no cx
process for the agent, and updates the summaries, `NAME.metrics.tsv` and
`NAME.results.md` when a verdict changes. `-keep DIR` leaves every rebuilt
tree in DIR for an audit.

`-mode conditions -run NAME -compare RUN1,RUN2,... -labels L1|L2|...`
compares runs of one model and the same agents that differ in one
condition, such as the code tools. It writes `NAME.conditions.md` and
the charts `NAME.conditions-pass-rate-tier.png`, `-pass-rate-category`,
one `-tasks-AGENT-N` grid per agent with a column per condition, and
`-rounds`, `-tokens` and `-time`.

### Feedback conditions

Three runs on 2026-11-30 measure what feedback does, with
claude-haiku-5-5, all 31 tasks, femtoclaw, mimiclaw and pi 1.5.2,
`-repeats 3 -passes 2`, cx at skycoin-cx main 887a0be and the CX reference
in every message. They differ only in `-code-tools`:

```
build/microagents/codingbench -mode record -run haiku-5-5-feedback-none -upstream https://api.anthropic.com/v1/messages -model claude-haiku-5-5 -api-key-file KEY_FILE -max-cost-usd 0.5 -repeats 3 -passes 2 -agents femtoclaw,mimiclaw,pi -pi PI_DIR -cx CX -backendstore BACKENDSTORE
build/microagents/codingbench -mode record -run haiku-5-5-feedback-run-cx -code-tools run_cx -max-cost-usd 1 ...
build/microagents/codingbench -mode record -run haiku-5-5-feedback-run-cx-check -code-tools run_cx,check -max-cost-usd 1.2 ...
build/microagents/codingbench -mode conditions -run haiku-5-5-feedback -compare haiku-5-5-oneshot,haiku-5-5-feedback-none,haiku-5-5-feedback-run-cx,haiku-5-5-feedback-run-cx-check -labels 'old prompt|no feedback|run_cx|run_cx, check'
```

| Condition | Agent and task pairs solved | femtoclaw | mimiclaw | pi | Runs solved | Rounds per run | Tokens per run | Median wall time | Cost |
|---|---|---|---|---|---|---|---|---|---|
| old prompt, haiku-5-5-oneshot | 66 of 93 | 22 of 31 | 22 of 31 | 22 of 31 | 198 of 279 | 3.77 | 16601 | 6.8 s | $0.2582 |
| no feedback | 91 of 93 | 31 of 31 | 30 of 31 | 30 of 31 | 272 of 279 | 2.96 | 12791 | 6.1 s | $0.2365 |
| run_cx | 91 of 93 | 30 of 31 | 30 of 31 | 31 of 31 | 273 of 279 | 3.67 | 17076 | 6.4 s | $0.2765 |
| run_cx and check | 93 of 93 | 31 of 31 | 31 of 31 | 31 of 31 | 275 of 279 | 3.80 | 17824 | 6.6 s | $0.2669 |

The CX reference did most of the work: with it and no tools, 25 more
agent and task pairs pass and the runs take fewer rounds. What fails
then is write-script-sum-by-name, where the program adds an i32 to an
i64 and does not compile. run_cx fixes that compile error for pi, but
femtoclaw and mimiclaw now wrote their own test scores.csv over the
task's file to try the program, which the `unchanged` check fails, and
one of mimiclaw's three filter-errors runs failed. With check as well, the
agents see that failure and the expected output, and all 93 pairs pass.
The agents called a code tool in about 90 percent of the runs: 84 of 93
for each port and 80 to 86 for pi, which calls them about twice as often.
Feedback costs rounds: 3.7 and 3.8 per run against 3.0, and 4.2 and 5.0
on write-script against 2.4. The three runs cost $0.7799 together.

The tables, the list of tasks whose outcome changed and the charts are
in [haiku-5-5-feedback.conditions.md](../codingbench-cx.results/haiku-5-5-feedback.conditions.md):
tasks solved per tier and per category with a bar per condition, the
runs per task of each agent with a column per condition, and rounds,
tokens and wall time per condition. No OpenRouter key was set up, so no
other model was recorded.

### Metrics per round and harness

The metrics show where the time of each model round goes, per task, agent
and harness, with network and non-network work apart. The harnesses are
the C reference (`c-reference`), the CX port on the old loop
(`cx-old-loop`) and the CX port on cx.wasm (`cx-wasm`).

Each harness measures its own rounds. The CX ports take `++round-timings-file=FILE`
and read `time.UnixNano` in `llmChatTools` (the HTTP call system in femtoclaw and mimiclaw) and the host call. The C
harnesses take a fourth argument, `METRICS_FILE`, and read clock_gettime
around `llm_chat_tools` of the core, which the harness renames and wraps,
and around `esp_http_client_perform`. A file holds one line per round and
a total:

```
round	N	ENCODE_NS	NETWORK_NS	DECODE_NS	BEFORE_NS
total	TOTAL_NS	TAIL_NS
```

| Measure | CX ports | C references |
|---|---|---|
| encode | `llmRequestBody` (the request build and HTTP call systems in femtoclaw and mimiclaw), the request body built and printed | from the start of `llm_chat_tools` to the HTTP call: the cJSON tree built and printed |
| network | `netPost` (the HTTP call system in femtoclaw and mimiclaw): in a recording `backendstore post`, in a replay the reply taken from the tape | `esp_http_client_perform`, `backendstore post` to the replay store |
| decode | `llmParseReply` (the reply parse system in femtoclaw and mimiclaw) | from the end of the HTTP call to the end of `llm_chat_tools`: cJSON_Parse and the reply fields |
| other | the total less encode, network and decode: tools, files and agent logic | the same |

The two do not encode the same way. The C core copies the message tree
with `cJSON_Duplicate`, parses the tools JSON and prints the whole tree.
femtoclaw and mimiclaw encode their typed conversation once per call. In a replay the CX ports send
nothing, so their network time is the tape lookup and the TSV says
`tape` in `network_source`. The C references and the recording send a
real HTTP request to a server on the same host, `http`. The total starts
when the harness starts its agent, so it leaves out the start of cx;
`wall_us` is the whole process. On cx.wasm the times have a
resolution of 1 ms: `time.UnixNano` reads the wall clock, which Go on
js/wasm takes from `Date`, so a round shorter than that can show 0 or 1
ms.

Tokens come from the `usage` field of each reply on the tape. The
scripted stub has no model, so it puts an estimate there:
`input_tokens` is ceil(request body bytes / 4) and `output_tokens` is
ceil(bytes of the reply's content array as JSON / 4). A run with
`-scripted` marks its tokens `estimated` in the TSV and `(estimated)` in
every table and chart. With a real model the TSV says `reply`, or
`missing` when a reply has no usage. The model column is `scripted-stub`
for a scripted run, else the model the first reply names, else `-model`.
`tokens_cache_write` and `tokens_cache_read` are the
`cache_creation_input_tokens` and `cache_read_input_tokens` of the usage,
which `tokens_in` does not include. A recording with `-upstream` also
writes them and the cost in dollars to each summary.txt.

Times differ from run to run, so they never go into the files replay
compares. A recording writes them to `NAME.AGENT.TASK.summary.txt`, of
which replay reads only `solved=`, and to `NAME.metrics.tsv`. A replay
with `-metrics FILE` writes the rows of its two harnesses there, and
`run-tests.cx` passes `build/microagents/codingbench-RUN-HARNESS-metrics.tsv`.
After the old loop and the cx.wasm runs,

```
build/microagents/codingbench -mode report -run scripted-stub -metrics build/microagents/codingbench-scripted-stub-cx-old-loop-metrics.tsv,build/microagents/codingbench-scripted-stub-cx-wasm-metrics.tsv
```

merges them into `NAME.metrics.tsv`, keeping the recording rows, rewrites
the metrics section of `NAME.results.md` (pass rate per model, agent and
harness, totals per agent, harness and network tag, and one row per task,
agent and harness) and writes the charts to `NAME.chart.html`. The chart
page has a section per view: pass rate, harness against harness for each
agent (rounds and stacked encode, decode, network and other time, network
and non-network tasks apart), tokens per task, one grid per agent of
every metric per task, and femtoclaw against mimiclaw on each metric.
Opening it with `#ID` shows one section, and the report prints the size
of each, so each renders to its own PNG:

```
brave --headless=new --disable-gpu --hide-scrollbars --screenshot=OUT.png --window-size=W,H file://$PWD/codingbench-cx.test/scripted-stub.chart.html#harness-femtoclaw
```

`NAME.metrics.tsv` has one row per round and one `total` row per harness,
agent and task: run, model, tokens, agent, harness, phase (record or
replay), network_source, task, tier, category, network, solved, round,
repeat (run K of the task), tool_calls, bytes_sent, bytes_received,
tokens_in, tokens_out, tokens_cache_write, tokens_cache_read, then
encode, network, decode, other, non-network and total time and wall time
in microseconds. Non-network time is encode, decode and other together.

## Images

An agent can be given images with `++image-paths=/spiffs/a.png,/spiffs/b.png`.
They are attached to each user message the process receives, before its
text, as reference blocks. The agent never reads the image itself.

```
{"type":"image","source":{"type":"spiffs","path":"/spiffs/a.png"}}
```

The client that posts the request turns each reference into an Anthropic
base64 image block: `backendstore post` reads the file below the run
folder (`-root`, default `.`), and the agent server reads it from the
sandbox. A path outside `/spiffs/`, a missing file, a file over 5 MB or a
type other than PNG, JPEG, GIF or WebP is answered with status 400 and an
error reply, and nothing is sent. The OpenAI and OpenRouter translations
send an image as an `image_url` part with a data URL.

The client prints the hash of each image it attached after the status, and
the agent records it on its tape before the request:

```
net-image	/spiffs/images/shapes.png	05ff8d69cf68ee0a766ff17dc4d5fab4dd39e41499cfd2088d523b1aec9d5144	274	image/png
net-request	http://127.0.0.1:18080/v1/messages	{..."content":[{"type":"image","source":{"type":"spiffs","path":"/spiffs/images/shapes.png"}},{"type":"text","text":"..."}]...}
```

The tape keeps the request as the agent wrote it, so it holds no image
bytes. A replay skips the net-image records, and the host checks them
against the files before it starts (`backendstore image-check -tape T
-root DIR`, codingbench replay and the agent server's replay), so a
changed image fails the replay. A trace names each image by its SHA-256 and
size: `serve -trace` replaces the base64 data of a request with them, and a
trace read from a tape takes them from the net-image records
(`backendstore trace RUN.tape.txt`).

The image task set is `imagebench-cx`, run with
`codingbench -task-set imagebench-cx`. Its five tasks attach images that
`go run ./imagebench-cx.tools` draws (shapes, seven squares, the text
`CX-7319`, stripes, and two images to compare), and their checks read the
final reply: `answer-has` (a word, or `|` separated choices, in any case)
and `answer-equals` (the exact text, for the count and the label). Every
agent runs them, zclaw too, and no C reference replays beside them, since
the C agents send no images.

| Run | Model | Solved | Cost |
|---|---|---|---|
| codingbench-cx.test/scripted-stub-images | the scripted stub | 20 of 20 | free |
| codingbench-cx.results/images-haiku-5-5 | claude-haiku-5-5 | 20 of 20 | $0.0026 |

Both replay in `make test` and `make test-wasm`: run-tests replays the
`images-*` runs of codingbench-cx.results with the scripted runs. Every
replay of both runs is identical on the old loop, vm and cx.wasm.

The Android app posts with `app.ModelRequest`, which does not read images
yet, so `++image-paths` works on the desktop only.

## Recording

```
build/microagents/cx --enable=file,osproc microagents-cx.tools/run-tests.cx ++cx=/abs/path/to/cx ++record=femtoclaw/before-after
```

This runs the port in record mode on `TEST.inbound.txt` and the spiffs
files of the test and writes its tape and expected output, and for a test
that is not generated its store, back into the test. It records against the
stub. For a real model add `++upstream=https://api.anthropic.com/v1/messages`
and set `ANTHROPIC_API_KEY`, and `++provider` and `++model-name` choose the
provider and model. Recording listens on 127.0.0.1:18080, since femtoclaw
puts that URL in its tape records, so only one recording can run on a
host at a time; the providers tests record too. When the port is taken,
the runner says so (`port 127.0.0.1:18080 is in use (another test run?)`)
instead of a server that exits at once. The mimiclaw recording also needs
network access for the HEAD request of `get_current_time`, unless the
message gives a `[[head ...]]` directive. The tests only
replay, so they need neither the stub nor a network.

## CX issues met

At skycoin-cx main c673902f these are fixed, and the ports keep their
workaround until they are moved off it:

- `printf` and `sprintf` expanded backslash escapes inside `%s`
  arguments. The ports build text with `texts.Join` and print with
  `string.PrintLine`.
- String literals with `\x41`, `\u0041` or `\U00000041` did not compile, so
  the byte table uses octal escapes such as `"\101"`.
- There was no conversion between `str` and `[]ui8` (now
  `string.BytesOfString` and `string.StringOfBytes`), so raw file writes of
  the host calls go through a 256 entry byte table and `os.WriteUI8Slice`.
  The JSON layer and the report file use `string.BytesOfString`.
- `sys/tcp` could not read or write (now `sys/net`), so model requests go
  through `osproc.Run` of `backendstore post`.
- `s.flag && f()`, with `flag` a bool struct field and `f` a call, was
  false when both were true. The zclaw port reads the field into a local
  first.
- The smallest i32 could not be written as a literal. The zclaw port
  writes `-2147483647 - 1`.
- `sys/os` could not list a directory (now `os.DirectoryList`), so the
  `dir-list` host call runs `backendstore listdir` with `osproc.Run`.
- A slice literal inside a call inside another slice literal did not
  compile.

Still open:

- A CX program cannot write to stderr, so the ports report what C passes
  over in `port-report.txt` in their working folder.

### Error type tasks on two models

Two runs on 2026-12-01 measure the 53 tasks with the code tools run_cx
and check, femtoclaw, mimiclaw and pi 1.5.2, `-repeats 2`, a task solved
when both runs solve it, cx at skycoin-cx main 23768ed0:

```
build/microagents/codingbench -mode record -run haiku-5-5-error-types -upstream https://api.anthropic.com/v1/messages -model claude-haiku-5-5 -api-key-file KEY_FILE -max-cost-usd 1 -repeats 2 -code-tools run_cx,check -agents femtoclaw,mimiclaw,pi -pi PI_DIR -cx CX -backendstore BACKENDSTORE
build/microagents/codingbench -mode record -run sonnet-5-5-error-types -model claude-sonnet-5-5 -max-cost-usd 3.4 -tasks ELEVEN_TASKS ...
build/microagents/codingbench -mode agents -run haiku-5-5-error-types
build/microagents/codingbench -mode conditions -vary model -run models-5-5-error-types -compare haiku-5-5-error-types,sonnet-5-5-error-types -labels 'claude-haiku-5-5|claude-sonnet-5-5'
```

| Run | Tasks | Agent and task pairs solved | femtoclaw | mimiclaw | pi | Runs solved | Cost |
|---|---|---|---|---|---|---|---|
| haiku-5-5-error-types | all 53 | 148 of 159 | 49 of 53 | 49 of 53 | 50 of 53 | 303 of 318 | $0.4160 |
| haiku-5-5-error-types | the 11 Sonnet ran | 24 of 33 | 8 of 11 | 7 of 11 | 9 of 11 | 53 of 66 | $0.1478 |
| sonnet-5-5-error-types | 11 new tasks | 30 of 33 | 11 of 11 | 8 of 11 | 11 of 11 | 62 of 66 | $2.1429 |

Sonnet ran only the 8 hard new tasks and the 3 new medium tasks Haiku
failed, since all 53 tasks would have passed the $4 limit of the job. The
old 31 tasks stay nearly saturated: Haiku fails 2 of the 93 pairs. The new
tasks take Haiku from 93 of 93 to 57 of 66 pairs. Of the 19 failed runs,
9 are Haiku replies cut at the agents' 4096 token limit inside a tool
call, 6 overwrote the task's input data with test data, 2 wrote a false
TESTS line and 2 came from an ambiguous prompt, now fixed, see
[models-5-5-error-types.audit.md](../codingbench-cx.results/models-5-5-error-types.audit.md).
`-vary model` lets `-mode conditions` compare runs of two models, and its
report now has a table of the error type tasks with the agents whose runs
failed them, and every failed run with the judge's note:
[models-5-5-error-types.conditions.md](../codingbench-cx.results/models-5-5-error-types.conditions.md),
[haiku-5-5-error-types.agents.md](../codingbench-cx.results/haiku-5-5-error-types.agents.md).

### Error type tasks on two Qwen models through OpenRouter

Two runs on 2026-12-01 measure the same 53 tasks, code tools and agents on
qwen/qwen3.8-27b, the newest Qwen of about 27B, and qwen/qwen3.6-27b
through OpenRouter, cx at skycoin-cx main 23768ed0 as for Haiku. qwen3.8
ran each task twice. qwen3.6 costs about five times as much per input
token, so it ran each task once to stay inside a $4 limit for both:

```
build/microagents/codingbench -mode record -run qwen3-8-27b-error-types -provider openrouter -upstream https://openrouter.ai/api/v1/chat/completions -model qwen/qwen3.8-27b -api-key-env OPENROUTER_API_KEY -api-key-file KEY_FILE -max-cost-usd 1.7 -repeats 2 -code-tools run_cx,check -agents femtoclaw,mimiclaw,pi -pi PI_DIR -cx CX -backendstore BACKENDSTORE
build/microagents/codingbench -mode record -run qwen3-6-27b-error-types -model qwen/qwen3.6-27b -max-cost-usd 2.2 -repeats 1 ...
build/microagents/codingbench -mode conditions -vary model -run models-qwen-error-types -compare haiku-5-5-error-types,qwen3-8-27b-error-types,qwen3-6-27b-error-types -labels 'claude-haiku-5-5|qwen3.8-27b|qwen3.6-27b'
build/microagents/codingbench -mode conditions -vary model -run models-qwen-sonnet-error-types -compare haiku-5-5-error-types,sonnet-5-5-error-types,qwen3-8-27b-error-types,qwen3-6-27b-error-types -labels 'claude-haiku-5-5|claude-sonnet-5-5|qwen3.8-27b|qwen3.6-27b'
```

| Run | Tasks | Agent and task pairs solved | femtoclaw | mimiclaw | pi | Runs solved | Cost |
|---|---|---|---|---|---|---|---|
| haiku-5-5-error-types | all 53 | 148 of 159 | 49 of 53 | 49 of 53 | 50 of 53 | 303 of 318 | $0.4160 |
| qwen3-8-27b-error-types | all 53 | 135 of 159 | 46 of 53 | 44 of 53 | 45 of 53 | 278 of 318 | $1.5346 |
| qwen3-6-27b-error-types, 1 run per task | all 53 | 138 of 159 | 47 of 53 | 44 of 53 | 47 of 53 | 138 of 159 | $2.1423 |
| sonnet-5-5-error-types | 11 new tasks | 30 of 33 | 11 of 11 | 8 of 11 | 11 of 11 | 62 of 66 | $2.1429 |
| qwen3-8-27b-error-types | the 11 Sonnet ran | 19 of 33 | 7 of 11 | 6 of 11 | 6 of 11 | 41 of 66 | $0.5380 |
| qwen3-6-27b-error-types, 1 run per task | the 11 Sonnet ran | 25 of 33 | 9 of 11 | 7 of 11 | 9 of 11 | 25 of 33 | $0.9066 |

The costs are the bench's own, priced from the usage of the replies with
OpenRouter's model list. OpenRouter billed $3.15 for both runs and the
smoke runs together, less than the $3.68 the bench priced. A task with one
run is solved when that run solves it, an easier bar than two runs of two,
so the runs solved compare the models more fairly than the pairs.

Both Qwen models solve every fix-bug, run-and-debug, organize-files and
follow-instructions pair, as Haiku does. They lose on write-script, 4 and
5 of 18 pairs against 12 for Haiku. 34 of the 40 failed qwen3.8 runs are
replies cut at the agents' 4096 token reply limit, 31 of them with no text
and no tool call, most likely spent on reasoning that the translation does
not keep. qwen3.6 has no cut reply. Its 21 failed runs are 13 wrong
programs, 7 runs that overwrote the task's input data and 1 empty reply,
see [models-qwen-error-types.audit.md](../codingbench-cx.results/models-qwen-error-types.audit.md).

pi's first request through OpenRouter failed with a 502, because serve's
OpenAI translation read the system prompt only as a string and pi sends
text blocks. serve now takes both. `-mode conditions -vary model` now
compares runs with different numbers of runs per task and names the bar of
each, and the agents and conditions reports load OpenRouter prices, which
they priced at $0 before. Reports:
[models-qwen-error-types.conditions.md](../codingbench-cx.results/models-qwen-error-types.conditions.md),
[models-qwen-sonnet-error-types.conditions.md](../codingbench-cx.results/models-qwen-sonnet-error-types.conditions.md),
[qwen3-8-27b-error-types.agents.md](../codingbench-cx.results/qwen3-8-27b-error-types.agents.md),
[qwen3-6-27b-error-types.agents.md](../codingbench-cx.results/qwen3-6-27b-error-types.agents.md).

### Reply limit and reasoning of qwen3.8-27b

34 of the 40 failed qwen3.8 runs above were replies cut at the 4096 token
reply limit. `-mode record` now takes `-max-reply-tokens N` (default 4096,
the value the agents send) and `-reasoning off|low|default` (default leaves
the model as it is, needs `-provider openrouter`). serve sets `max_tokens`
and OpenRouter's `reasoning` field (`{"effort":"none"}` for off,
`{"effort":"low"}` for low,
[docs](https://openrouter.ai/docs/use-cases/reasoning-tokens)) on the
forwarded copy only, so the store keys and tapes keep the agents' request
and replays match as before. Both settings go into NAME.run.txt when they
are not the default.

```
build/microagents/codingbench -mode record -run qwen3-8-27b-error-types-reasoning-off -reasoning off -provider openrouter -upstream https://openrouter.ai/api/v1/chat/completions -model qwen/qwen3.8-27b -api-key-env OPENROUTER_API_KEY -api-key-file KEY_FILE -max-cost-usd 1 -repeats 1 -code-tools run_cx,check -agents femtoclaw,mimiclaw,pi -pi PI_DIR -cx CX -backendstore BACKENDSTORE
build/microagents/codingbench -mode record -run qwen3-8-27b-error-types-reply-16k -max-reply-tokens 16384 ... -max-cost-usd 1.1
build/microagents/codingbench -mode conditions -vary model -run models-qwen-reply-limit-error-types -compare haiku-5-5-error-types,qwen3-6-27b-error-types,qwen3-8-27b-error-types,qwen3-8-27b-error-types-reasoning-off,qwen3-8-27b-error-types-reply-16k -labels 'claude-haiku-5-5|qwen3.6-27b|qwen3.8-27b default|qwen3.8-27b reasoning off|qwen3.8-27b 16384 reply limit'
```

Each new run is one run per task. The 16k run reached its $1.1 limit
before write-script-sum-by-name, so it has 52 of the 53 tasks and the
conditions report compares all five on those 52.

| Condition | Pairs solved of 156 | femtoclaw | mimiclaw | pi | Replies cut at max_tokens | Bench cost |
|---|---|---|---|---|---|---|
| claude-haiku-5-5, 2 runs per task | 145 | 48 | 48 | 49 | | |
| qwen3.6-27b, 1 run | 138 | 47 | 44 | 47 | | |
| qwen3.8-27b default, 2 runs of 2 | 135 | 46 | 44 | 45 | 40 of 1599 replies | $1.5346 |
| qwen3.8-27b reasoning off, 1 run | 136 | 44 | 43 | 49 | 4 of 1447 | $0.9432 |
| qwen3.8-27b 16384 reply limit, 1 run | 147 | 47 | 48 | 52 | 2 of 959 | $1.1295 |

The cut replies are the cause. Reasoning off removes 36 of 40 cuts and the
16k limit removes 38, and the 16k limit is the one that recovers the
write-script tasks, 9 of 15 pairs against 4 for the default and 5 with
reasoning off. Reasoning off alone does not help the score, so the model
needs its reasoning on write-script and mostly lacked room for it, which the
runs suggest and do not prove. The two
bars differ (one run against two of two for the default), and the three
Qwen rows are single runs of a model that varies from run to run. Reports:
[models-qwen-reply-limit-error-types.conditions.md](../codingbench-cx.results/models-qwen-reply-limit-error-types.conditions.md).
Every new tape replays to its recorded verdict for pi, and the port verdict
of femtoclaw and mimiclaw too. Their reference column needs the before
binaries, which were not built.
