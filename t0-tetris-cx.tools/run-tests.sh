#!/bin/sh
# run-tests.sh tests the CX Tetris of t0-tetris-cx against the Go reference,
# termanim tetris (github.com/0magnet/termanim/tetris, ReplayFramesText).
# Each NAME.moves.txt in t0-tetris-cx.test is replayed twice, and both runs
# must equal NAME.expected-output.txt, which the Go reference wrote, and
# the autoplay of the demo must choose the moves of each autoplay-seed-N
# file. Then
# one game is played live, its keys typed on the terminal input a line at a
# time and recorded with ++record, and the recording is replayed twice: the
# live run and both replays must equal the expected output, and the
# recording must equal the move file the keys came from. Last, the game is
# played on a simulated tcell screen, see screenTest.
# cx is $CX, else cx-tetris, cx with the tcell library of
# github.com/skycoin/skycoin-cx-tcell, built from t0-cx-tools-cxtetris with the
# skycoin-cx of SKYCOIN_CX_DIR or else the version go.mod pins.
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

# CX opens files only below the folder it runs, so the program and its move
# files are copied into one.
run=$build/tetris-test
rm -rf "$run"
cp -R "$root/t0-tetris-cx" "$run" || exit 1
cp "$root"/t0-tetris-cx.test/*.moves.txt "$run/" || exit 1

failed=0

# resultReport NAME EXIT OUT EXPECTED ERR prints PASS when the run exited 0
# with the expected bytes and FAIL otherwise.
resultReport() {
	if [ "$2" -eq 0 ] && cmp -s "$3" "$4"; then
		echo "PASS $1: $(wc -c < "$3") bytes equal to the expected output"
	else
		echo "FAIL $1: exit $2, $(grep -m1 . "$5" 2>/dev/null || cmp "$3" "$4" 2>&1 | head -1)"
		failed=1
	fi
}

for moves in "$root"/t0-tetris-cx.test/*.moves.txt; do
	name=$(basename "$moves" .moves.txt)
	expected=$root/t0-tetris-cx.test/$name.expected-output.txt
	for replay in 1 2; do
		(cd "$run" && "$cx" "$enable" . "++moves=$name.moves.txt" > "$name.replay$replay.out" 2> "$name.replay$replay.err")
		resultReport "tetris/$name replay $replay" $? "$run/$name.replay$replay.out" "$expected" "$run/$name.replay$replay.err"
	done
done

# The autoplay of the demo: for each autoplay-seed-N move file the Go
# reference autoplay wrote, ++autoplay with its length must print it again.
for moves in "$root"/t0-tetris-cx.test/autoplay-seed-*.moves.txt; do
	name=$(basename "$moves" .moves.txt)
	seed=$(head -n 1 "$moves")
	limit=$(sed -n 2p "$moves" | tr -d '\n' | wc -c)
	(cd "$run" && "$cx" "$enable" . "++seed=$seed" "++autoplay=$limit" > "$name.autoplay.out" 2> "$name.autoplay.err")
	resultReport "tetris/autoplay $name" $? "$run/$name.autoplay.out" "$moves" "$run/$name.autoplay.err"
done
# The live game: the moves of autoplay-seed-1 typed twenty keys to a line.
name=autoplay-seed-1
expected=$root/t0-tetris-cx.test/$name.expected-output.txt
seed=$(head -n 1 "$run/$name.moves.txt")
sed -n 2p "$run/$name.moves.txt" | fold -w 20 > "$run/live.keys.txt"
(cd "$run" && "$cx" "$enable" . "++seed=$seed" ++record=live.moves.txt < live.keys.txt > live.out 2> live.err)
resultReport "tetris/live $name" $? "$run/live.out" "$expected" "$run/live.err"
if cmp -s "$run/live.moves.txt" "$run/$name.moves.txt"; then
	echo "PASS tetris/live $name: the recording equals the moves typed"
else
	echo "FAIL tetris/live $name: the recording differs from the moves typed"
	failed=1
fi
for replay in 1 2; do
	(cd "$run" && "$cx" "$enable" . ++moves=live.moves.txt > "live.replay$replay.out" 2> "live.replay$replay.err")
	resultReport "tetris/live $name replay $replay" $? "$run/live.replay$replay.out" "$expected" "$run/live.replay$replay.err"
done
# The game on a simulated tcell screen, with no terminal. screenTest NAME
# SEED [++keys=FILE] plays from SEED, the keys of FILE posted first, arrows
# where a move has one, then Esc. Without keys every move is a timed fall
# until the game is over. The screen read back at the end must equal the
# last frame of NAME in the Go reference, and the recording must replay to
# the whole of it.
screenTest() {
	name=$1
	seed=$2
	shift 2
	expected=$root/t0-tetris-cx.test/$name.expected-output.txt
	awk 'BEGIN { RS = "" } { last = $0 } END { print last }' "$expected" > "$run/$name.last-frame.txt"
	(cd "$run" && "$cx" "$enable" . ++screen=simulated "++seed=$seed" "$@" "++record=$name.screen.moves.txt" > "$name.screen.out" 2> "$name.screen.err")
	resultReport "tetris/screen $name" $? "$run/$name.screen.out" "$run/$name.last-frame.txt" "$run/$name.screen.err"
	(cd "$run" && "$cx" "$enable" . "++moves=$name.screen.moves.txt" > "$name.screen.replay.out" 2> "$name.screen.replay.err")
	resultReport "tetris/screen $name replay" $? "$run/$name.screen.replay.out" "$expected" "$run/$name.screen.replay.err"
}
screenTest autoplay-seed-1 1 ++keys=autoplay-seed-1.moves.txt
if cmp -s "$run/autoplay-seed-1.screen.moves.txt" "$run/autoplay-seed-1.moves.txt"; then
	echo "PASS tetris/screen autoplay-seed-1: the recording equals the keys posted"
else
	echo "FAIL tetris/screen autoplay-seed-1: the recording differs from the keys posted"
	failed=1
fi
screenTest falls-only-seed-42 42
exit $failed
