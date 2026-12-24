#!/bin/sh
# Usage: run-round.sh <WS> <RUN> <ROUND> <names...>
# Runs each persona (opus) and assistant (haiku) as a separate `claude -p`
# from <WS>, so that no project instructions, memory or coordinator notes load.
set -u
WS=$1 RUN=$2 ROUND=$3; shift 3
O=/tmp/lb-dr-runner/out-$RUN-$ROUND; mkdir -p "$O/assist" "$O/logs"
cd "$WS" || exit 1
for n in "$@"; do
	claude -p --model opus --permission-mode auto --no-session-persistence --add-dir "$O" -- \
		"Read $WS/agents/persona.md, then $WS/personas/$n.md, and apply them.
Run: $RUN. Round: $ROUND. Workspace: $WS. Report: $O/$n.md" \
		>"$O/logs/$n.final.md" 2>"$O/logs/$n.err" &
	req=$(awk '/^## Assistant request/{f=1;next} f&&/^```text/{g=1;next} g&&/^```/{exit} g' "$WS/personas/$n.md")
	claude -p --model haiku --permission-mode auto --no-session-persistence --add-dir "$O" -- \
		"You are a coding assistant. A user asks for help. You can read the files of the repository in $WS/repo (documentation and examples) and run commands in a work folder. A CLI binary of la boiste is at $WS/bin/lb. You cannot start a virtual machine: do not run \`start\`, and install nothing. Write your files only in $WS/assist/$n/ (make the folder). Change nothing in $WS/repo.

Request of the user:
$req

Do the work. Then answer the user as you would for real. After the line \"--- LOG ---\", list the files that you read. For each place where you hesitated, guessed or corrected an error, add one line that says which.

Write your answer and the log in $O/assist/$n.md, and return them as your final answer." \
		>"$O/logs/assist-$n.final.md" 2>"$O/logs/assist-$n.err" &
done
wait
echo "all done"
