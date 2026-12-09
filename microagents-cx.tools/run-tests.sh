#!/bin/sh
# run-tests.sh builds cx and the Go tools of the rig into build/microagents
# and runs every test with run-tests.cx, the test runner in CX. The runner
# reads no environment, so this script turns CC, CX, CX_WASM and TESTS into
# its ++cc, ++cx, ++cx-wasm and ++tests arguments.
#
# cx comes from $CX when set, else it is built from the skycoin-cx checkout
# in $SKYCOIN_CX_DIR, else from the skycoin-cx version go.mod pins.
# CX=microagents-cx.tools/cx-wasm.sh with CX_WASM=/path/to/cx.wasm tests
# cx.wasm, and the runner itself then runs on build/microagents/cx, since
# js/wasm cannot start a process. The C references need a C compiler (CC)
# and libcjson. TESTS runs only the tests whose name starts with it, for
# example TESTS=zclaw/pair-.
#
# This part is shell because cx has to be built before a CX program runs.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
build=$root/build/microagents
mkdir -p "$build"
export GOWORK=off

(cd "$root" && go build -o "$build/backendstore" ./microagents-cx.tools)
for tool in testgen portlayout codingbench; do
	cp "$build/backendstore" "$build/$tool"
done

runner=${CX:-}
if [ -z "$runner" ] || [ -n "${CX_WASM:-}" ]; then
	if [ -n "${SKYCOIN_CX_DIR:-}" ]; then
		(cd "$SKYCOIN_CX_DIR" && go build -o "$build/cx" .)
	else
		(cd "$root" && go build -o "$build/cx" github.com/skycoin/skycoin-cx)
	fi
	runner=$build/cx
fi
case $runner in /*) ;; */*) runner=$(pwd)/$runner ;; esac
cx=${CX:-$build/cx}
case $cx in /*) ;; */*) cx=$(pwd)/$cx ;; esac
if [ -n "${CX_WASM:-}" ]; then
	case $CX_WASM in /*) ;; */*) CX_WASM=$(pwd)/$CX_WASM ;; esac
	export CX_WASM
	set -- ++cx-wasm=1
else
	set --
fi

cd "$root"
status=0
"$runner" --enable=file,osproc,clock microagents-cx.tools/run-tests.cx microagents-cx.tools/run-tests-files.cx microagents-cx.tools/run-tests-commands.cx "++cx=$cx" "++cc=${CC:-cc}" "++tests=${TESTS:-}" "$@" 2> "$build/run-tests-stderr.txt" || status=$?
[ "$status" -eq 0 ] || grep -v '^warning' "$build/run-tests-stderr.txt" >&2 || true
exit "$status"
