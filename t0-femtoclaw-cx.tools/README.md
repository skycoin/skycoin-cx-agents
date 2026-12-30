# femtoclaw in CX

A port of the agent core of
[manjunathshiva/femtoclaw](https://github.com/manjunathshiva/femtoclaw) at
commit `389effb450e4db2d2806af5c78010f4b38c114ad` to CX. femtoclaw is forked
from [memovai/mimiclaw](https://github.com/memovai/mimiclaw).

- [`femtoclaw-c/`](../femtoclaw-c) holds the C reference the host harness compiles: the
  upstream files of that commit, and on top of them the date patch, a new
  `n0013-main-date_format.h` and the calls to it, see
  [docs/DateFormat.md](../docs/DateFormat.md). Their upstream folders are part of the file name, with
  a `-` for each `/`, so `main/agent/agent_loop.c` is
  `n0008-main-agent-agent_loop.c`. The n0001- prefix numbers the files in include order, every file
  after the files it includes, and build-reference.sh drops it. The files
  are not split one struct per file, as they are the upstream sources.
- [`t0-femtoclaw-cx/`](../t0-femtoclaw-cx) is the CX port, one declaration per
  `N<system><file>-<system>-<object>.cx` file, numbered in import order,
  each system in its own hundred.
- [`t0-femtoclaw-cx.test/`](../t0-femtoclaw-cx.test) holds the tests, as flat files
  named after the test. The `tool-`, `pair-` and `chain-` tests are
  generated from `tests.table`, see the
  [main README](../microagents-cx.tools/README.md).
- `t0-femtoclaw-cx.tools/`, this folder, has the host harness and
  `build-reference.sh`, which rebuilds the upstream tree in `build/` and
  compiles the harness against it.
  `harness.c` feeds the reference inbound messages and clock reads from a
  host call log, maps `/spiffs/` to the working directory, sends model requests to
  the backend store and prints outbound messages. The `shim-` headers stand
  in for ESP-IDF and FreeRTOS.

## What is ported

The Anthropic provider path of the agent loop: build the system prompt from
SOUL.md, USER.md, MEMORY.md and the daily notes of the last three days, load
the chat session, call the model with the tool list, run the tools it asks
for, loop until a final answer, save the session and send the reply, with
the skill summary of `skills/` in the system prompt. Six tools are ported:
`get_current_time`, `read_file`, `write_file`, `edit_file`, `list_dir` and
`send_message`. The other five (`web_search`, the three cron tools and
`gpio_control`) stay registered, so the tool list sent to the model is the
reference one, and return
`Error: tool '<name>' is not available in the host build` in both the port
and the harness.

The port has one tool the C agent does not have. `mkdir` makes one directory
whose parent exists, and `write_file` answers with the reason of Linux when the
directory is missing. `++mkdir-tool-enabled=0` leaves both out, which the
comparisons with the C agent use. The host call log of a run with `mkdir`
begins with the line `recording-format`, tab, `2`. A log without that line
replays with the tools and texts of the C agent.

The port cuts where C cuts, and reports each cut in `port-report.txt`: the
channel and chat id of `femto_msg_t`, the id and name of a tool call in
`llm_tool_call_t`, MEMORY.md and the recent notes at the 4 KB of `mem_buf`
and `recent_buf`, a session line at the 2047 bytes `fgets` reads, the
history at its 32 KB buffer (C then sends no history), and the skill
summary at 2 KB.

SPIFFS has no directories, only file names with slashes in them, and
`list_dir` and the skill summary read it with `opendir("/spiffs")`. The
harness shims `opendir` and `readdir` to list every file below `spiffs/` by
its relative path in byte order, and the port's `dir-list` host call lists the
same way, both through `backendstore listdir`. A device lists in SPIFFS
order, which is not covered.

Left out: Wi-Fi, Telegram, WebSocket, GPIO, display and button drivers, the
OpenAI provider path, the HTTP CONNECT proxy, NVS, payload logging, the
FreeRTOS task setup, the cron_add input patch (it only changes what cron_add
receives), the HTTP Date fallback of `get_current_time`, and three of the fixed C
buffers: the 16 KB system prompt, the 8 KB tool output and the listing
buffer of `list_dir`.
Every date is written in one format, `yymmdd` and `yymmdd hhmmss` in UTC on
int32 time, see [docs/DateFormat.md](../docs/DateFormat.md).

## File mapping

The port is in the system layout of `t0-cx-agent-cx`: one hundred per
system, its nouns first and its operations after them. `FILES.txt` says
what each file holds.

| Reference file : function | Port files |
|---|---|
| (new) the Gid layout and the type tags of the managed kinds, see t0-cx-tools-femtoclaw | N001 agent-gid |
| (new) the file system texts; femto_config.h paths and mem_buf of agent/context_builder.c | N002 agent-file-system |
| femto_config.h : the target chip | N003 agent-device-target |
| bus/message_bus.h : femto_msg_t, the channel names; the user request manager | N004 agent-chat |
| llm/llm_proxy.c : llm_api_url, run once at start; the system prompt head; agent/agent_loop.c : append_turn_context_prompt | N005 agent-model |
| skills/skill_loader.c : extract_title, extract_description, and fgets into a fixed buffer | N006 agent-skill |
| memory/session_mgr.c : session_get_history_json | N007 agent-session |
| tools/tool_registry.h : femto_tool_t; tools/tool_registry.c : tool_registry_init; llm/llm_proxy.h : llm_tool_call_t | N008 agent-builtin-tool |
| llm/llm_proxy.h : llm_response_t; the typed request, reply and conversation | N009 agent-llm |
| (new) host calls: the host call log, the host call modes and the live file listing, model post and code tool run | N010 agent-host-call |
| (new) the ++clock-override-file values | N011 agent-clock-override |
| (new) the ++name=value arguments; harness.c : code_tool_enabled | N012 agent-settings |
| (new) the turn and its phase | N013 agent-chat-turn |
| agent/agent_loop.c : the error and status replies; the stop of a replay that no longer matches | N014 agent-execution |
| (new) AgentState, the one state of the run | N015 agent-state |
| harness.c : message_bus_push_outbound | N016 agent-chat-reply-push |
| (new) the init, setup, load and finish stages | N017 agent-run-stage |
| bus/message_bus.c : message_bus_pop_inbound | N018 agent-chat-user-request-take-system-update |
| agent/context_builder.c : context_build_system_prompt; memory/memory_store.c; memory/session_mgr.c; skills/skill_loader.c : skill_loader_build_summary | N019 agent-llm-instructions-build-system-update |
| llm/llm_proxy.c : llm_chat_tools, the request | N020 agent-llm-request-build-system-update |
| llm/llm_proxy.c : llm_chat_tools, the body and the HTTP call | N021 agent-llm-http-call-system-update |
| llm/llm_proxy.c : llm_chat_tools, response parsing | N022 agent-llm-reply-parse-system-update |
| tools/tool_registry.c : tool_registry_execute; tools/tool_files.c; tools/tool_get_time.c; tools/tool_send_message.c; harness.c : tool stubs | N023 agent-builtin-tool-call-run-system-update |
| agent/agent_loop.c : the end of a turn; memory/session_mgr.c : session_append | N024 agent-chat-turn-end-system-update |
| main/femto.c : app_main; agent/agent_loop.c : agent_loop_task | N025 agent-main |
| cJSON and date_format.h, shared with zclaw | the t0-text and t0-date modules |

## Running the port

```
cx t0-femtoclaw-cx ++host-calls=replay ++recording-file=tape.txt
cx t0-femtoclaw-cx ++host-calls=record ++recording-file=tape.txt ++inbound-file=inbound.txt ++host-client-command=backendstore ++model-backend-url=http://127.0.0.1:18080
```

Run it in the directory that holds `spiffs/`, since CX confines file access
to the working directory. `inbound.txt` has one message per line as channel,
chat id and content separated by tabs, with `\n`, `\t` and `\\` escapes.
`live` mode is `record` without the host call log.
