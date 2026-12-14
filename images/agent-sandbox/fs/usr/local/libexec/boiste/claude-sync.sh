#!/bin/sh
# claude-sync: copies the dotfiles' part of ~/.claude from the image into the claude-home volume, at each start.
# The volume is mounted on ~/.claude, so it hides what the image put there: a new skill or setting would never reach
# an agent-sandbox created before. The staged copy (made at build, from the dotfiles import) is written over the volume:
# only the names it holds are replaced, so the state Claude keeps there (login, history, projects) stays.
# A symlink of the copy points into the image (the dotfiles clone), so it is valid in the image that runs this.
# Usage: claude-sync.sh STAGED_DIR TARGET_DIR. Nothing to do when STAGED_DIR is missing (no dotfiles repo).
set -eu

staged="${1:-/usr/share/boiste/claude-dotfiles}"
target="${2:-/home/agent/.claude}"

[ -d "$staged" ] || exit 0
mkdir -p "$target"
cp -a "$staged/." "$target/"
# The copy keeps the owner of the image's files, the agent; a root-owned entry of the volume is fixed too. Only the names
# of the copy are touched: the rest of the volume is state, not ours to change.
for entry in "$staged"/* "$staged"/.[!.]*; do
	[ -e "$entry" ] || [ -L "$entry" ] || continue
	chown -R -h 1000:1000 "$target/$(basename "$entry")"
done
