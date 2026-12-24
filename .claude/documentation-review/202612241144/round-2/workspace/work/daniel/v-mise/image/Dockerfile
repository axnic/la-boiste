FROM node:22-bookworm AS devcontainer
RUN apt-get update && apt-get install -y --no-install-recommends postgresql-client \
 && rm -rf /var/lib/apt/lists/*
RUN npm install -g pnpm

FROM devcontainer AS agent
RUN apt-get update && apt-get install -y --no-install-recommends git bash zsh openssh-client curl ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && groupmod -n agent node \
 && usermod -l agent -d /home/agent -m -s /bin/zsh node
ENV CLAUDE_CONFIG_DIR=/home/agent/.claude NPM_CONFIG_UPDATE_NOTIFIER=false DISABLE_AUTOUPDATER=1
RUN npm install -g --no-fund --no-audit @anthropic-ai/claude-code
