# Network guard of the agent-sandbox: owns the network of `agent-sandbox` (network_mode: service:guard) and
# refuses the host loopback (host.docker.internal, resolved at startup). Nothing else: iptables, then sleep.
# Pinned base image version (dated). The rule is set at each start of the guard.
FROM debian:trixie-20261104-slim@sha256:a72b4433de1cf7d6bae0c4cee74d0547f58601a643b3375f070c51600d63b6b2
RUN apt-get update \
 && apt-get install -y --no-install-recommends iptables \
 && rm -rf /var/lib/apt/lists/*
# Sleep infinity keeps the network alive; `init: true` (compose) answers SIGTERM.
COPY --chmod=0755 guard-entrypoint.sh /usr/local/bin/guard-entrypoint.sh
ENTRYPOINT ["/usr/local/bin/guard-entrypoint.sh"]
