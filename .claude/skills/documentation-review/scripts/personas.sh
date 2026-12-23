#!/bin/sh
# Lists the personas of the review, from the header of each persona file.
#
# Usage: sh personas.sh            Table of the personas: name, group, focus.
#        sh personas.sh --changed  Names of the personas whose pages changed since the newest
#                                  round that has a meta.md. Prints nothing if there is none.
# DOCUMENTATION_REVIEW_DATA changes the data folder (default: .claude/documentation-review).
set -eu

repo=$(git rev-parse --show-toplevel)
dir="$repo/.claude/skills/documentation-review/personas"
data=${DOCUMENTATION_REVIEW_DATA:-$repo/.claude/documentation-review}
cd "$repo"

field() { sed -n "2,/^---\$/s/^$1: //p" "$2"; }

if [ "${1:-}" != --changed ]; then
	echo "| Name | Group | Focus |"
	echo "|---|---|---|"
	for f in "$dir"/*.md; do
		printf '| %s | %s | %s |\n' "$(field name "$f")" "$(field group "$f")" "$(field focus "$f")"
	done
	exit 0
fi

meta=""
# The run folders are named YYYYMMDDHHmm: the glob sorts them, the last one is the newest.
# In a run, the highest round with a meta.md is the newest.
for r in "$data"/[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]; do
	n=$(find "$r" -maxdepth 2 -path '*/round-*/meta.md' 2>/dev/null | sed 's#.*/round-\([0-9]*\)/meta.md#\1#' | sort -n | tail -n 1)
	if [ -n "$n" ]; then meta="$r/round-$n/meta.md"; fi
done
if [ -z "$meta" ]; then
	echo "no round with a meta.md: no recommendation" >&2
	exit 0
fi

value() { sed -n "s/^| $1 | \(.*\) |\$/\1/p" "$meta"; }
old_tree=$(value Tree)
if [ -n "$old_tree" ] && git cat-file -e "$old_tree" 2>/dev/null; then
	index="$(mktemp -d)/index"
	new_tree=$(GIT_INDEX_FILE="$index" git add -A && GIT_INDEX_FILE="$index" git write-tree)
	rm -rf "$(dirname "$index")"
	changed=$(git diff --name-only "$old_tree" "$new_tree")
else
	# ponytail: without the tree, uncommitted changes from before the round count as changed.
	changed=$({ git diff --name-only "$(value Commit)"; git ls-files -o --exclude-standard; } | sort -u)
fi

for f in "$dir"/*.md; do
	pages=$(field pages "$f")
	hit=""
	# The pages are globs: no pathname expansion while the lists split. The paths have no spaces.
	set -f
	for path in $changed; do
		for glob in $pages; do
			case $path in $glob) hit=1 ;; esac
		done
	done
	set +f
	if [ -n "$hit" ]; then field name "$f"; fi
done
