#!/bin/sh
# reload-tests.sh is the equivalence test of the layered plugin test (#79).
# One game, the moves of autoplay-seed-11, is stopped after turn $turns and
# the state of every module and the registry are saved. Each change in
# t0-tetris-cx.test/changes is then applied to the program and the game is
# reloaded from the saved state twice, from the same start:
#   R1  ++resume=tree, the whole tree reload, the baseline: every module is
#       unloaded and loaded again
#   R2  ++resume=peel, tree peeling: only the affected set is unloaded and
#       loaded, the other modules keep their state
# R0, the control, is the game with no change and no reload, and equals the
# output of the Go reference. For a change that loads, R1 and R2 must print
# the same bytes and save the same state and registry at the end, and the
# change's expected.txt gives the affected set, the version of every module,
# and whether the output stays that of R0. A refused change must be refused
# by both, leave the saved state as it was, and the game must then go on
# from it unchanged, as in R0.
set -u
root=$(cd "$(dirname "$0")/.." && pwd)
build=$root/build/microagents
mkdir -p "$build"
export GOWORK=off
if [ -n "${CX:-}" ]; then
	cx=$CX
else
	if [ -n "${SKYCOIN_CX_DIR:-}" ]; then
		printf "go %s\n\nuse (\n\t%s\n\t%s\n)\n" "$(awk '$1 == "go" { print $2 }' "$root/go.mod")" "$root" "$SKYCOIN_CX_DIR" > "$build/cx-tetris.work"
		export GOWORK=$build/cx-tetris.work
	fi
	(cd "$root" && go build -o "$build/cx-tetris" ./t0-cx-tools-cxtetris) || exit 1
	cx=$build/cx-tetris
fi
enable=--enable=file,cipher,tcell,clock
turns=100
game=autoplay-seed-11
reference=$root/t0-tetris-cx.test/$game.expected-output.txt
work=$build/tetris-reload
rm -rf "$work"
mkdir -p "$work/out"
failed=0

fail() {
	echo "FAIL $1"
	failed=1
}

# The program folder holds only the program: CX opens files only below the
# folder it runs, so the moves and the saved states go in folders of it,
# which are not modules and not in any manifest, and the output goes outside.
start=$work/start
cp -R "$root/t0-tetris-cx" "$start" || exit 1
mkdir "$start/moves"
cp "$root/t0-tetris-cx.test/$game.moves.txt" "$start/moves/" || exit 1
run() {
	(cd "$1" && shift && "$cx" "$enable" . "++moves=moves/$game.moves.txt" "$@")
}

run "$start" > "$work/out/R0.out" 2> "$work/out/R0.err"
if [ $? -eq 0 ] && cmp -s "$work/out/R0.out" "$reference"; then
	echo "PASS reload/R0: the game with no change equals the Go reference"
else
	fail "reload/R0: the game with no change differs from the Go reference"
fi
run "$start" "++turns=$turns" ++save=saved > "$work/out/before.out" 2> "$work/out/before.err" || fail "reload: the first $turns turns did not run"
before=$(wc -c < "$work/out/before.out")
if cmp -s -n "$before" "$work/out/before.out" "$reference"; then
	echo "PASS reload: the first $turns turns equal R0 and the state is saved"
else
	fail "reload: the first $turns turns differ from R0"
fi

