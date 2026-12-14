# Agent agent-sandbox: sshd + Claude Code + zsh + mise + docker CLI/buildx (BuildKit sidecar). No personal
# configuration and no credentials: MCP servers come from the vMCP.
# A client connects to it over SSH (la-boiste alias, 127.0.0.1:2222, user `agent`).
# trixie: rtk needs glibc >= 2.39 (bookworm has 2.36).

# Build stage: the agent-sandbox's binary. Pinned by digest to golang 1.26.12 (go.mod: go 1.26.0; the patch must be
# >= 1.26.11, the stdlib fixes). The tag name is not checked against Docker Hub: the digest is what is pulled.
# No GOOS/GOARCH: the image builds for its own platform (linux/arm64 on the host).
FROM golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS build
WORKDIR /src
# Named paths only (M8): never COPY . . here.
COPY go.mod go.sum ./
COPY cmd/ cmd/
COPY internal/ internal/
COPY pkg/ pkg/
RUN CGO_ENABLED=0 go build -trimpath -o /out/la-boiste-agent ./cmd/la-boiste-agent

FROM debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0

# Versions and checksums are pinned: a rebuild gives the same tools. mise's binary is checked against its release checksums.
ARG MISE_VERSION=v2026.11.8
ARG MISE_SHA256_X64=32b6abe844efa43d37d7ac4ed21d2ec41e9479d66feb19b0db8d2c548cd6e36d
ARG MISE_SHA256_ARM64=0de1450dcc3f838e372e05e8c5231423760ad3f22d14275ef340bc0a250303ce
ARG CLAUDE_VERSION=2.1.341
ARG NODE_VERSION=26.15.0
ARG FZF_VERSION=0.75.0
ARG KUBECTL_VERSION=1.37.4
ARG GITLEAKS_VERSION=8.30.1
ARG RTK_VERSION=1.3.0
ARG CRANE_VERSION=0.22.1
ARG HELM_VERSION=4.3.3
ARG GH_VERSION=2.107.0
# known_hosts lines (verified by hand) for the git hosts the agent pushes to. Empty: the image trusts no host.
ARG GIT_KNOWN_HOSTS=""
ENV DEBIAN_FRONTEND=noninteractive

