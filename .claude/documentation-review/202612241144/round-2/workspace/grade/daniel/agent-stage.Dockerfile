# Append this stage to the end of your dev container Dockerfile, unchanged above it.
# Replace "devcontainer" in the FROM line with the name of your dev container stage
# (or drop "AS devcontainer" from your last FROM and use that name here).
#
# Requirements of la boiste (see examples/custom-dockerfile/README.md):
#   - a user "agent" with uid 1000 (node:22-bookworm has "node" at 1000: renamed below)
#   - a system CA store
#   - "root" as the last user (no USER line after this stage)

FROM devcontainer AS agent

# Your dev container may end with "USER node": the steps below need root.
USER root

# git, zsh and ssh for the agent. ca-certificates is in the base image already.
RUN apt-get update \
 && apt-get install -y --no-install-recommends git zsh openssh-client curl ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && groupmod -n agent node \
 && usermod -l agent -d /home/agent -m -s /bin/zsh node

# Claude Code last: it is the largest layer. Not pinned: a rebuild can keep an old version.
RUN npm install -g --no-fund --no-audit --allow-scripts=@anthropic-ai/claude-code @anthropic-ai/claude-code
ENV NPM_CONFIG_UPDATE_NOTIFIER=false DISABLE_AUTOUPDATER=1

# Check before the first start: any absolute path in your dev container that
# points to /home/node (PNPM_HOME, PATH, NVM_DIR...) must now point to /home/agent.
# No USER line here: root stays the last user.
