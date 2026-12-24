FROM node:22-bookworm AS devcontainer
RUN apt-get update && apt-get install -y --no-install-recommends postgresql-client && rm -rf /var/lib/apt/lists/*
RUN npm install -g pnpm @anthropic-ai/claude-code

FROM devcontainer AS agent
RUN apt-get update && apt-get install -y --no-install-recommends git bash zsh openssh-client curl ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && groupmod -n agent node \
 && usermod -l agent -d /home/agent -m -s /bin/zsh node
