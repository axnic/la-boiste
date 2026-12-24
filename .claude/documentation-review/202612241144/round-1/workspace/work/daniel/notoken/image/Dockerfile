FROM node:22-bookworm
RUN apt-get update && apt-get install -y --no-install-recommends postgresql-client && rm -rf /var/lib/apt/lists/*
# node:22 already has a user "node" with uid 1000: rename it to "agent"
RUN usermod -l agent -d /home/agent -m node && groupmod -n agent node
ENV CLAUDE_CONFIG_DIR=/home/agent/.claude DISABLE_AUTOUPDATER=1
RUN npm install -g --no-fund --no-audit pnpm @anthropic-ai/claude-code