# perl: /usr/bin/perl, which the relay e2e spec copies. zsh: the agent's login shell.
# Docker CLI + buildx from Docker's apt repository, its key checked against the fingerprint of Docker's release key
# (images are built by the buildkit service, never through the host's Docker socket).
# hadolint ignore=DL4006
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      openssh-server git curl ca-certificates gnupg unzip xz-utils procps less jq libatomic1 perl zsh \
 && curl -fsSL -o /tmp/docker.gpg.asc https://download.docker.com/linux/debian/gpg \
 && [ "$(gpg --show-keys --with-colons --with-fingerprint /tmp/docker.gpg.asc | awk -F: '$1 == "fpr" { print $10; exit }')" = 9DC858229FC7DD38854AE2D88D81803C0EBFCD88 ] \
 && gpg --dearmor -o /usr/share/keyrings/docker.gpg /tmp/docker.gpg.asc && rm -f /tmp/docker.gpg.asc \
 && echo "deb [signed-by=/usr/share/keyrings/docker.gpg] https://download.docker.com/linux/debian trixie stable" \
      > /etc/apt/sources.list.d/docker.list \
 && apt-get update && apt-get install -y --no-install-recommends docker-ce-cli docker-buildx-plugin \
 && rm -rf /var/lib/apt/lists/* \
 && printf "%s\n" "${GIT_KNOWN_HOSTS}" > /etc/ssh/ssh_known_hosts \
 && case "$(dpkg --print-architecture)" in \
      amd64) mise_arch=x64; mise_sha=${MISE_SHA256_X64} ;; \
      arm64) mise_arch=arm64; mise_sha=${MISE_SHA256_ARM64} ;; \
      *) echo "architecture non prise en charge" >&2; exit 1 ;; \
    esac \
 && curl -fsSL -o /usr/local/bin/mise "https://github.com/jdx/mise/releases/download/${MISE_VERSION}/mise-${MISE_VERSION}-linux-${mise_arch}" \
 && echo "${mise_sha}  /usr/local/bin/mise" | sha256sum -c - \
 && chmod 755 /usr/local/bin/mise \
 && useradd -m -u 1000 -s /usr/bin/zsh agent \
 && usermod -p '*' agent \
 && useradd --system --no-create-home -s /usr/sbin/nologin -U boiste-agent \
 && mkdir -p /run/sshd /etc/ssh/keys /home/agent/work /home/agent/.claude /home/agent/.config/git \
 && chown 1000:1000 /home/agent/work /home/agent/.claude /home/agent/.config /home/agent/.config/git \
 && install -d -m 0755 -o root -g root /etc/boiste/pki \
 && install -d -m 0700 -o root -g root /etc/boiste/private

# The runtimes live under /runtimes, not in the agent's home: the home holds no volume, the runtimes volume does
# (compose.yaml). mise and the tools it installs, and claude, which mise does not manage: its own npm prefix.
RUN install -d -o 1000 -g 1000 /runtimes/mise /runtimes/claude

USER agent
WORKDIR /home/agent
ENV MISE_EXPERIMENTAL=1 \
    MISE_YES=1 \
    MISE_DATA_DIR=/runtimes/mise \
    BOISTE_CLAUDE=/runtimes/claude/node_modules/@anthropic-ai/claude-code/bin/claude.exe \
    PATH=/runtimes/mise/shims:/runtimes/claude/node_modules/.bin:/home/agent/.local/bin:$PATH

# Tools for the agent, installed by mise: their shims are on the PATH (see above). claude is not one of them.
RUN mkdir -p ~/.config/mise \
 && mise install node@${NODE_VERSION} fzf@${FZF_VERSION} kubectl@${KUBECTL_VERSION} gitleaks@${GITLEAKS_VERSION} rtk@${RTK_VERSION} crane@${CRANE_VERSION} helm@${HELM_VERSION} gh@${GH_VERSION} \
 && printf '[tools]\nnode = "%s"\nfzf = "%s"\nkubectl = "%s"\ngitleaks = "%s"\nrtk = "%s"\ncrane = "%s"\nhelm = "%s"\ngh = "%s"\n' \
      "$NODE_VERSION" "$FZF_VERSION" "$KUBECTL_VERSION" "$GITLEAKS_VERSION" "$RTK_VERSION" "$CRANE_VERSION" "$HELM_VERSION" "$GH_VERSION" > ~/.config/mise/config.toml \
 && mise reshim

# claude, from its npm package, with the node of mise. Its binary is native: it runs without node, but npm 11 needs the
# approval of its install script, which copies that binary in place. The path is BOISTE_CLAUDE,
# the probe of la-boiste-agent reads it (internal/agent), and boiste-agent runs without a writable home, so no shim.
RUN npm install --prefix /runtimes/claude --no-audit --no-fund @anthropic-ai/claude-code@${CLAUDE_VERSION} \
 && npm install-scripts approve @anthropic-ai/claude-code --prefix /runtimes/claude \
 && test -x /runtimes/claude/node_modules/@anthropic-ai/claude-code/bin/claude.exe

# hadolint ignore=DL3002
USER root

# bash reads /etc/bash.bashrc: it sources /etc/boiste-agent.sh first, as /etc/zsh/zshenv does for zsh.
RUN sed -i '1i . /etc/boiste-agent.sh' /etc/bash.bashrc
# Files added to the image, at their final path under fs/ (modes come from git):
#   /entrypoint.sh, /etc/ssh/sshd_config, /etc/ssh/sshrc + /etc/boiste-agent.sh (fixed SSH agent path
#   ~/.ssh/agent.sock for long-lived client processes), /etc/zsh/zshenv + /etc/zsh/zshrc (the agent's zsh: PATH, mise,
#   history, prompt, MOTD), /home/agent/.zshrc (no settings: it stops zsh's first-run wizard),
#   /etc/profile.d/boiste-path.sh (Debian's /etc/profile resets PATH in login shells),
#   /etc/claude-code (managed Claude config, built from usr/share/boiste/profile (see the RUN below): the vMCP as the only MCP
#   server, every claude.ai connector but Slack denied, managed skills in .claude/skills; root-owned, the
#   agent-sandbox cannot change it),
#   /usr/local/bin (la-boiste-agent from the build stage, the shell MOTD). The host's la-boiste is not in the image.
COPY --from=build /out/la-boiste-agent /usr/local/bin/la-boiste-agent
# zsh completion of la-boiste-agent in the vendor directory of Debian zsh: /etc/zsh/zshrc runs compinit, and that file is
# read whatever ~/.zshrc holds, so the dotfiles that replace ~/.zshrc keep it.
RUN mkdir -p /usr/share/zsh/vendor-completions \
 && /usr/local/bin/la-boiste-agent completion zsh > /usr/share/zsh/vendor-completions/_la-boiste-agent
COPY images/agent-sandbox/fs/ /
# The managed Claude profile, at build (it was written at each start): CLAUDE.md, beside the managed-mcp.json that fs/ already
# holds. The grep refuses a CLAUDE.md that mentions the Orca skills. The dotfiles bring the Claude settings, not the image.
RUN ! grep -qi 'orca skills' /usr/share/boiste/profile/CLAUDE.md \
 && install -m 644 /usr/share/boiste/profile/CLAUDE.md /etc/claude-code/
# COPY makes /home/agent and ~/.zshrc root-owned. The agent owns its home (not recursively: its files keep their
# owners) so that a dotfiles repo can deploy top-level files there, and it owns its own .zshrc. Its ~/.ssh is made
# here too, so the ssh agent socket and the git config volume have a directory to go to.
RUN install -d -m 700 -o 1000 -g 1000 /home/agent/.ssh \
 && chown 1000:1000 /home/agent /home/agent/.zshrc
# The dotfiles repo (mise format) is imported here, at build, from DOTFILES_REPO (.env, through compose). DOTFILES_STAMP
# changes when the repo is set or unset, so this layer runs again: nothing from the repo is read at start.
# A private repo in ssh clones through the host's ssh agent, forwarded by the ssh mount (compose: build.ssh). The
# agent user owns the socket; no key enters the image, and the host keys come from GIT_KNOWN_HOSTS (/etc/ssh/ssh_known_hosts).
ARG DOTFILES_REPO=""
ARG DOTFILES_STAMP=""
RUN --mount=type=ssh,uid=1000,gid=1000 DOTFILES_REPO="$DOTFILES_REPO" DOTFILES_STAMP="$DOTFILES_STAMP" /usr/local/libexec/boiste/dotfiles-import.sh
# The dotfiles' ~/.claude, kept in the image: the claude-home volume hides ~/.claude, and claude-sync (the entrypoint) writes
# this copy over the volume at each start. Nothing is kept when the dotfiles put nothing there.
RUN if [ -d /home/agent/.claude ]; then install -d /usr/share/boiste && cp -a /home/agent/.claude /usr/share/boiste/claude-dotfiles; fi
EXPOSE 22
# sshd, and a default route in the network (a guard restarted without the agent-sandbox leaves none).
HEALTHCHECK --interval=30s --timeout=3s CMD bash -c '</dev/tcp/127.0.0.1/22 && awk "\$2 ~ /^0+\$/ && \$8 ~ /^0+\$/ {f=1} END {exit !f}" /proc/net/route'
ENTRYPOINT ["/entrypoint.sh"]
