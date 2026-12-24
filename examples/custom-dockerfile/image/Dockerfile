# La boiste expects: a user "agent" with uid 1000, a system CA store,
# and "root" as the last user.
ARG NODE=22

FROM cgr.dev/chainguard/wolfi-base:latest AS base
ARG NODE
RUN apk add --no-cache git bash libstdc++ zsh openssh-client openssh-keygen curl "nodejs-${NODE}" npm postgresql-client
RUN adduser -D -s /bin/zsh agent

FROM base AS dev
ENV CLAUDE_CONFIG_DIR=/home/agent/.claude NPM_CONFIG_UPDATE_NOTIFIER=false DISABLE_AUTOUPDATER=1
# pnpm and the agent CLI are the last large layers.
RUN npm install -g --no-fund --no-audit --allow-scripts=@anthropic-ai/claude-code pnpm @anthropic-ai/claude-code
