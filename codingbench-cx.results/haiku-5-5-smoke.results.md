# Coding benchmark run

Model: anthropic at https://api.anthropic.com/v1/messages, model claude-haiku-5-5
Recorded: 2026-11-29 18:11 UTC
Runs per task: 1, a task counts as solved when 1 of them solve it
Cost: $0.0013 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 2 | 1 | 17695 | 2847 | 373 | 313 | 20.701 | 12.827 | 2712.294 | 334.420 | 3.3 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions |
|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 1 of 1 | 1 of 1 | 0 of 0 | 0 of 0 | 1 of 1 | 0 of 0 | 0 of 0 | 0 of 0 | 0 of 0 |

zclaw is not run: it has no file tools.

summary femtoclaw: solved 1 of 1 tasks; easy 1 of 1, medium 0 of 0, hard 0 of 0; write-program 1 of 1, fix-bug 0 of 0, run-and-debug 0 of 0, organize-files 0 of 0, follow-instructions 0 of 0

Engines of the harnesses in the metrics below: `c-reference` is the C reference core, `cx-old-loop` is the CX port on the old loop of cx, and `cx-wasm` is the same port on the old loop inside cx.wasm under Node. The ports do not lower to the vm or to native, so no vm or cx-llvm time exists for them. These times were measured on 2026-11-29, when this report was written.

## Metrics per harness

This section shows what each harness measured on each task. It is written by `codingbench -mode report`, and every row of it, per round as well, is in [haiku-5-5-smoke.metrics.tsv](haiku-5-5-smoke.metrics.tsv). The charts are in [haiku-5-5-smoke.chart.html](haiku-5-5-smoke.chart.html).

- Encode, decode and network times are measured inside each harness, with clock_gettime in the C references and time.UnixNano in the CX ports. They differ from run to run, so nothing that replay compares holds them.
- Other time is the harness total minus encode, decode and network: tools, files and agent logic. Non-network time is encode, decode and other together. The total starts when the harness starts its agent, so it leaves out the start of cx; wall time in the TSV includes it.
- On cx-wasm the times have a resolution of 1 ms, since time.UnixNano on js/wasm reads the wall clock of Date. A short encode or decode there shows 0 or 1 ms per round.
- Network time of the C reference and of the recording is a real HTTP request through `backendstore post` to a server on the same host, with the start of that process. The CX ports replay their tapes, so their network time is the time to take the reply from the tape. No network is used there.
- A task is tagged network yes when it needs a network tool such as web_search. 0 of the 1 tasks are.

### Pass rate per model, agent and harness

| Model | Agent | Harness | Solved | Rate | easy | medium | hard |
|---|---|---|---|---|---|---|---|
| claude-haiku-5-5 | femtoclaw | c-reference | 1 of 1 | 100% | 1 of 1 | 0 of 0 | 0 of 0 |
| claude-haiku-5-5 | femtoclaw | cx-old-loop | 1 of 1 | 100% | 1 of 1 | 0 of 0 | 0 of 0 |
| claude-haiku-5-5 | femtoclaw | cx-wasm | 1 of 1 | 100% | 1 of 1 | 0 of 0 | 0 of 0 |
| claude-haiku-5-5 | femtoclaw | cx-old-loop (record) | 1 of 1 | 100% | 1 of 1 | 0 of 0 | 0 of 0 |

### Totals per agent, harness and network tag

| Agent | Harness | Network tag | Runs | Rounds | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | c-reference | yes | 0 | | | | | | | | | |
| femtoclaw | c-reference | no | 1 | 2 | 373 | 313 | 0.198 | 0.067 | 10.495 | 5.984 | 5.719 | 16.479 |
| femtoclaw | cx-old-loop | yes | 0 | | | | | | | | | |
| femtoclaw | cx-old-loop | no | 1 | 2 | 373 | 313 | 18.967 | 12.503 | 1.756 | 48.998 | 17.528 | 50.754 |
| femtoclaw | cx-wasm | yes | 0 | | | | | | | | | |
| femtoclaw | cx-wasm | no | 1 | 2 | 373 | 313 | 107.000 | 73.000 | 8.000 | 334.000 | 154.000 | 342.000 |
| femtoclaw | cx-old-loop (record) | yes | 0 | | | | | | | | | |
| femtoclaw | cx-old-loop (record) | no | 1 | 2 | 373 | 313 | 20.701 | 12.827 | 2712.294 | 367.948 | 334.420 | 3080.242 |

### Per task, agent, run and harness

| Task | Network tag | Agent | Run | Harness | Solved | Rounds | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| write-program-hello | no | femtoclaw | 1 | c-reference | yes | 2 | 373 | 313 | 0.198 | 0.067 | 10.495 | 5.984 | 5.719 | 16.479 |
| write-program-hello | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 373 | 313 | 18.967 | 12.503 | 1.756 | 48.998 | 17.528 | 50.754 |
| write-program-hello | no | femtoclaw | 1 | cx-wasm | yes | 2 | 373 | 313 | 107.000 | 73.000 | 8.000 | 334.000 | 154.000 | 342.000 |
| write-program-hello | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 373 | 313 | 20.701 | 12.827 | 2712.294 | 367.948 | 334.420 | 3080.242 |
