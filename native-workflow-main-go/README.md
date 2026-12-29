# Native CX agents in a vision-guided host workflow

Use cx-agent to read and edit a small set of files, then let a host program build
the output, capture pictures, and start the next role. This works with an
OpenAI-compatible vision endpoint through `backendstore`; it does not require
agent-server, the web GUI, TinyGo, or a browser.

This example provides the **one-role launcher**, not a renderer or a complete
benchmark. A renderer, application-specific build API, reference images, and
role prompts are supplied by the caller. The host-loop contract below explains
how to connect them.

## Version and prerequisites

- Build the pinned native runtime and tools with `make cx tools workflow` from the repo
  root, using the Go version in `go.mod` on macOS or Linux. The launcher uses only
  the Go standard library; Python is not required.
- The live workflow behind this guide used revision
  `a1623eb839ca4b788cfbfc091aba4fe85be7702d`, including the image-root and provider
  redirect hardening in [PR #62](https://github.com/skycoin/skycoin-cx-agents/pull/62).
  That hardening was merged as `1f08b00ec85812d1e78bf8e2cdd2f2e552f07a2b`.
  Use a revision containing it for credentialed/image runs. This documentation
  change does not certify the repository's supply chain.
- The endpoint must support images and function/tool calls. A model's display
  name alone does not establish its actual checkpoint or vision configuration.
- Use a full completion endpoint, such as
  `http://127.0.0.1:8000/v1/chat/completions`, not just the server's base URL.

The provider key belongs to `backendstore`. It is not part of a task, prompt,
image, host call log, or agent subprocess environment.

## Run one fresh role

Stage only the files this role may see. This example asks for a visual inventory;
replace the prompt with a maker's instructions when connecting a build system.

```sh
make cx tools workflow
mkdir -p build/vision-inputs
cp /path/to/reference.png build/vision-inputs/reference.png
cat > build/vision-prompt.txt <<'EOF'
Inspect the attached reference image. Write /spiffs/observations.txt with five
concrete visible features, including the main parts and their relative placement.
Do not invent exact dimensions. Then reply DONE.
EOF

# Set these to the model ID and endpoint from your inference service.
export VISION_MODEL='your-vision-model-id'
export VISION_UPSTREAM='http://127.0.0.1:8000/v1/chat/completions'
# Load OPENAI_API_KEY using your normal credential mechanism; do not put it here.
./build/microagents/cx-role \
  --work build/vision-run-001 \
  --input-directory build/vision-inputs \
  --prompt build/vision-prompt.txt \
  --image reference.png \
  --model "$VISION_MODEL" \
  --upstream "$VISION_UPSTREAM"

cat build/vision-run-001/spiffs/observations.txt
cat build/vision-run-001/transcript.txt
```

For an unauthenticated local server, explicitly pass `--api-key-env ''`. For a
different credential variable, pass its **name**, never its value. `--provider`
also accepts `anthropic` and `openrouter`; supply the corresponding full endpoint.
There is no automatic model/provider fallback.

`cx-role` finds the repository above its executable or current directory; pass
`--repository /absolute/path/to/skycoin-cx-agents` when installed elsewhere.
This replaces the former `native-workflow-python/role_run.py`: the flags and
artifact names are retained. The separate application-specific Python experiments
are not part of this launcher port.

The work directory must not already exist. Use another one for each role call,
including a retry. Inputs are copied into `<work>/spiffs`; input symlinks are
rejected, as are sockets, pipes, and other nonregular files. Keep the work
directory outside the input directory. Repeat `--image` in presentation order,
using paths relative to the staged input directory. For example:

```sh
# Add these to the command above after staging these files:
# --image reference.png --image a.png --image b.png
```

The launcher starts a loopback-only proxy with memoization disabled, runs a new
CX process, records its calls, and shuts down the agent/proxy on completion,
timeout, or cancellation (Ctrl-C/SIGTERM), including their child processes.
`--timeout` defaults to 1800 seconds for CX, after proxy startup (which has its own
10-second limit). Exit codes are 124 for a role timeout, 130 for cancellation
during the role, or the native agent's exit code. A created work directory retains
`run.json` even on failure, with an additional `status` field (`finished`, `failed`,
`timeout`, or `cancelled`); `finished` means the process exited, so check `exit_code`
as well. A failed launch may have only some of the artifacts listed below.
It leaves all work files for inspection. It does not enable `run_cx`
or `check`; the model can edit files but does not execute the generated script.
The host chooses when and where to execute it.

The essential native arguments are:

```text
cx --enable=file,net,osproc,clock --heap-max=256M --sandbox=<work> <repo>/t0-cx-agent-cx
  ++task=<task text>
  ++model-name=<model>
  ++model-backend-url=http://127.0.0.1:<proxy port>
  ++host-client-command=<absolute path to backendstore>
  ++host-calls=record
  ++recording-file=tape.txt
  ++transcript-file=transcript.txt
  ++round-timings-file=timings.txt
  ++image-paths=/spiffs/reference.png,/spiffs/a.png,/spiffs/b.png
```

Both the process working directory and `--sandbox` are `<work>`. Agent paths such
as `/spiffs/build.lua` refer to `<work>/spiffs/build.lua`. The posting helper also
resolves image references from that working directory. Setting only `--sandbox`
while launching from the repository root can therefore break image resolution.
Use absolute executable/source paths; the launcher handles this.

`--max-tokens` controls the proxy's reply-token override (default 16000 here).
The native host call log can still show the agent's original request limit: the override
is applied at forwarding time. Sampling settings are not exposed by this launcher;
record the actual serving settings separately. A token limit is not a dollar cap.

## Host-owned maker / rater / mentor / judge loop

Each call starts with empty conversation state. The host copies selected files
into a new role sandbox; files, not a continuing chat, carry the useful history.

| Role | Inputs | Output |
| --- | --- | --- |
| Maker | Reference, build API instructions, dimensions; later champion script, report, views, advice, private notes | `build.lua`, updated notes |
| Rater | Reference and current build views | Defects and measurements; no fixes |
| Mentor | Champion script, report, defects, views, prior advice/outcomes, successful lessons | At most three concrete edits |
| Judge | Reference plus anonymous candidate views only | Winner or tie, with visible evidence |

The build API should be bounded and specific to the application. For a voxel
workflow, the host can execute a generated script inside an environment that
exposes only approved shape/material functions. Giving the model a file-writing
tool does not by itself make generated Lua safe to execute in an unrestricted
engine environment.

The host does the following after a maker call:

1. Check that the expected script exists and, for an edit, actually changed.
   Exit code zero alone is not task completion.
2. Execute it through the application's build adapter. Save the build report and
   measured bounds; check the engine's error channel.
3. Capture fixed, fit-to-object views. Serialize captures when the renderer has
   one shared camera. Use the same view conventions for both candidates.
4. Run the rater in a fresh sandbox. Keep its score for diagnostics, not selection.
5. Compare the challenger to the champion in both presentation orders, mapping
   labels back to the physical builds before aggregating votes.
6. Preserve every candidate and its evidence. Save the application's scene after
   each batch. Advance the champion only on a valid comparison.

For Virtual Matter, the host can create/select a world with the CLI and drive
its own build/capture adapter through `run-lua`, `errors`, and `screenshot`:

```sh
npx -y virtualmatter@latest make 'CX experiment' ./world --track master
```

Read the generated world's `AGENTS.md` for its current engine API. In the tested
voxel setup, a local `stage.py` plus a restricted shape kit provided the build
adapter. Those project-specific files and reference assets are not included here.
Do not push persistent Lua source files during a live generation loop if doing so
resets the world's Lua state. Give every round a separate scene location/name,
and save both voxel resources and hierarchy, not just screenshots.
Reuse the same world for subsequent experiments: allocate another labelled row,
with columns for rounds. Keep the model/configuration, outcome, champion, and
stop reason in an inspectable panel. Hide experiment labels during judge captures
and restore them in a `finally` block so they cannot reveal which build is newer.

## Calibrate the judge before using a plateau as evidence

A judge can prefer the last candidate and invent plausible reasons. Two swapped
readings then produce a 1-1 split every round. Counting three such splits as a
plateau can stop improvement without establishing that quality stopped improving.

A useful calibration set includes:

- Byte-identical candidates: expected `TIE`.
- An intact object versus the same object missing a major part, against an intact
  reference: expected intact object, in either order.
- A candidate that exactly matches a rendered reference versus a different build.
- Close real candidates, repeated with physical order and label assignment varied
  independently. Put label Y first in some trials to separate letter preference
  from last-position preference.
- A direct API replay of the exact request forwarded by `backendstore`, including
  the system prompt and sampling settings. Audit image hashes, MIME types, counts,
  and order after expansion/translation, without logging authorization headers.

In one 60-judgment experiment on a Qwen-labelled vision endpoint:

| Configuration | Known-answer checks | Consistent close-pair order swaps |
| --- | --- | --- |
| Grouped images, CX path | 5/6 | 1/1 |
| Byte-identical direct API replays | 4/6 | 1/1 |
| Explicit adjacent labels, observations first, one view per candidate | 8/8 | 2/2 |
| Same clearer format, two views per candidate | 8/8 | 0/2 |
| One-view confirmation on a different control object and another candidate pair | 12/12 | 4/4 |

The matched transport calls removed unrelated agent tools and requested temperature
zero/top-p one on both paths. Identical requests still sometimes received different
verdicts. The clearer format also used a short judge-specific system prompt. Thus
this was a test of configurations, not proof that one isolated prompt change caused
the improvement. The sample is small, the endpoint alias does not identify its
actual checkpoint, and a one-view judge can miss defects visible from another side.
These are reproduction notes, not a general model ranking or a guaranteed recipe.

A subsequent fresh locker build passed its first comparison but failed order
consistency on the next challenger, including a complete relabelled retry pair.
The host stopped the remaining queue as `JUDGE_UNRELIABLE`. Passing the small
calibration set therefore did not establish reliable judging on new props; keep
the order-consistency check active throughout the real generation loop.

The native launcher's `++image-paths` attaches a grouped sequence of images. The
clearer calibrated judge above was a separate **host-side direct API call** with
interleaved text labels, not a feature added to CX by this launcher:

```text
text: REFERENCE
image: reference
text: Candidate X, front-left view
image: candidate X
text: Candidate Y, front-left view
image: candidate Y
text: Compare proportions/outline, parts/placement, colours/materials, then detail.
      Ignore background, lighting and voxel stair-stepping. If visually identical,
      return TIE. Give one short observation per candidate before WINNER and WHY.
```

Keep the maker in CX while calibrating or changing this host-side judge. Use the
same model if the experiment is intended to be single-model; another provider is
not needed to run these controls. Do not merely repeat a biased judge more times
and assume a majority vote fixes it.

### A stopping policy that distinguishes uncertainty from a plateau

For a revised championship loop:

```text
compare challenger and champion in both orders
if the physical winner agrees (or both return TIE):
    challenger wins -> promote; consecutive_nonwins = 0
    champion wins or consistent tie -> consecutive_nonwins += 1
else:
    mark INCONCLUSIVE; retry one complete swapped pair with relabelled candidates
    if still inconsistent -> stop with JUDGE_UNRELIABLE
    do not increment the quality-plateau counter for the inconclusive pair
stop on three consecutive consistent non-wins -> PLATEAU
```

Keep model/build errors, budget exhaustion, round limits, and unreliable judging
as distinct stop reasons. Put a bounded retry policy on model calls. Declare the
spend limit before a batch when prices are available; otherwise report unknown
cost and enforce the agreed call/round constraints rather than claiming it was free.

### Recovery with pointwise and physical checks

A follow-up used the same Qwen-labelled endpoint for every model role. It replaced
X/Y selection with independent `PASS`, `FAIL`, or `UNCERTAIN` readings of fixed
criteria, repeated three times on identical images. A candidate gained only if it
fixed at least one resolved criterion without regressing another. Mixed tradeoffs
and inconsistent readings stopped the loop instead of advancing the plateau
counter. The free-form rater score still did not select winners.

This reduced some failures but did not make visual judgments trustworthy:

- A broad checklist passed its first-view gate and failed its second-view gate.
- Close-ups passed six known four-versus-five vent-count readings, but a compound
  pitcher criterion consistently called a closed cap open.
- Atomic questions with positive/negative controls passed all 24 known-answer
  readings. Fresh generated candidates nevertheless produced contradictions
  about the same pitcher opening, bench division, and shelf height.

The next configuration measured those physical predicates in the actual voxel
scene. Six positive/negative controls qualified the measurements before they were
used for selection. Source inspection located the features; ray hits on built
geometry supplied the evidence. Unsupported shapes, missing probes, and boundary
measurements remained uncertain. Physical rules replaced the relevant visual
predicates for **every** candidate, including candidates where Qwen consistently
gave the wrong answer. All other judgments remained Qwen calls.

That hybrid loop obtained a verified improvement: the mentor described an interior
cavity cut, the maker applied it, and measured pitcher depth changed from zero to
more than 3 cm. No model geometry was manually repaired. This demonstrates that a
native CX/Qwen loop can make and verify a constrained physical correction; it does
not establish reliable open-ended visual optimization. An independent inspection
also found a substantial tabletop gap that the visual checklist repeatedly passed.

A separately qualified revision added physical tabletop coverage at the task's
specified dimensions, using complete-surface and narrow-strip controls. It also
repaired host memory: the mentor now received prior **advice as well as outcomes**,
and only the effective checklist rather than contradictory superseded readings.
The next Qwen mentor identified a plank-spacing bug, and the maker rebuilt the
missing surface. This illustrates why evaluator coverage and useful edit history
must be checked before interpreting repeated nonwins as a model's quality limit.
Preserve earlier states when changing this configuration; do not relabel their
results as successful runs of the revised method.

In that revision, the table retained the repaired build after three resolved
nonwins. The locker run instead stopped `UNRESOLVED`: repeated readings disagreed
about its helmet while its digits still failed. That reading did not advance the
plateau counter. The recovery therefore demonstrated a constrained improvement
loop, not reliable visual judging across all tested props.

For application-specific physical predicates, validate the measurements on known
good and bad fixtures, freeze tolerances before the generation run, and retain raw
visual readings separately from the effective verdict. Give the mentor a concise
effective checklist and relevant physical evidence; contradictory superseded
readings can distract it. Do not silently add criteria or change thresholds until
a run appears to pass. Preserve the failed configuration and qualify the next one
separately. A three-nonwin stop under a coarse checklist is an
`EVALUATOR_RESOLUTION_PLATEAU`, not proof that visual quality has stopped improving.

These are application-specific host policies, not features of `cx-role`.
Passing synthetic controls is necessary evidence but does not establish that the
judge generalizes to new generated geometry. Record the actual served checkpoint,
vision processor, quantization, prompt template, and sampling settings when the
inference operator makes them available; an endpoint alias alone is insufficient.
Include failed edits and their reasons in the mentor's history, and detect exact
repeated candidates. Repeating an unsuccessful edit because the host omitted its
history is evidence of a search defect, not three independent quality comparisons.

## Evidence and local verification

Each launch writes `spiffs/`, `tape.txt`, `transcript.txt`, `timings.txt`, stdout,
stderr, the proxy log/address, and `run.json`. Host call logs record image digests, not a
portable copy of image bytes: preserve the corresponding input files as well.
Treat prompts and transcripts as private experiment artifacts; inspect/redact them
before publishing. Record the repo revision, native binary hashes, model/serving
configuration, role prompts, images, votes, elapsed time, token usage, and stop reason.

Run the local smoke test after building:

```sh
go test -race -v ./native-workflow-main-go
```

Build `make cx tools` first: native integration cases skip if either executable
is missing. `make test-go` builds both prerequisites before running the module
tests, so CI exercises the native launcher too. The launcher tests use a loopback fake provider, not a paid model. They check
ordered image expansion, provider authentication, native file-tool execution, recordings, proxy shutdown,
timeout/cancellation and descendant cleanup, refusal to overwrite a run,
rejection of symlink/nonregular inputs and unsafe image paths, and exclusion of
provider credentials from the agent environment and saved artifacts. They do not assess
vision-model quality or reproduce an application-specific scene benchmark.
