#!/bin/sh
# Real-MicroVM check of the CLI commands: start, status, list, ssh, rebuild,
# volume, stop, remove. Needs msb. Uses the environment "cli-smoke" and removes it.
# Usage: scripts/cli-smoke.sh   (from the repository root)
set -eu
here=$(pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/la-boiste" ./cmd/la-boiste
sed 's/name: "mvp"/name: "cli-smoke"/' examples/smoke/Boistefile.cue > "$tmp/Boistefile.cue"
cd "$tmp"
L="$tmp/la-boiste"
ok() { echo "PASS $*"; }
# A command that changes the environment refuses to run without the ids of
# the items to validate. It prints them as --allow-<id> flags. This script
# plays the user who validated them: it runs the command again with the flags.
approve() {
	ids=$("$L" "$@" </dev/null 2>&1 | grep -o -- '--allow-[0-9a-f]\{8,\}' | sort -u | tr '\n' ' ') || true
	# shellcheck disable=SC2086
	"$L" "$@" $ids </dev/null >/dev/null
}
$L check >/dev/null && ok check
$L plan | grep -q 'example.com' && ok plan
approve start && ok start
$L status --format json | grep -q '"running": true' && ok status-json
$L list | grep -q cli-smoke && ok list
$L ssh -- 'touch /rootmark; echo kept > /work/m' && ok ssh
$L ssh -- "exit 7" </dev/null >/dev/null 2>&1 && rc=0 || rc=$?
[ "$rc" = 7 ] && ok ssh-exit-code
$L volume list | grep -q work && ok volume-list
approve rebuild && ok rebuild
$L ssh -- 'test ! -e /rootmark && cat /work/m' | grep -q kept && ok rebuild-new-root-volume-kept
$L stop && ok stop
$L remove && ok remove
msb volume rm cli-smoke_work >/dev/null && ok volume-cleanup
cd "$here"
