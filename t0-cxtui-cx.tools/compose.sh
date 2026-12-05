#!/bin/sh
# compose.sh AGENT DIR puts the cx-tui build of the micro agent AGENT in DIR:
# the agent's port, the TUI files, the TUI overrides of t0-cxtui-cx.AGENT over
# the port's files of the same name, the empty inbound file and the example
# programs. The app bundle builds the same file set with [include] and
# [override], plus the phone overrides of the .app folder of the port.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
agent=${1:?usage: compose.sh femtoclaw|mimiclaw|zclaw|cx-agent DIR}
dir=${2:?usage: compose.sh femtoclaw|mimiclaw|zclaw|cx-agent DIR}
[ -d "$root/t0-cxtui-cx.$agent" ] || { echo "compose.sh: no agent $agent" >&2; exit 2; }
port=$(sh "$root/t0-cxtui-cx.tools/port-folder.sh" "$agent")
mkdir -p "$dir"
rm -f "$dir"/*.cx
cp "$port/"*.cx "$root/t0-cxtui-cx/"*.cx "$dir/"
# A module folder of the port, such as t0-cx-agent-cx/t0-text, is copied whole:
# cx loads it as its own package.
rm -rf "$dir"/t[0-9]*-*
for module in "$port"/t[0-9]*-*/; do
	if [ -d "$module" ]; then
		cp -R "$module" "$dir/"
	fi
done
cp "$root/t0-cxtui-cx.$agent/"*.cx "$dir/"
cp "$root/t0-cxtui-cx/tui-inbound-none.txt" "$root/t0-cxtui-cx.programs/"*.cx.txt "$dir/"
