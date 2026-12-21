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
$L check >/dev/null && ok check
$L plan | grep -q 'sandbox: example.com' && ok plan
$L start </dev/null >/dev/null && ok start
$L status --format json | grep -q '"running": true' && ok status-json
$L list | grep -q cli-smoke && ok list
$L ssh -- 'touch /rootmark; echo kept > /work/m' && ok ssh
$L ssh -- "exit 7" </dev/null >/dev/null 2>&1 && rc=0 || rc=$?
[ "$rc" = 7 ] && ok ssh-exit-code
$L volume list | grep -q work && ok volume-list
$L rebuild </dev/null >/dev/null && ok rebuild
$L ssh -- 'test ! -e /rootmark && cat /work/m' | grep -q kept && ok rebuild-new-root-volume-kept
$L stop && ok stop
$L remove && ok remove
msb volume rm cli-smoke_work >/dev/null && ok volume-cleanup
cd "$here"
