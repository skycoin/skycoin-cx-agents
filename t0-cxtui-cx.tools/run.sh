#!/bin/sh
# run.sh AGENT [++arguments] runs cx-tui with the micro agent AGENT
# (femtoclaw, mimiclaw, zclaw or cx-agent) in this terminal. It puts the agent's port,
# the TUI files and the TUI overrides of t0-cxtui-cx.AGENT in one folder under
# build/cxtui, with the spiffs/ folder the agent writes into, and runs cx there.
# Live by default, the model requests go through backendstore post to BACKEND
# (http://127.0.0.1:18080). Later arguments override the default ones, e.g.
# ++host-calls=replay ++recording-file=FILE. A replay without BACKEND takes the
# model address from the tape, because the agent compares it with each request.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
agent=${1:?usage: run.sh femtoclaw|mimiclaw|zclaw|cx-agent [++arguments]}
shift
[ -d "$root/t0-cxtui-cx.$agent" ] || { echo "run.sh: no agent $agent" >&2; exit 2; }
build=$root/build/microagents
dir=$root/build/cxtui/$agent
export GOWORK=off
[ -x "$build/backendstore" ] || (cd "$root" && go build -o "$build/backendstore" ./microagents-cx.tools)
cx=${CX:-$build/cx}
[ -x "$cx" ] || (cd "$root" && go build -o "$build/cx" github.com/skycoin/skycoin-cx)
sh "$root/t0-cxtui-cx.tools/compose.sh" "$agent" "$dir"
mkdir -p "$dir/spiffs"
cd "$dir"
backend=${BACKEND:-}
if [ -z "$backend" ]; then
	replay=0
	tape=
	for argument in "$@"; do
		case $argument in
		++host-calls=replay) replay=1 ;;
		++recording-file=*) tape=${argument#++recording-file=} ;;
		esac
	done
	if [ "$replay" = 1 ] && [ -f "$tape" ]; then
		backend=$(awk -F'\t' '$1 == "net-request" { sub("/v1/messages$", "", $2); print $2; exit }' "$tape")
	fi
fi
exec "$cx" --enable=file,net,osproc,compiler,cxir . ++host-calls=live ++inbound-file=tui-inbound-none.txt "++host-client-command=$build/backendstore" "++model-backend-url=${backend:-http://127.0.0.1:18080}" "$@"
