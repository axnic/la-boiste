# shellcheck shell=sh
# Debian's /etc/profile resets PATH in login shells (interactive ssh): put the mise tools back.
PATH=/home/agent/.local/share/mise/shims:/home/agent/.local/bin:$PATH
