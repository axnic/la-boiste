#!/bin/sh
# Prepares one round of the documentation review: a clean copy of the repository, the CLI
# binary, the agent prompts, the personas, the replays and the meta file of the round.
# A run is one start of the skill. Its folder <data>/<run>/ holds the whole review: decisions.md,
# rounds.md and one round-<N>/ folder for each round.
#
# Usage: sh prepare.sh [--workspace-only] [run [round]]
#   (no run)          New run: the run ID is now (YYYYMMDDHHmm), and the round is 1.
#   run               The next round of this run (round 1 if the run does not exist).
#   run round         This round of this run.
#   --workspace-only  Makes the workspace only, for a dry run or to resume a round. Writes
#                     nothing in the reports folder.
# Prints RUN=, ROUND=, WS= (workspace of the agents), OUT= (reports of the round) and DATA=.
# DOCUMENTATION_REVIEW_DATA changes the data folder (default: .claude/documentation-review; git
# tracks its run folders, and ignores the replays).
set -eu

command -v jq >/dev/null || {
	echo "jq is needed to write meta.json" >&2
	exit 1
}

only_ws=""
if [ "${1:-}" = --workspace-only ]; then
	only_ws=1
	shift
fi

repo=$(git rev-parse --show-toplevel)
skill="$repo/.claude/skills/documentation-review"
data=${DOCUMENTATION_REVIEW_DATA:-$repo/.claude/documentation-review}

mkdir -p "$data/replays"

run=${1:-$(date +%Y%m%d%H%M)}
case $run in
[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]) ;;
*)
	echo "the run ID must be YYYYMMDDHHmm: $run" >&2
	exit 2
	;;
esac
# A new run must not continue another run that started in the same minute.
if [ -z "${1:-}" ] && [ -z "$only_ws" ] && [ -e "$data/$run" ]; then
	echo "a run started at $run already: wait one minute, or give its ID to add a round" >&2
	exit 1
fi
if [ -n "${2:-}" ]; then
	round=$2
elif [ -z "${1:-}" ]; then
	round=1
else
	last=$(find "$data/$run" -maxdepth 1 -type d -name 'round-*' 2>/dev/null | sed 's/.*round-//' | sort -n | tail -n 1)
	round=$((${last:-0} + 1))
fi
case $round in
'' | *[!0-9]*)
	echo "the round must be a number: $round" >&2
	exit 2
	;;
esac
out="$data/$run/round-$round"
ws="${TMPDIR:-/tmp}"
ws="${ws%/}/lb-documentation-review/$run/round-$round"

if [ -z "$only_ws" ] && [ -e "$out" ]; then
	echo "round exists: $out (use --workspace-only $run $round to resume it)" >&2
	exit 1
fi

# The workspace belongs to this script: start from an empty one.
rm -rf "$ws"
mkdir -p "$ws/repo" "$ws/bin" "$ws/work" "$ws/assist" "$ws/grade"

# What a reader of the public repository sees: the tracked files and the new files that git
# does not ignore, minus the files of the maintainer. The isolation comes from the copy.
cd "$repo"
git ls-files -co --exclude-standard |
	grep -v -E '^(\.claude/|personas/|IDEES\.md$|PRD\.md$)' |
	while IFS= read -r f; do if [ -e "$f" ]; then printf '%s\n' "$f"; fi; done |
	rsync -a --files-from=- ./ "$ws/repo/"

# Built from the working tree, not from the copy: the build can need generated files that git
# ignores.
go build -o "$ws/bin/lb" ./cmd/la-boiste

cp -R "$skill/agents" "$ws/agents"
cp -R "$data/replays" "$ws/replays"
# The header of a persona file lists the pages that the persona stresses: the agent must find
# them by itself, so the copy has no header.
mkdir -p "$ws/personas"
for f in "$skill"/personas/*.md; do
	awk 'NR == 1 && $0 == "---" { skip = 1; next } skip && $0 == "---" { skip = 0; blank = 1; next }
		blank && $0 == "" { blank = 0; next } { blank = 0 } !skip' \
		"$f" >"$ws/personas/$(basename "$f")"
done

if [ -z "$only_ws" ]; then
	# The decisions stay valid from one run to the next: a new run starts with the decisions of
	# the newest earlier run (or of the shared file of skill 1.x).
	if [ ! -f "$data/$run/decisions.md" ]; then
		mkdir -p "$data/$run"
		last=$(find "$data" -mindepth 2 -maxdepth 2 -name decisions.md -path "$data/[0-9]*" | sort | tail -n 1)
		if [ -n "$last" ]; then
			cp "$last" "$data/$run/decisions.md"
		elif [ -f "$data/decisions.md" ]; then
			cp "$data/decisions.md" "$data/$run/decisions.md"
		else
			printf '%s\n\n%s\n%s\n' "# Decisions of the maintainer" \
				"| Date | Decision | Consequence for the documentation |" "|---|---|---|" >"$data/$run/decisions.md"
		fi
	fi
	[ -f "$data/$run/rounds.md" ] || printf '%s\n%s\n' \
		"| Run | Round | Date | Commit | Personas | Doc scores | Product confidence | Doc blocker + important | Doc total | Replay gaps |" \
		"|---|---|---|---|---|---|---|---|---|---|" >"$data/$run/rounds.md"

	# A tree of the whole working tree, uncommitted files included, written with a temporary
	# index: personas.sh --changed compares the next state with it.
	index="$(mktemp -d)/index"
	tree=$(GIT_INDEX_FILE="$index" git add -A && GIT_INDEX_FILE="$index" git write-tree)
	rm -rf "$(dirname "$index")"
	mkdir -p "$out/assist"
	# run-round.sh adds the personas, the models and the runner.
	jq -n --arg run "$run" --argjson round "$round" --arg date "$(date +%Y-%m-%dT%H:%M:%S%z)" \
		--arg commit "$(git rev-parse --short HEAD)" --arg tree "$tree" \
		--argjson uncommitted "$(git status --porcelain | wc -l | tr -d ' ')" \
		--arg version "$(sed -n '2,/^---$/s/^  version: //p' "$skill/SKILL.md")" \
		--arg skill_commit "$(git log -1 --format=%h -- "$skill")" \
		--argjson skill_uncommitted "$(git status --porcelain -- "$skill" | wc -l | tr -d ' ')" \
		--argjson replays "$(find "$data/replays" -name '*.md' | wc -l | tr -d ' ')" \
		--arg ws "\$TMPDIR/lb-documentation-review/$run/round-$round" \
		'{run: $run, round: $round, date: $date, commit: $commit, tree: $tree,
		  uncommitted_files: $uncommitted,
		  skill: {version: $version, commit: $skill_commit, uncommitted_files: $skill_uncommitted},
		  replays: $replays, workspace: $ws}' >"$out/meta.json"
fi

echo "RUN=$run"
echo "ROUND=$round"
echo "WS=$ws"
echo "OUT=$out"
echo "DATA=$data"
