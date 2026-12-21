# syntax=docker/dockerfile:1
# La boiste expects: a user "agent" with uid 1000, a system CA store,
# and "root" as the last user.
ARG PYTHON=3.13

FROM cgr.dev/chainguard/wolfi-base:latest AS base
ARG PYTHON
RUN apk add --no-cache git bash libstdc++ zsh openssh-client openssh-keygen curl "python-${PYTHON}" "py${PYTHON}-pip"
RUN adduser -D -s /bin/zsh agent

FROM base AS dev
ARG PYTHON
COPY requirements.txt /tmp/requirements.txt
# The secret exists in this step only. Without it, pip uses the public index.
RUN --mount=type=secret,id=PIP_INDEX_URL,env=PIP_INDEX_URL,required=false \
    "python${PYTHON}" -m venv /opt/venv && \
    /opt/venv/bin/pip install --no-cache-dir -r /tmp/requirements.txt
ENV PATH="/opt/venv/bin:${PATH}" CLAUDE_CONFIG_DIR=/home/agent/.claude
# The agent CLI is the last large layer.
RUN apk add --no-cache nodejs-24 npm && \
    npm install -g --no-fund --no-audit --allow-scripts=@anthropic-ai/claude-code @anthropic-ai/claude-code
ENV NPM_CONFIG_UPDATE_NOTIFIER=false DISABLE_AUTOUPDATER=1