for change in "$root"/t0-tetris-cx.test/changes/*/; do
	name=$(basename "$change")
	expected=$change/expected.txt
	result=$(awk '$1 == "result" { print $2 }' "$expected")
	for mode in tree peel; do
		dir=$work/$name-$mode
		cp -R "$start" "$dir"
		cp -R "$change/files/." "$dir/"
		run "$dir" "++resume=$mode" ++from=saved ++save=end > "$work/out/$name-$mode.out" 2> "$work/out/$name-$mode.err"
		echo $? > "$work/out/$name-$mode.exit"
	done
	tree=$work/$name-tree
	peel=$work/$name-peel
	if [ "$result" = refused ]; then
		if [ "$(cat "$work/out/$name-tree.exit")" -ne 0 ] && [ "$(cat "$work/out/$name-peel.exit")" -ne 0 ]; then
			echo "PASS reload/$name: refused by the tree reload and by peeling"
		else
			fail "reload/$name: not refused"
		fi
		if diff -r "$start/saved" "$tree/saved" > /dev/null && diff -r "$start/saved" "$peel/saved" > /dev/null; then
			echo "PASS reload/$name: the saved state is unchanged"
		else
			fail "reload/$name: the refused reload changed the saved state"
		fi
		continue
	fi
	cat "$work/out/before.out" "$work/out/$name-tree.out" > "$work/out/$name-R1.out"
	cat "$work/out/before.out" "$work/out/$name-peel.out" > "$work/out/$name-R2.out"
	if [ "$(cat "$work/out/$name-tree.exit")" -ne 0 ] || [ "$(cat "$work/out/$name-peel.exit")" -ne 0 ]; then
		fail "reload/$name: refused, $(grep -m1 . "$work/out/$name-tree.out")"
		continue
	fi
	if cmp -s "$work/out/$name-R1.out" "$work/out/$name-R2.out"; then
		echo "PASS reload/$name: R1 and R2 print the same $(wc -c < "$work/out/$name-R1.out") bytes"
	else
		fail "reload/$name: R1 and R2 print different bytes"
	fi
	if [ "$(awk '$1 == "output" { print $2 }' "$expected")" = reference ]; then
		if cmp -s "$work/out/$name-R1.out" "$reference"; then
			echo "PASS reload/$name: the output equals R0"
		else
			fail "reload/$name: the output differs from R0"
		fi
	elif cmp -s "$work/out/$name-R1.out" "$reference"; then
		fail "reload/$name: the change did not change the output"
	else
		echo "PASS reload/$name: the output changes after turn $turns, as the change does"
	fi
	if diff -r -x reload.txt "$tree/end" "$peel/end" > /dev/null; then
		echo "PASS reload/$name: R1 and R2 save the same state and registry"
	else
		fail "reload/$name: R1 and R2 save a different state or registry"
	fi
	affected=$(awk '$1 == "affected" { $1 = ""; sub(/^ /, ""); print }' "$expected")
	if [ "$(awk '$1 == "affected" { $1 = ""; sub(/^ /, ""); print }' "$peel/end/reload.txt")" = "$affected" ] &&
		[ "$(awk '$1 == "unload" { $1 = ""; sub(/^ /, ""); print }' "$peel/end/reload.txt")" = "$affected" ] &&
		[ "$(awk '$1 == "unload" { print NF - 1 }' "$tree/end/reload.txt")" -eq "$(wc -l < "$tree/end/registry.txt")" ]; then
		echo "PASS reload/$name: peeling unloads $affected, the tree reload every module"
	else
		fail "reload/$name: the unload orders are not the expected ones"
	fi
	versions=$(awk '{ printf "%s%s=%s", (NR > 1 ? " " : ""), $2, $7 }' "$peel/end/registry.txt")
	if [ "$versions" = "$(awk '$1 == "versions" { $1 = ""; sub(/^ /, ""); print }' "$expected")" ]; then
		echo "PASS reload/$name: versions $versions"
	else
		fail "reload/$name: versions $versions"
	fi
done

# After a refused change the game goes on from the saved state with the
# program as it was, and must give R0.
dir=$work/after-refusal
cp -R "$start" "$dir"
run "$dir" ++resume=peel ++from=saved > "$work/out/after-refusal.out" 2> "$work/out/after-refusal.err"
cat "$work/out/before.out" "$work/out/after-refusal.out" > "$work/out/after-refusal-whole.out"
if cmp -s "$work/out/after-refusal-whole.out" "$reference"; then
	echo "PASS reload: after a refused change the game goes on from the saved state as R0"
else
	fail "reload: after a refused change the game differs from R0"
fi
exit $failed
