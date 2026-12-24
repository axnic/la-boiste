# STAND-IN for testing only. Replace this file with YOUR dev container Dockerfile,
# then append agent-stage.Dockerfile to it. This stand-in is not your Dockerfile.

FROM node:22-bookworm AS devcontainer

RUN apt-get update \
 && apt-get install -y --no-install-recommends git zsh openssh-client curl ca-certificates \
 && rm -rf /var/lib/apt/lists/*

RUN npm install -g pnpm

USER node
WORKDIR /workspaces

# ---- appended from agent-stage.Dockerfile ----

FROM devcontainer AS agent

USER root

RUN apt-get update \
 && apt-get install -y --no-install-recommends git zsh openssh-client curl ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && groupmod -n agent node \
 && usermod -l agent -d /home/agent -m -s /bin/zsh node

RUN npm install -g --no-fund --no-audit --allow-scripts=@anthropic-ai/claude-code @anthropic-ai/claude-code
ENV NPM_CONFIG_UPDATE_NOTIFIER=false DISABLE_AUTOUPDATER=1
