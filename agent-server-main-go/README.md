# agent-server

`agent-server` runs cx-agent, the default agent, and the reference agents
femtoclaw and zclaw in sandboxes. It is the only program that starts cx and tool processes and the
only one that reads model keys. `agent-server-cli` and the web GUI are two
clients of its HTTP API, and every GUI operation is a CLI command too.

## Quick start

`make server` rebuilds the web GUI with TinyGo first. Without TinyGo,
build the two programs with `go build -o build/agent-server/agent-server
./agent-server-main-go` and the same for `./agent-server-cli-main-go`,
which builds in the committed GUI.

```
make cx server                       # cx at the pinned version, the server with its GUI, the CLI
build/agent-server/agent-server &    # prints the GUI address with the token
C=build/agent-server/agent-server-cli
$C sandbox create work               # a folder for the agent, its /spiffs
# the agent is cx-agent unless -agent names femtoclaw or zclaw
$C run start -sandbox work -follow \
  -message '[[tool write_file {"path":"/spiffs/a.txt","content":"one\ntwo\n"}]]'
$C run list                          # the run id, r-...
$C log RUN -kind file                # the log, with the diff of each write
$C diff RUN                          # what the run changed
$C run send RUN 'hello' -follow      # the next turn of the conversation
$C run llm-request-failed-repeat RUN  # sends the failed LLM request of the last turn again
$C run pause RUN; $C run resume RUN  # holds at the next model request or tool run
$C revert RUN -before run            # the folder as it was before the run
$C replay RUN; $C check RUN          # replay the host call logs; compare old, vm and cx.wasm
```

The backend `stub` answers every request for free with modelstub-go, so all
of the above costs nothing. `[[tool NAME JSON]]`, `[[then]]`, `[[say TEXT]]`
and `[[status N]]` in a message script the stub (see modelstub-go).

`agent-server-cli help` lists every command with the API route it calls.
`-json` prints the API answer as it is.

## A real model

Give a backends file. It names a key file, never a key:

```
backend haiku
provider anthropic
model claude-haiku-5-5
key_file /home/me/.config/anthropic.key
```

`agent-server -backends backends.txt`, then `run start -backend haiku`. The
key file must be mode 0600. The key goes only into the header of the
forwarded request: never into a log, host call log, trace, cache entry, export, API
answer or child environment. Each run has a cost limit (`-max-cost-usd`,
default 1). It is a soft limit. Before each model request the server
compares what the run has spent so far with it, so the request that
crosses the limit is still made and paid for, and the run pauses with
reason `cost_limit` before the next one until
`run resume RUN -max-cost-usd N`.

A backend can hold no key and reach a model through a proxy, such as the
model key service of a skywire visor, which adds the key itself. `proxy`
takes a socks5, socks5h or http URL. The visor's dmsgweb resolves `.dmsg`
names, and PK is the base32 key of the visor that serves the model:

```
backend shared
provider anthropic
model claude-haiku-5-5
upstream http://PK.dmsg:18560/v1/messages
proxy socks5h://127.0.0.1:4445
```

## How a run works

A run is one conversation; each message is one turn, one cx process. The
agent's `++host-client-command` and `++code-tool-command` are this binary in client mode with
a per-turn token, so every model request and every `run_cx` goes through
the server. Turns record a host call log with `++recording-stream=1`, which replays under
plain cx with `++host-calls=replay`.

`-turn-runner in-process` runs each turn inside the server instead, for a
host that cannot start a process. The model requests and code tool calls
are answered in Go by the code the client mode reaches. A stop or a
checkpoint cancels the turn through the stop context cx takes for each
program run. Turns of different runs run at the same time, up to
`-max-runs`, and the host call log is byte for byte the one the process runner
writes.

With `-turn-runner in-process` the server needs no cx binary: without
`-cx` or a cx on PATH it runs the cx built into it, and without `-agents`
or a checkout around it, it writes the cx-agent built into it to
`DATA/agents`. The skywire visor app `agent-server` runs this way.
Without a cx binary the `run_cx` code tool and replays answer an error,
because the turn calling a code tool holds the built in cx until it ends.

