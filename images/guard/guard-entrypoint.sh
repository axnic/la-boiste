#!/bin/sh
# Network guard of the agent-sandbox. Refuses the host loopback, at the address that host.docker.internal takes in this
# container: 0.250.250.254 with Docker Desktop, the address Docker gives to host-gateway on Linux (compose.yaml).
# The ready file is written only once the rule is set: the agent-sandbox waits for it (depends_on).
set -eu
rm -f /run/guard.ready
ip=$(getent hosts host.docker.internal | awk '{print $1; exit}')
if [ -z "$ip" ]; then
	echo "guard: host.docker.internal ne se résout pas, aucune règle posée" >&2
	exit 1
fi
# OUTPUT: the namespace itself (the agent, or the Docker daemon). FORWARD: the containers nested in it, whose packets
# are routed through it and never leave by OUTPUT.
iptables -I OUTPUT -d "$ip" -j REJECT
iptables -I FORWARD -d "$ip" -j REJECT
touch /run/guard.ready
exec sleep infinity
