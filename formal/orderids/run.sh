#!/usr/bin/env bash
# Checks that NextOrderID never returns the same ID twice: see OrderIDs.tla.
# Exit 0: holds. Exit 1: the code breaks it. Exit 2: the check itself is unsound or could not run.
set -euo pipefail
cd "$(dirname "$0")"

# Which design client.go follows. TRUE: setNextOrderID only ever raises the
# counter. FALSE: it stores whatever the gateway sends, as it did before the fix.
CODE_MONOTONIC=TRUE

DRAWS=4
REQ_IDS=2
SESSIONS=3
JAR_URL=https://github.com/tlaplus/tlaplus/releases/download/v1.7.4/tla2tools.jar
JAR_SHA256=936a262061c914694dfd669a543be24573c45d5aa0ff20a8b96b23d01e050e88
JAR=.tools/tla2tools.jar

if [ ! -f "$JAR" ]; then
	mkdir -p .tools
	curl -fsSL --max-time 120 -o "$JAR" "$JAR_URL" || { echo "cannot download TLC" >&2; exit 2; }
fi
if [ "$(shasum -a 256 "$JAR" | cut -d' ' -f1)" != "$JAR_SHA256" ]; then
	echo "$JAR does not match its pinned checksum; delete it and rerun" >&2
	exit 2
fi

out="$(mktemp -d)"
trap 'rm -rf "$out"' EXIT

check() { # name monotonic invariant
	printf 'CONSTANTS\n MaxDraws = %s\n MaxReqIDs = %s\n MaxSession = %s\n Monotonic = %s\nSPECIFICATION Spec\nINVARIANT %s\n' \
		"$DRAWS" "$REQ_IDS" "$SESSIONS" "$2" "$3" >"$out/$1.cfg"
	# TLC unpacks its standard modules into java.io.tmpdir, so parallel runs need their own.
	mkdir "$out/$1.tmp"
	java -Djava.io.tmpdir="$out/$1.tmp" -XX:+UseParallelGC -Xmx2g -cp "$JAR" tlc2.TLC -workers 2 \
		-metadir "$out/$1" -config "$out/$1.cfg" OrderIDs.tla >"$out/$1.log" 2>&1 || true
}

result() { # name -> holds | violated | error
	if grep -q 'No error has been found' "$out/$1.log"; then echo holds
	elif grep -q 'Invariant .* is violated' "$out/$1.log"; then echo violated
	else echo error; fi
}

check overwriting FALSE NoIDDrawnTwice &
check monotonic TRUE NoIDDrawnTwice &
check finishes TRUE NeverFinishes &
(cd ../.. && go test -tags formal -race -count=1 -timeout 60s ./formal/orderids/replay) >"$out/replay.log" 2>&1 &
replay=$!
replay_ok=0
wait "$replay" || replay_ok=$?
wait

sound=0
expect() { # name wanted meaning
	local got
	got="$(result "$1")"
	if [ "$got" = "$2" ]; then echo "ok    $3"; else
		echo "WRONG $3 (wanted $2, got $got)"
		tail -40 "$out/$1.log"
		sound=2
	fi
}
echo "Model self-checks"
expect overwriting violated "the check catches a counter that the gateway can lower"
expect monotonic holds "a counter that only rises passes"
expect finishes violated "the model can draw, send, and reconnect to the end"
if [ "$sound" -ne 0 ]; then exit "$sound"; fi

broken=0
echo "client.go"
if [ "$CODE_MONOTONIC" = TRUE ]; then
	echo "ok    model of client.go: no ID is drawn twice, up to $DRAWS draws, $REQ_IDS ReqIDs, $((SESSIONS - 1)) reconnects"
else
	broken=1
	echo "FAIL  model of client.go: an ID can be drawn twice. Steps:"
	grep -E '^State [0-9]+: <[A-Z]' "$out/overwriting.log" | sed -E 's/^State ([0-9]+): <([A-Za-z]+).*/        \1 \2/'
fi
if [ "$replay_ok" -eq 0 ]; then
	echo "ok    replay against the real client"
elif grep -q 'under one ID' "$out/replay.log"; then
	broken=1
	echo "FAIL  replay against the real client:"
	grep -E '^--- FAIL|under one ID' "$out/replay.log" | sed 's/^/        /'
else
	cat "$out/replay.log"
	exit 2
fi
exit "$broken"