- Pause holds the next model request or tool run in the server. A hold past
  `-hold-seconds` (100), a server stop or a crash makes a checkpoint: the
  process ends and spiffs/ goes back to the turn start. Resume runs the turn
  again with `++host-calls=resume` on the host call log it left, so it takes the same path.
- File history (`sandbox create -history off|snapshots|operations`, default
  operations, cap 256 MiB): content addressed versions, a snapshot before
  and after each turn, and the content after each write of the `cx --trace`.
  `revert` goes back to before a run, a turn, a single file op, or any
  snapshot, and removes the empty folders that the `mkdir` tool made since. History
  off does no work at all.
- Model cache: the 200 replies under the SHA-256 of provider, endpoint,
  model, reply limit, reasoning and the exact request. `-cache use` (default),
  `refresh` or `off`.
- `replay` and `check` run the host call logs again from the start snapshots in a
  scratch folder and compare exit code, output, the host call log read through, the
  rebuilt tree and the chain of file writes.
- `export` writes a tar with a manifest of hashes; `import` checks it.
- Images: `run start -image /spiffs/a.png,...` and `run send -image ...`
  attach sandbox images to the message. The agent sends only the paths;
  the server reads the files when it answers the model request, and the
  host call log and the trace name each image by its SHA-256. A replay is refused
  when an image of the start snapshot differs from the host call log.

## A plugin loop

cx-agent is a CX program, and with `-code-tools run_cx` it runs other CX
programs, so it can write a plugin in its sandbox, run it, read what it
printed, change it and run it again. A `run_cx` program runs in a copy of
/spiffs and its writes are discarded, so a plugin that keeps state prints
it, and the agent saves it to a file the next version reads. The test
`TestIntegrationCxAgentPluginLoop` drives this loop on the stub model and
replays it from the host call logs. Loading and reloading a plugin inside a running
program, with its objects kept, is the design in
skycoin/skycoin-cx docs/RuntimeModules.md and is not built yet.

## From another agent

`agent-server-cli mcp` serves the API over the Model Context Protocol on
stdin and stdout, so a coding agent such as Crush can run CX agents. The
tools are `agent_list`, `backend_list`, `sandbox_create`, `sandbox_list`,
`file_list`, `file_read`, `run_start`, `run_send`, `run_show`, `run_list`,
`run_diff` and `run_stop`. `run_start` (cx-agent unless `agent` names
another, with the `run_cx` code tool) and `run_send` wait for the turn and
return its answer. `agent-server-cli mcp -listen 127.0.0.1:18091` serves the
same tools over HTTP at `/mcp` instead, for an agent on another machine, such
as Crush in the skywire wasm desk through `skywire cli serve`. In `crush.json`:

```json
{
  "mcp": {
    "cx-agent-server": {"type": "stdio", "command": "agent-server-cli", "args": ["mcp"], "timeout": 600}
  }
}
```

## Data and security

DATA is `-data`, default `~/.local/share/agent-server`, mode 0700. It holds
`api.token` (0600), the sandboxes, runs, snapshots, file versions, checks and
the cache. Tapes, logs and exports hold every request, reply and file the
agent read, so treat them like the data itself.

The server listens on 127.0.0.1:18090; another address needs
`-listen-public`. Every API request needs `Authorization: Bearer TOKEN`, a
loopback or listen Host, and an Origin that is the server itself or one of
`-allow-origin`. For remote use, forward the port (a skywire forward or an
SSH tunnel). The GUI is served at `/` and takes the token from
`#token=...`, which it moves to the tab's sessionStorage.

## Not built yet

- Memory backing (`sandbox create -backing memory`, T58l) is refused with
  `backing_unsupported`. It needs cx to load a folder into its ram disk at
  start and write it back at the end (`--file-system=memory` starts empty).
- The cx record (`--record`, T55c) and policies (`--policy`, `--profile`,
  T55d): the server uses each flag as soon as `cx --help` shows it (see
  `server`, `cx features`). Until then every profile maps to
  `--enable=file,net,osproc,clock`, so `-profile test` is recorded but grants
  the same libraries as `desktop`. A policy is refused with
  `policy_refused`, at sandbox create and at run start, because the server
  could not enforce it.
- zclaw keeps its memory in RAM, so its turns do not carry over between
  processes; femtoclaw keeps the conversation in spiffs/
