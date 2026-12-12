# Rootless Docker, the daemon the agent-sandbox drives through its socket (DOCKER_HOST). Its containers run in a user
# namespace of this daemon, never on the host: the daemon has no host mount and no published port. The runtime
# directory is created here, owned by uid 1000 (the rootless user), so the named volume that holds the socket starts
# with that owner.
FROM docker:28-dind-rootless@sha256:7c3e797187e43738220462658f4586572cbd3bf009f728b21e34d9c5c06ce431

USER root
# The image store is a named volume, copied with this owner on its first use (compose).
RUN mkdir -p /run/user/1000 /home/rootless/.local/share/docker \
 && chown -R 1000:1000 /run/user/1000 /home/rootless/.local
ENV XDG_RUNTIME_DIR=/run/user/1000
USER rootless
