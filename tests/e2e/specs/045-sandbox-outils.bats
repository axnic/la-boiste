#!/usr/bin/env bats
# What the host and the agent-sandbox report about themselves: the place guard, status, the host's doctor, the motd, and the
# managed Claude profile the agent-sandbox installs at each start. The agent's status and motd read its gRPC server, which
# needs mTLS: until it runs, both report the agent as unreachable.

bats_require_minimum_version 1.5.0
load '../lib/common'

@test "garde de lieu : la-boiste est absent de l'agent-sandbox, la-boiste-agent sort avec 2 sur une commande de l'hôte ; status marche des deux côtés" {
  # The image's sh (dash) returns 127 when the command is missing.
  run -127 sandbox_exec sh -c 'command -v la-boiste'
  run sandbox_exec env BOISTE_LANG=fr la-boiste-agent supervisor run
  [ "$status" -eq 2 ]
  run sandbox_exec env BOISTE_LANG=fr la-boiste-agent mcp add x http://mcp-echo:8080/mcp
  [ "$status" -eq 2 ]
  run la-boiste motd
  [ "$status" -eq 2 ]
  [[ "$output" == *"se lance sur l'agent-sandbox"* ]]
  run sandbox_exec env BOISTE_LANG=fr la-boiste-agent status
  [ "$status" -ne 2 ]
  [[ "$output" == *"agent"* ]]
}

# The vMCP reports a backend as unknown for a moment after its state changes: the check waits for unhealthy, as 040 does.

@test "status affiche le superviseur, le vMCP, chaque backend, l'agent-sandbox ; il sort en erreur si un backend est KO" {
  wait_until 120 flaky_failing
  run la-boiste status
  [[ "$output" == *"superviseur"*"en marche depuis"* ]]
  [[ "$output" == *"vMCP"* ]]
  echo "$output" | grep -qE '^✓ +mcp echo'
  echo "$output" | grep -qE '^✗ +mcp flaky'
  echo "$output" | grep -qE '^✓ +agent-sandbox +en marche'
  [ "$status" -ne 0 ]
}

@test "motd affiche l'utilisateur, les contrôles de l'agent, le disque et la charge ; il sort en 0 même si l'agent est injoignable" {
  run sandbox_exec env BOISTE_LANG=fr la-boiste-agent motd
  [ "$status" -eq 0 ]
  for label in "utilisateur" "agent" "disque (~/work)" "charge"; do
    [[ "$output" == *"$label"* ]]
  done
}

@test "le profil géré est copié dans /etc/claude-code à l'identique de l'image" {
  for pair in CLAUDE.md:usr/share/boiste/profile/CLAUDE.md \
    managed-mcp.json:etc/claude-code/managed-mcp.json; do
    name=${pair%%:*}
    src="$E2E_REPO/images/agent-sandbox/fs/${pair#*:}"
    [ "$(sandbox_exec cat "/etc/claude-code/$name")" = "$(cat "$src")" ]
  done
}
