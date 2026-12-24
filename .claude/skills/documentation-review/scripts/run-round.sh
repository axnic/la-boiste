#!/bin/sh
# Starts the persona agents and the assistant agents of one round, all at once, and waits for
# them. Each agent is a separate `claude -p` process that starts in the workspace: it gets no
# project instructions, no memory and no notes of the session that runs the skill (subagents of
# that session do get them). The agents write in a private folder outside the workspace, so that
# no agent sees the files of another one. At the end, the script copies the reports and the logs
# into the round, masks them (mask.pl) and adds the agents to meta.json.
#
# Usage: sh run-round.sh <WS> <OUT> [--no-assist] <name>...
#   WS and OUT are the values that prepare.sh printed. OUT must have the meta.json of the round.
# MODEL_PERSONA (default opus) and MODEL_ASSISTANT (default haiku) change the models.
set -u

if [ $# -lt 3 ]; then
	echo "usage: run-round.sh <WS> <OUT> [--no-assist] <name>..." >&2
	exit 2
fi
WS=$1 OUT=$2
shift 2
assist=1
if [ "$1" = --no-assist ]; then
	assist=""
	shift
fi
for c in claude jq; do command -v "$c" >/dev/null || {
	echo "$c is needed" >&2
	exit 1
}; done
[ -f "$OUT/meta.json" ] || {
	echo "no meta.json in $OUT: run prepare.sh first" >&2
	exit 1
}
mp=${MODEL_PERSONA:-opus} ma=${MODEL_ASSISTANT:-haiku}
run=$(jq -r .run "$OUT/meta.json") round=$(jq -r .round "$OUT/meta.json")
mask="$(cd "$(dirname "$0")" && pwd)/mask.pl"
O=$(mktemp -d)
mkdir -p "$O/assist" "$O/logs"

# The text block that follows a heading (or the first one of the file).
block() { awk -v h="$2" 'h == "" || $0 == h { f = 1 } f && /^```text/ { g = 1; next } g && /^```/ { exit } g' "$1"; }

cd "$WS" || exit 1
for n in "$@"; do
	# "auto" lets the agent run its commands with the checks of auto mode; -p cannot ask.
	claude -p --model "$mp" --permission-mode auto --no-session-persistence --add-dir "$O" -- \
		"Read $WS/agents/persona.md, then $WS/personas/$n.md, and apply them.
Run: $run. Round: $round. Workspace: $WS. Report: $O/$n.md" \
		>"$O/logs/$n.final.md" 2>"$O/logs/$n.err" &
	if [ -n "$assist" ]; then
		prompt=$(REQ=$(block "$WS/personas/$n.md" "## Assistant request") WS=$WS OUT=$O NAME=$n \
			perl -0pe 's/<WS>/$ENV{WS}/g; s/<OUT>/$ENV{OUT}/g; s/<name>/$ENV{NAME}/g; s/<request>/$ENV{REQ}/g' \
			<<EOF
$(block "$WS/agents/assistant.md" "")
EOF
		)
		claude -p --model "$ma" --permission-mode auto --no-session-persistence --add-dir "$O" -- "$prompt" \
			>"$O/logs/assist-$n.final.md" 2>"$O/logs/assist-$n.err" &
	fi
done
wait

# An agent returns its report as its final answer too: use it when the file is missing.
mkdir -p "$OUT/assist" "$OUT/logs"
for n in "$@"; do
	for k in "$n" "assist/$n"; do
		src="$O/$k.md"
		[ -s "$src" ] || src="$O/logs/$(echo "$k" | tr / -).final.md"
		if [ -s "$src" ]; then cp "$src" "$OUT/$k.md"; else echo "missing: $k (see $OUT/logs/)" >&2; fi
	done
done
cp "$O"/logs/* "$OUT/logs/"
[ -n "$assist" ] || rm -f "$OUT"/logs/assist-*
find "$OUT" -maxdepth 2 -type f \( -name '*.md' -o -name '*.err' \) -exec perl -i "$mask" {} +
rm -rf "$O"

jq --arg mp "$mp" --arg ma "$ma" --argjson assist "${assist:-0}" --arg names "$*" \
	'. + {personas: ($names | split(" ")), assistant_test: ($assist == 1),
	      models: {persona: $mp, assistant: $ma, grader: "opus", consolidator: "opus"},
	      runner: "scripts/run-round.sh (claude -p from the workspace)"}' \
	"$OUT/meta.json" >"$OUT/meta.json.tmp" && mv "$OUT/meta.json.tmp" "$OUT/meta.json"
echo "done: $OUT"
