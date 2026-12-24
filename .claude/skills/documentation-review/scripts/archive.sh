#!/bin/sh
# Copies the files that the agents wrote in the workspace (work/, assist/, grade/) into
# <OUT>/workspace/, so that the round folder holds the whole review. Skips links, .git folders
# and private keys, and masks the private values of the text files (mask.pl).
#
# Usage: sh archive.sh <WS> <OUT>
set -eu

if [ $# -ne 2 ]; then
	echo "usage: archive.sh <WS> <OUT>" >&2
	exit 2
fi
WS=$1 OUT=$2
for d in work assist grade; do
	[ -d "$WS/$d" ] && rsync -a --no-links --exclude .git "$WS/$d/" "$OUT/workspace/$d/"
done
[ -d "$OUT/workspace" ] || exit 0
grep -rl -e '-----BEGIN [A-Z ]*PRIVATE KEY-----' "$OUT/workspace" | while IFS= read -r f; do rm -f "$f"; done
grep -rIl . "$OUT/workspace" | while IFS= read -r f; do perl -i "$(dirname "$0")/mask.pl" "$f"; done
echo "archived: $OUT/workspace"
