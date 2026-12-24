FROM node:22-bookworm AS devcontainer
RUN corepack enable
USER node
# Append this to .devcontainer/Dockerfile (after your dev container stage).
# Your dev container stage stays unchanged.
#
# Change these before the first build:
#   - "devcontainer" in FROM: the name of your last stage. If your Dockerfile has no
#     named stage, add "AS devcontainer" to its last FROM line.
#   - YOUR_GITHUB_USER, "Your Name" and "you@example.com".
#
# La boiste needs: a user "agent" with uid 1000, a CA store, and "root" as the last user.
# node:22-bookworm has the user "node" (uid 1000), which this stage renames.

FROM devcontainer AS agent
USER root
ENV CLAUDE_CONFIG_DIR=/home/agent/.claude NPM_CONFIG_UPDATE_NOTIFIER=false DISABLE_AUTOUPDATER=1

# Rename node -> agent, add zsh and git if missing, install Claude Code.
# The --allow-scripts flag comes from the repo's custom-dockerfile example. Not verified with the npm of node:22-bookworm.
RUN apt-get update && apt-get install -y --no-install-recommends git bash zsh openssh-client curl ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && groupmod -n agent node \
 && usermod -l agent -d /home/agent -m -s /bin/zsh node \
 && npm install -g --no-fund --no-audit --allow-scripts=@anthropic-ai/claude-code @anthropic-ai/claude-code

# Git identity, and the credential helper for HTTPS to github.com.
# $GH_TOKEN is the placeholder inside the sandbox: msb replaces it in the HTTP headers only.
RUN git config --system user.name "Your Name" \
 && git config --system user.email "you@example.com" \
 && git config --system credential.https://github.com.helper '!f() { echo username=YOUR_GITHUB_USER; echo "password=$GH_TOKEN"; }; f'

# Last user: root (la boiste requirement). The sandbox starts as "agent".
USER root
