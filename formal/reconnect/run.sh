#!/usr/bin/env bash
# Checks that a lost connection is never forgotten: see Reconnect.tla.
# Exit 0: holds. Exit 1: the code breaks it. Exit 2: the check itself is unsound or could not run.
set -euo pipefail
cd "$(dirname "$0")"

# Which design client.go follows. TRUE: a loss and the move to Ready are decided
# under one lock. FALSE: they are decided separately, as they were before the fix.
CODE_GUARDED=TRUE

SESSIONS=4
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

check() { # name auto-reconnect guarded invariant
	printf 'CONSTANTS\n MaxSession = %s\n AutoReconnect = %s\n Guarded = %s\nSPECIFICATION Spec\nINVARIANT %s\n' \
		"$SESSIONS" "$2" "$3" "$4" >"$out/$1.cfg"
	# TLC unpacks its standard modules into java.io.tmpdir, so parallel runs need their own.
	mkdir "$out/$1.tmp"
	java -Djava.io.tmpdir="$out/$1.tmp" -XX:+UseParallelGC -Xmx1g -cp "$JAR" tlc2.TLC -workers 1 \
		-metadir "$out/$1" -config "$out/$1.cfg" Reconnect.tla >"$out/$1.log" 2>&1 || true
}

result() { # name -> holds | violated | error
	if grep -q 'No error has been found' "$out/$1.log"; then echo holds
	elif grep -q 'Invariant .* is violated' "$out/$1.log"; then echo violated
	else echo error; fi
}

check unguarded-auto TRUE FALSE LossIsNeverForgotten &
check unguarded-noauto FALSE FALSE LossIsNeverForgotten &
check guarded-auto TRUE TRUE LossIsNeverForgotten &
check guarded-noauto FALSE TRUE LossIsNeverForgotten &
check recovers TRUE TRUE NeverRecovers &
(cd ../.. && go test -tags formal -race -count=1 -timeout 120s ./formal/reconnect/replay) >"$out/replay.log" 2>&1 &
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
expect unguarded-auto violated "the check catches the unguarded design, auto-reconnect on"
expect unguarded-noauto violated "the check catches the unguarded design, auto-reconnect off"
expect guarded-auto holds "the guarded design passes, auto-reconnect on"
expect guarded-noauto holds "the guarded design passes, auto-reconnect off"
expect recovers violated "the model can lose a connection and recover"
if [ "$sound" -ne 0 ]; then exit "$sound"; fi

broken=0
echo "client.go"
if [ "$CODE_GUARDED" = TRUE ]; then
	echo "ok    model of client.go: a loss is never forgotten, up to $SESSIONS sessions"
else
	broken=1
	echo "FAIL  model of client.go: a loss can be forgotten. Steps:"
	grep -E '^State [0-9]+: <[A-Z]' "$out/unguarded-auto.log" | sed -E 's/^State ([0-9]+): <([A-Za-z]+).*/        \1 \2/'
fi
if [ "$replay_ok" -eq 0 ]; then
	echo "ok    replay against the real client"
elif grep -q 'stuck in Ready' "$out/replay.log"; then
	broken=1
	echo "FAIL  replay against the real client:"
	grep -E '^--- FAIL|stuck in Ready' "$out/replay.log" | sed 's/^/        /'
else
	cat "$out/replay.log"
	exit 2
fi
exit "$broken"
