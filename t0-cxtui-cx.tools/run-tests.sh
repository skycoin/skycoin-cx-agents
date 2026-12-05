#!/bin/sh
# run-tests.sh runs cx-tui on the PC with the CX interpreter, for each
# micro agent. The TUI replays the agent's replay-determinism tape, typed
# one line per recorded message on its terminal input, then runs the
# squares example with /run. Its output must equal
# t0-cxtui-cx.test/AGENT-replay.expected-output.txt. UPDATE=1 rewrites those.
# cx is $CX, else built from SKYCOIN_CX_DIR, else the version go.mod pins.
set -u
root=$(cd "$(dirname "$0")/.." && pwd)
build=$root/build/microagents
mkdir -p "$build"
export GOWORK=off
if [ -n "${CX:-}" ]; then
	cx=$CX
elif [ -n "${SKYCOIN_CX_DIR:-}" ]; then
	(cd "$SKYCOIN_CX_DIR" && go build -o "$build/cx" .) || exit 1
	cx=$build/cx
else
	(cd "$root" && go build -o "$build/cx" github.com/skycoin/skycoin-cx) || exit 1
	cx=$build/cx
fi

# firstError prints the first line of a cx error log that is not a warning.
firstError() {
	grep -v '^warning' "$1" | grep -m1 . || echo "no message"
}

# resultReport NAME EXIT OUT EXPECTED ERR prints PASS when the run exited 0
# with the expected bytes and FAIL otherwise, which it returns as 1.
resultReport() {
	if [ "$2" -eq 0 ] && cmp -s "$3" "$4"; then
		echo "PASS $1: $(wc -c < "$3") bytes equal to the expected output"
		return 0
	fi
	echo "FAIL $1: exit $2, $(firstError "$5")"
	return 1
}

work=$build/cxtui-test
failed=0
for agent in femtoclaw mimiclaw zclaw cx-agent; do
	run=$work/$agent
	rm -rf "$run"
	sh "$root/t0-cxtui-cx.tools/compose.sh" "$agent" "$run" || exit 1
	cp "$(sh "$root/t0-cxtui-cx.tools/port-folder.sh" "$agent").test/replay-determinism.tape.txt" "$run/tape.txt"
	awk -F'\t' '$1 == "inbound" { print $NF }' "$run/tape.txt" > "$run/typed.txt"
	echo "/run squares.cx.txt" >> "$run/typed.txt"
	expected=$root/t0-cxtui-cx.test/$agent-replay.expected-output.txt
	(cd "$run" && "$cx" --enable=file,net,osproc,compiler,cxir . ++host-calls=replay ++recording-file=tape.txt < typed.txt > out.txt 2> err.txt)
	code=$?
	if [ "${UPDATE:-}" = 1 ] && [ $code -eq 0 ]; then
		cp "$run/out.txt" "$expected"
	fi
	resultReport "cxtui/$agent" $code "$run/out.txt" "$expected" "$run/err.txt" || failed=1
done
exit $failed
