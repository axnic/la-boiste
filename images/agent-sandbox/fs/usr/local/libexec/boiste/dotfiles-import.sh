#!/bin/sh
# dotfiles-import: imports the dotfiles repo of DOTFILES_REPO into the agent's home, at the build of the agent-sandbox
# image (the Dockerfile runs it, with the ssh mount: SSH_AUTH_SOCK is the forwarded agent of the host, if any). Nothing from the repo is read at start: the image holds what it imported.
# `mise bootstrap --from` clones the repo and applies only its [dotfiles] table (--only dotfiles): the packages and the
# tools stay as the image has them. A failure fails the build, so the image never ships a half-applied home.
# Nothing to do when DOTFILES_REPO is empty.
set -eu

[ -n "${DOTFILES_REPO:-}" ] || exit 0

case "$DOTFILES_REPO" in
*[[:space:]]* | *\"*)
	echo "DOTFILES_REPO : espace ou guillemet interdit" >&2
	exit 1
	;;
esac

# The image's ~/.zshrc is a stub (fs/home/agent/.zshrc) that only keeps zsh's first-run wizard away. mise refuses to
# overwrite an existing file, so the stub is set aside while mise runs, then put back when the repo did not deploy a
# ~/.zshrc of its own. Any other file in $HOME that differs from the repo still stops mise.
stub=/home/agent/.zshrc
aside=/home/agent/.zshrc.boiste-stub
if [ -f "$stub" ] && grep -q '^# boiste:stub' "$stub"; then
	mv "$stub" "$aside"
fi

rc=0
# shellcheck disable=SC2016  # expanded by the agent's shell, not here
setpriv --reuid=1000 --regid=1000 --init-groups \
	env HOME=/home/agent USER=agent LOGNAME=agent DOTFILES_REPO="$DOTFILES_REPO" SSH_AUTH_SOCK="${SSH_AUTH_SOCK:-}" \
	PATH=/home/agent/.local/share/mise/shims:/home/agent/.local/bin:/usr/local/bin:/usr/bin:/bin \
	sh -c 'timeout 600 mise bootstrap --from "$DOTFILES_REPO" --from-dir "$HOME/.local/share/boiste-dotfiles" --only dotfiles --update --yes' || rc=$?

if [ -f "$aside" ]; then
	if [ -e "$stub" ]; then
		rm -f "$aside"
	else
		mv "$aside" "$stub"
	fi
fi

exit "$rc"
