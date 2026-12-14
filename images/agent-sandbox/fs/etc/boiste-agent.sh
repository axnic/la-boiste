# shellcheck shell=sh
# Sourced first by /etc/zsh/zshenv (zsh is the agent's login shell, so it runs the commands sshd sends) and
# by /etc/bash.bashrc (bash). A client that runs its own runtime in the agent-sandbox launches it this way. Non-interactive shells use the fixed
# agent-sandbox path that /etc/ssh/sshrc maintains, so that runtime and the terminals it spawns keep a working agent
# after the SSH session that started them is gone. Interactive SSH sessions keep their own socket.
# sshd sessions do not inherit the container environment: la-boiste-agent needs this to know it is in the agent-sandbox.
export BOISTE_INSIDE=1
case $- in
*i*) ;;
*) [ -z "${SSH_AUTH_SOCK:-}" ] || export SSH_AUTH_SOCK="$HOME/.ssh/agent.sock" ;;
esac
