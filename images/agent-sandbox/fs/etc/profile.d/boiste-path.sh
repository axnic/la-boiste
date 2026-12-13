# shellcheck shell=sh
# Debian's /etc/profile resets PATH in login shells (interactive ssh): put the mise tools back.
PATH=/runtimes/mise/shims:/runtimes/claude/node_modules/.bin:/home/agent/.local/bin:$PATH
