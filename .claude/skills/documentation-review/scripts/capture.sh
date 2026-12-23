#!/bin/sh
# Records one real run of a command as a replay for the persona review. Run it in a terminal
# on a real Host: the command stays interactive (approval questions, prompts).
#
# Usage: [REPLAY_NOTE="situation before the command"] sh capture.sh <name> <command> [args...]
# Example: REPLAY_NOTE="first start, empty image cache" sh capture.sh start-first-run la-boiste start quickstart
#
# Writes .claude/documentation-review/replays/<name>.md. Read the file before you share it: the
# script masks the home folder, the user name, the host name and the usual token formats, not
# every secret.
set -u

if [ $# -lt 2 ]; then
	echo "usage: [REPLAY_NOTE=...] capture.sh <name> <command> [args...]" >&2
	exit 2
fi
name=$1
shift

repo=$(git rev-parse --show-toplevel) || exit 1
dir="$repo/.claude/documentation-review/replays"
out="$dir/$name.md"
if [ -e "$out" ]; then
	echo "replay exists: $out (choose another name)" >&2
	exit 1
fi
mkdir -p "$dir"
raw=$(mktemp)
trap 'rm -f "$raw"' EXIT

start=$(date +%s)
if [ "$(uname)" = Darwin ]; then
	script -q "$raw" "$@"
else
	# ponytail: "$*" loses the quotes of arguments with spaces; use a wrapper script if needed.
	script -q -e -c "$*" "$raw"
fi
code=$?
seconds=$(($(date +%s) - start))

case $(basename "$1") in
la-boiste | lb) lb=$1 ;;
*) lb=la-boiste ;;
esac
lb_version=$("$lb" --version 2>/dev/null | head -n 1)
msb_version=$(msb --version 2>/dev/null | head -n 1)
if [ "$(uname)" = Darwin ]; then
	host="macOS $(sw_vers -productVersion) $(uname -m), $(($(sysctl -n hw.memsize) / 1073741824)) GB"
else
	host="$(uname -srm)"
fi

# Remove the terminal codes, keep what the terminal showed after a carriage return (spinners),
# then mask the private values.
clean() {
	MASK_HOST=$(hostname -s) perl -pe '
		s/\e\[[0-9;?]*[ -\/]*[@-~]//g;
		s/\e\][^\a]*\a//g;
		s/\r\n/\n/g;
		s/^.*\r(?=[^\n])//;
		s/\Q$ENV{HOME}\E/~/g if length $ENV{HOME};
		s/\b\Q$ENV{USER}\E\b/<user>/g if length $ENV{USER};
		s/\b\Q$ENV{MASK_HOST}\E\b/<host>/g if length $ENV{MASK_HOST};
		s/\b(gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|glpat-[A-Za-z0-9_-]{20,}|sk-ant-[A-Za-z0-9_-]{20,}|sk-[A-Za-z0-9_-]{20,}|xox[abprs]-[A-Za-z0-9-]{10,}|AKIA[0-9A-Z]{16})/<masked>/g;
		s/((?:token|secret|password|passwd|api[_-]?key)\s*[:=]\s*)\S+/$1<masked>/gi;
	'
}

{
	echo "# Replay: $name"
	echo
	echo "| Field | Value |"
	echo "|---|---|"
	printf '| Command | `%s` |\n' "$*"
	printf '| Situation | %s |\n' "${REPLAY_NOTE:-not given}"
	echo "| Date | $(date +%F) |"
	echo "| Exit code | $code |"
	echo "| Duration | $seconds s |"
	echo "| la boiste | ${lb_version:-not found} |"
	echo "| msb | ${msb_version:-not found} |"
	echo "| Host | $host |"
	echo
	echo "## Output"
	echo
	echo '```text'
	cat "$raw"
	echo '```'
} | clean >"$out"

echo "wrote $out: read it before you share it" >&2
exit "$code"
