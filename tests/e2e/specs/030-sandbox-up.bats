#!/usr/bin/env bats
# la-boiste up on the copy: the build, the agent-sandbox healthy, the vMCP running. The guard, the ports
# and the hardening are checked here, on the running containers.

load '../lib/common'

@test "up construit l'agent-sandbox, puis démarre l'agent-sandbox et le vMCP" {
  run la-boiste up
  [ "$status" -eq 0 ]
}

@test "l'agent-sandbox devient healthy et le vMCP tourne" {
  wait_until 240 sandbox_healthy
  wait_until 60 vmcp_running
}

@test "le garde refuse le loopback de l'hôte (host.docker.internal) : la règle REJECT compte les paquets de l'agent-sandbox" {
  ip=$(compose exec -T guard getent hosts host.docker.internal | awk '{print $1; exit}')
  [ -n "$ip" ]
  before=$(compose exec -T guard iptables -nvL OUTPUT | awk -v ip="$ip" '$0 ~ ip {print $1; exit}')
  run sandbox_exec curl -sS -m 5 "http://$ip:9/"
  [ "$status" -ne 0 ]
  after=$(compose exec -T guard iptables -nvL OUTPUT | awk -v ip="$ip" '$0 ~ ip {print $1; exit}')
  [ -n "$before" ]
  [ "$after" -gt "$before" ]
}

@test "l'agent-sandbox n'a pas NET_ADMIN : il ne peut pas réécrire les règles du garde" {
  cap=$(sandbox_exec awk '/^CapEff/ {print $2}' /proc/self/status)
  (( ((0x$cap >> 12) & 1) == 0 ))
}

@test "ssh n'est publié que sur 127.0.0.1 (port BOISTE_SSH_PORT), et le vMCP ne publie aucun port" {
  [ "$(compose port guard 22)" = "127.0.0.1:$BOISTE_SSH_PORT" ]
  [ -z "$(compose port vmcp 4483)" ]
  run curl -sS -m 3 http://127.0.0.1:4483/health
  [ "$status" -ne 0 ]
}

@test "l'agent-sandbox est durci : cap_drop ALL, no-new-privileges, et aucun dépôt de l'hôte monté" {
  id=$(sandbox_id)
  [ "$(docker inspect -f '{{json .HostConfig.CapDrop}}' "$id")" = '["ALL"]' ]
  docker inspect -f '{{json .HostConfig.SecurityOpt}}' "$id" | grep -q 'no-new-privileges'
  # The repo is never mounted. The CA of the gRPC link comes from the state dir (run/pki), not from the repo: its certificate only.
  bad=$(mounts_of "$id" | grep -E "^$E2E_REPO(/|\$)" || true)
  [ -z "$bad" ]
  mounts_of "$id" | grep -qxF "$BOISTE_STATE/run/pki/ca.crt"
  ! mounts_of "$id" | grep -qxF "$BOISTE_STATE/run/pki"
}
