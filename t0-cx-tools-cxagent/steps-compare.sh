#!/bin/sh
# steps-compare.sh RUN prints the operations cx-agent and femtoclaw run to
# replay each task of the scripted stub run RUN, which must also be
# recorded as RUN-cx-agent, as a markdown table. CXOPCOUNT names a cx built
# with -tags cxopcount (make cx-opcount builds build/microagents/cx-opcount).
# Steps are exact counts, the same on every run of one build: "old" is the
# expressions the old loop ran, "vm" the instructions vm ran. A turn is the
# whole one-shot replay, from the start of main to its end.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
run=${1:?usage: steps-compare.sh RUN, such as scripted-stub-code-tools}
cx=${CXOPCOUNT:-$root/build/microagents/cx-opcount}
tests=$root/codingbench-cx.test
work=$root/build/microagents/steps-compare
codeTools=$(awk -F'\t' '$1 == "code-tools" { print $2 }' "$tests/$run.run.txt")
tasks=$(awk -F'\t' '$1 == "tasks" { print $2 }' "$tests/$run.run.txt" | tr ',' ' ')

# inboundMessage prints the message of the first inbound record of a tape.
inboundMessage() {
	awk 'BEGIN { FS = "\t" }
	$1 == "inbound" && NF == 4 {
		s = $4; out = ""
		while ((i = index(s, "\\")) > 0) {
			out = out substr(s, 1, i - 1); c = substr(s, i + 1, 1)
			if (c == "n") out = out "\n"; else if (c == "t") out = out "\t"; else if (c == "r") out = out "\r"; else out = out c
			s = substr(s, i + 2)
		}
		printf "%s", out s; exit
	}' "$1"
}

# replaySteps AGENT TAPE TASK EXECUTOR prints the operations of one replay.
replaySteps() {
	rm -rf "${work:?}/run"
	mkdir -p "$work/run/spiffs/sessions"
	cp "$2" "$work/run/tape.txt"
	for f in "$root/codingbench-cx/$3".spiffs+*; do
		[ -e "$f" ] || continue
		name=$(basename "$f" | sed "s/^$3\.spiffs+//" | tr '+' '/')
		mkdir -p "$work/run/spiffs/$(dirname "$name")"
		cp "$f" "$work/run/spiffs/$name"
	done
	message=$(inboundMessage "$work/run/tape.txt")
	(cd "$work/run" && "$cx" --executor="$4" --enable=file,net,osproc,clock "$(sh "$root/t0-cxtui-cx.tools/port-folder.sh" "$1")" ++host-calls=replay ++recording-file=tape.txt ++replay-file-writes=1 "++code-tools-enabled=$codeTools" "++task=$message" > out.txt 2> err.txt) || {
		echo "steps-compare.sh: $1 $3 on $4 failed: $(grep -v '^warning' "$work/run/err.txt" "$work/run/out.txt" | head -1)" >&2
		exit 1
	}
	awk -v e="$4" '$1 == "cxopcount" { print (e == "old") ? $3 : $5 }' "$work/run/err.txt"
}

mkdir -p "$work"
echo "| Task | Rounds | femtoclaw old | cx-agent old | old ratio | femtoclaw vm | cx-agent vm | vm ratio |"
echo "|---|---|---|---|---|---|---|---|"
for task in $tasks; do
	femtoTape=$tests/$run.femtoclaw.$task.tape.txt
	agentTape=$tests/$run-cx-agent.cx-agent.$task.tape.txt
	rounds=$(grep -c '^net-request' "$agentTape")
	fo=$(replaySteps femtoclaw "$femtoTape" "$task" old)
	ao=$(replaySteps cx-agent "$agentTape" "$task" old)
	fv=$(replaySteps femtoclaw "$femtoTape" "$task" vm)
	av=$(replaySteps cx-agent "$agentTape" "$task" vm)
	echo "| $task | $rounds | $fo | $ao | $(awk -v a="$fo" -v b="$ao" 'BEGIN { printf "%.1f", a / b }') | $fv | $av | $(awk -v a="$fv" -v b="$av" 'BEGIN { printf "%.1f", a / b }') |"
done
