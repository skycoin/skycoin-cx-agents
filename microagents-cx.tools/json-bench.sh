#!/bin/sh
# json-bench.sh measures the JSON layer and the hot path string sites of
# zclaw on one recorded test, with json-bench-zclaw.cx. The three claws
# encode each request once and decode each reply once in their tick systems
# (skycoin-cx-agents #17, #18 and #19), so the bench measures the JSON layer
# on the recorded bodies, and json-bench-claw.cx is gone.
#
#   CX=cx CX_OPCOUNT=cx-opcount sh json-bench.sh AGENT TEST [PARTS]
#
# CX_OPCOUNT is cx built with go build -tags cxopcount . in skycoin-cx,
# which prints the steps the old loop ran. Steps of a part are the steps of
# a run with ITERATIONS iterations of it less a run with as many empty
# iterations, divided by ITERATIONS. Wall time is the median of RUNS runs.
# One iteration covers every model round of the test. EXECUTOR picks the
# loop (old by default). Output is one tab separated line per part.
set -eu
agent=$1
test=$2
root=$(cd "$(dirname "$0")/.." && pwd)
case $agent in
zclaw) bench=$root/microagents-cx.tools/json-bench-zclaw.cx
	parts=${3:-build parse system commands memory} ;;
*) echo "json-bench.sh: $agent encodes and decodes once in its tick systems, only zclaw is measured" >&2
	exit 2 ;;
esac
cx=${CX:-cx}
opcount=${CX_OPCOUNT:-}
runs=${RUNS:-5}
iterations=${ITERATIONS:-10}
executor=${EXECUTOR:-old}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
port=$(sh "$root/t0-cxtui-cx.tools/port-folder.sh" "$agent")
cp "$port.test/$test.tape.txt" "$work/tape.txt"
program=$work/program
mkdir "$program"
cp $(ls "$port/"*.cx | grep -v -- '-main\.cx$') "$bench" "$program/"
cp -R "$port/"t[0-9]*-*/ "$program/"
cd "$work"

benchRun() {
	# $1 binary, $2 part, $3 iterations, $4 setup
	"$1" --executor="$executor" --enable=file,net,osproc,clock "$program" ++host-calls=replay ++recording-file=tape.txt "++bench-part=$2" "++bench-iterations=$3" "++bench-setup=$4" 2>&1 | grep -v '^warning'
}
field() {
	tr '\t' '\n' | sed -n "s/^$1=//p" | head -1
}
median() {
	sort -n | awk '{v[NR]=$1} END {print v[int((NR+1)/2)]}'
}
steps() {
	benchRun "$opcount" "$1" "$2" "$3" | sed -n 's/^cxopcount old \([0-9]*\) vm \([0-9]*\)$/\1 \2/p' | awk '{print $1+$2}'
}

shape=$(benchRun "$cx" none 0 1 | grep '^bench	shape' | cut -f3-)
echo "shape	$agent	$test	$shape"
turnWall=$(for r in $(seq "$runs"); do benchRun "$cx" none 0 0 | grep '^bench	turn' | field ns_per_iteration; done | median)
turnSteps=-
[ -z "$opcount" ] || turnSteps=$(steps none 0 0)
echo "turn	$agent	$test	steps=$turnSteps	wall_ns=$turnWall"
baseSteps=0
[ -z "$opcount" ] || baseSteps=$(steps none "$iterations" 1)
for part in $parts; do
	wall=$(for r in $(seq "$runs"); do benchRun "$cx" "$part" "$iterations" 1 | grep "^bench	$part	" | field ns_per_iteration; done | median)
	partSteps=-
	if [ -n "$opcount" ]; then
		partSteps=$(( ($(steps "$part" "$iterations" 1) - baseSteps) / iterations ))
	fi
	echo "part	$agent	$test	$part	steps=$partSteps	wall_ns=$wall"
done
