#!/bin/sh
# port-folder.sh AGENT prints the folder of the CX port of AGENT: NAME-cx,
# or tN-NAME-cx for a project folder that carries its tier, such as
# t0-cx-agent-cx (skycoin-cx-agents #16).
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
agent=${1:?usage: port-folder.sh AGENT}
for folder in "$root"/t[0-9]*-"$agent"-cx; do
	if [ -d "$folder" ]; then
		echo "$folder"
		exit 0
	fi
done
echo "$root/$agent-cx"
