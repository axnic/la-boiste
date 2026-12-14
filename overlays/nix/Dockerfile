# syntax=docker/dockerfile:1
# Nix par-dessus l'image de l'agent-sandbox. `base` est cette image (compose, `additional_contexts` dans
# compose.override.yaml).
FROM base

# Version fixée. Choisis-en une sur https://releases.nixos.org et vérifie-la avant de reconstruire.
ARG NIX_VERSION=2.28.3

# /nix est créé par root, puis donné à agent. L'installation « single-user » tourne en agent, sans démon.
USER root
RUN install -d -m 0755 -o agent -g agent /nix

USER agent
WORKDIR /home/agent
# Pas de modification des profils du shell : le PATH est réglé plus bas.
RUN NIX_INSTALLER_NO_MODIFY_PROFILE=1 sh -c "curl -fsSL https://releases.nixos.org/nix/nix-${NIX_VERSION}/install | sh -s -- --no-daemon --yes"
ENV PATH=/home/agent/.nix-profile/bin:$PATH

# L'image de base finit en root (entrypoint) : on rend la main dans le même état.
USER root
