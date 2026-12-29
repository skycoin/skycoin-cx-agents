# zclaw in CX

A port of the agent of [tnm/zclaw](https://github.com/tnm/zclaw) at commit
`e3ad271244c1f2e01f4df6e81c2bab346e95d1b1` to CX.

zclaw does not share code with femtoclaw. It keeps the
conversation in RAM, stores user memory and settings in NVS, has slash
commands, cooldowns against repeated messages, a rate limiter, retries and
personas. The port shares the host calls, the host call log, the JSON helpers and the
names of the types and functions for the same concepts with the other two.

- [`zclaw-c/`](../zclaw-c) holds the C reference the host harness compiles: the
  upstream files of that commit, and on top of them the date patch, a new
  `n0030-main-date_format.h` and the calls to it, see
  [docs/DateFormat.md](../docs/DateFormat.md). Their upstream folders are part of the file name, with
  a `-` for each `/`, so `test/host/driver/gpio.h` is
  `n0032-test-host-driver-gpio.h`. The n0001- prefix numbers the files in include order, every file
  after the files it includes, and build-reference.sh drops it. The files
  are not split one struct per file, as they are the upstream sources.
- [`t0-zclaw-cx/`](../t0-zclaw-cx) is the CX port, one declaration per
  `N<system><file>-<system>-<object>.cx` file, numbered in import order,
  each system in its own hundred.
- [`t0-zclaw-cx.test/`](../t0-zclaw-cx.test) holds the tests, as flat files
  named after the test. The `tool-`, `pair-` and `chain-` tests are
  generated from `tests.table`, see the
  [main README](../microagents-cx.tools/README.md).
- `t0-zclaw-cx.tools/`, this folder, has the host harness and
  `build-reference.sh`, which rebuilds the upstream tree in `build/` and
  compiles the harness against it.
  The upstream files are the agent sources from `main/` and the host test
  mocks from `test/host/`. The harness drives `agent.c` through its
  `TEST_BUILD` hooks, as upstream `test/host/test_agent.c` does, with the
  upstream mocks for queues, memory and logging. `shim-esp_timer.h`
  replaces the wall clock uptime of `test/host/esp_timer.h` with the
  uptime from the host call log.

## What is ported

`process_message` of `agent.c` with all of its branches except the local
admin commands on the serial console: `/resume`, `/settings`, `/help`,
`/stop`, `/start` with its 30 second cooldown, the 20 second suppression of
a repeated message, the rolling history of 24 messages with orphan tool
results skipped, the rate limiter, three LLM attempts per round, rollback of
the turn on errors, up to five tool rounds, the persona in the system prompt,
and the refusal of `cron_set` in a cron triggered turn. From Telegram the
local admin commands get their refusal, as in C. On the serial console they
drive the hardware, and the port stops with a fatal error.

Twelve tools are ported: `memory_set`, `memory_get`, `memory_delete`,
`set_persona`, `get_persona`, `reset_persona`, `delay`, `get_version`,
`get_health`, `create_tool`, `list_user_tools` and `delete_user_tool`. The
other 16 stay in the tool list sent to the model and answer
`Error: tool '<name>' is not available in the host build` in both the port
and the harness. Every text the C code writes into a fixed buffer is cut to
that buffer in the port as well.

The harness behaves as the upstream mocks do, and the port follows it:

- User tools are `test/host/mock_user_tools.c`: `create_tool` keeps up to 8
  tools, cut to their buffers, and they follow the built-in tools in the
  tool list of the next request. The mock finds none by name, so calling one
  answers `Unknown tool`, and `delete_user_tool` answers `not found`.
- `get_version` and `get_health` take their answers from
  `test/host/mock_system_diag_deps.c`: version `test-version`, clock synced,
  zone `UTC0`, and 0 bytes of heap in a `TEST_BUILD`. `delay` counts the
  delay in `mock_freertos.c`, and no time passes.
- Memory is `test/host/mock_memory.c`, 16 entries with keys of up to 31 bytes
  and values of up to 511 bytes, empty at start.
- `llm.c` is replaced by an `llm_request` that posts the request and keeps
  the status check and the response buffer limit of the real one; backend
  anthropic, model `claude-sonnet-4-6`.
- The uptime of `esp_timer_get_time` is the arrival time of the message and
  does not move while it is processed. The retry delays (`vTaskDelay`) and
  the retry budget therefore take no time.
- Device target is `esp32-family`, as `CONFIG_IDF_TARGET` is not defined in
  a host build, and the rate limiter works in UTC on int32 time, see
  [docs/DateFormat.md](../docs/DateFormat.md).
- `tools_validate_string_input` compares a plain `char` with 0x20. `char` is
  signed on the x86 host, so a memory value with UTF-8 in it is refused as
  an invalid character. The port does the same. On an ESP32 the result
  depends on the signedness of `char` for that target, which is not tested.

Left out: Wi-Fi, Telegram polling, the serial channel task, cron and the
time tools that live beside it, GPIO, I2C, DHT, OTA, `get_diagnostics`,
`memory_list` (it needs the NVS iterator, which the mocks do not have), the
OpenAI, OpenRouter and Ollama formats, the HTTP and TLS diagnostics of
`llm.c`, metrics logging, and Telegram poll pausing. The harness stubs the
left out tools, or renames their handlers away when it builds an upstream
source for the other tools in it. The reply is parsed once into a tree as
cJSON parses it, and the arguments a tool reads are decoded from that tree
then, as the C tool reads the cJSON item, so `delay` gets `valueint`. The
history keeps the input as cJSON prints it and sends it back unchanged, or
`{}` when `history_add` cut it, as C sends what `cJSON_Parse` rejects.

## Host call log

```
inbound	telegram	777	3000000	Hello zclaw
clock	1795431355
net-request	https://api.anthropic.com/v1/messages	{"model":"claude-sonnet-4-6",...}
net-reply	200	{"id":"msg_stub_...",...}
inbound-end
```

An inbound record holds the source (`telegram` or `channel`), the chat id,
the uptime in microseconds and the text. The clock records are the
`time()` reads of the rate limiter, two for each successful round. In live
and record mode `inbound.txt` has one message per line: source, chat id,
uptime in milliseconds and text.

## File mapping

The port is in the system layout of `t0-femtoclaw-cx`:
one hundred per system, its nouns first and its operations after them.
`FILES.txt` says what each file holds. The systems that hold the same
concept as in femtoclaw have their names, and the managed
kinds have their Def, Gid and Mgn types, written by `t0-cx-tools-zclaw`.
zclaw's own systems are the persona, the memory store, the rate limit and
the user tools, and its tick systems answer the slash commands before a
turn asks the model and check the rate limit in the HTTP call.

| Reference file : function | Port files |
|---|---|
| (new) the Gid layout and the type tags of the managed kinds, see t0-cx-tools-zclaw | N001 agent-gid |
| (new) the file system texts and the raw file write | N002 agent-file-system |
| (new) the device the host build models: the target, the GPIO range and mock_system_diag_deps.c : the version | N003 agent-device |
| agent_prompt.c : agent_persona_name, agent_parse_persona_name; tools_persona.c : canonicalize_persona_name | N004 agent-persona |
| test/host/mock_memory.c : memory_get, memory_set, memory_delete; memory_keys.c : memory_keys_is_sensitive; nvs_keys.h, memory_keys.h | N005 agent-memory-store |
| ratelimit.c : the static state, update_time_window | N006 agent-rate-limit |
| messages.h : channel_msg_t, with the uptime; agent_commands.c : agent_is_command and the skip of white space; agent.c : handle_start_command; the user request manager | N007 agent-chat |
| config.h : the backend and model; agent_prompt.c : agent_build_system_prompt, build_gpio_policy_summary, persona_instruction | N008 agent-model |
| user_tools.h : user_tool_t as test/host/mock_user_tools.c keeps it | N009 agent-user-tool |
| tools.h : tool_def_t; builtin_tools.def; tools_common.c : tools_validate_string_input, tools_validate_nvs_key, tools_validate_user_memory_key; the tool call of a reply | N010 agent-builtin-tool |
| json_util.h : conversation_msg_t; agent.c : the history of history_add; the typed request and reply | N011 agent-llm |
| (new) host calls: the host call log, the host call modes and the live model post | N012 agent-host-call |
| (new) the ++clock-override-file values | N013 agent-clock-override |
| (new) the ++name=value arguments | N014 agent-settings |
| (new) the turn and its phase | N015 agent-chat-turn |
| (new) the stop of a replay that no longer matches | N016 agent-execution |
| (new) AgentState, the one state of the run; agent.c : agent_test_reset | N017 agent-state |
| agent.c : send_response, with the harness queues | N018 agent-chat-reply-push |
| (new) the init, setup, load and finish stages | N019 agent-run-stage |
| agent.c : agent_task, xQueueReceive | N020 agent-chat-user-request-take |
| agent.c : process_message, commands and cooldowns; agent_commands.c : agent_is_slash_command, agent_is_cron_trigger_message; local_admin.c : local_admin_is_command | N021 agent-chat-command-answer |
| agent.c : process_message, the round loop and its limit | N022 agent-llm-request-build |
| json_util.c : build_anthropic_request, history_has_prior_tool_use; ratelimit.c : ratelimit_check, ratelimit_record_request; llm.c : llm_request; agent.c : history_rollback_to | N023 agent-llm-http-call |
| json_util.c : json_parse_response, parse_anthropic_response | N024 agent-llm-reply-parse |
| tools.c : tools_execute; tools_memory.c, tools_persona.c, tools_gpio.c : tools_delay_handler, tools_system.c with the host mocks; harness.c : tool stubs; agent.c : process_message, the tool step | N025 agent-builtin-tool-call-run |
| agent.c : process_message, the end of a turn | N026 agent-chat-turn-end-release |
| main.c : app_main, reduced to start and stop | N027 agent-main |

The JSON and date layers that cJSON and date_format.h give the C code are
the t0-text and t0-date modules, identical in the three claws.

## Running the port

```
cx t0-zclaw-cx ++host-calls=replay ++recording-file=tape.txt
cx t0-zclaw-cx ++host-calls=record ++recording-file=tape.txt ++inbound-file=inbound.txt ++host-client-command=backendstore ++model-backend-url=http://127.0.0.1:18080
```
