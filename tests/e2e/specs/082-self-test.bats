#!/usr/bin/env bats
# la-boiste-agent status, from inside the agent-sandbox: the agent's gRPC server runs beside sshd and answers the checks of the agent.
# The server reads the CA key as la-boiste-agent only: the agent user cannot read it, so the agent's own commands cannot reach the checks
# and say so.

load '../lib/common'

@test "_ serve refuse de démarrer sans la clé de la CA (l'agent ne la lit pas), et le dit" {
  ensure_sandbox_up
  run sandbox_agent env BOISTE_LANG=fr la-boiste-agent _ serve
  [ "$status" -eq 1 ]
  [[ "$output" == *"clé de la CA"* ]]
}

@test "status : la commande de l'agent passe par son serveur, qui tient la clé de la CA, et sort à 0" {
  ensure_sandbox_up
  run sandbox_agent env BOISTE_LANG=fr la-boiste-agent status
  [ "$status" -eq 0 ]
  [[ "$output" == *"État OK"* ]]
}

@test "l'agent-sandbox a son binaire la-boiste-agent, et claude au chemin BOISTE_CLAUDE (hors mise)" {
  sandbox_running
  sandbox_exec test -x /usr/local/bin/la-boiste-agent
  sandbox_exec sh -c 'test -x "$BOISTE_CLAUDE"'
}

@test "status liste le vMCP, le registre, BuildKit et les outils de chaque backend" {
  ensure_sandbox_up
  run la-boiste status
  [[ "$output" == *"vmcp"* ]]
  [[ "$output" == *"registre"* ]]
  [[ "$output" == *"buildkit"* ]]
  [[ "$output" == *"mcp echo"* ]]
}

@test "status sort en erreur si le vMCP est arrêté" {
  ensure_sandbox_up
  compose stop vmcp
  run la-boiste status
  compose start vmcp
  wait_until 60 vmcp_running
  [ "$status" -ne 0 ]
  [[ "$output" == *"vmcp"* ]]
}

@test "le MOTD répond en moins de 500 ms : il lit les derniers checks de l'agent, sans attendre les probes" {
  sandbox_running
  wait_until 60 sandbox_exec sh -c 'la-boiste-agent motd >/dev/null 2>&1'
  # Measured inside the container: the docker exec round trip is not the banner's time.
  run sandbox_exec sh -c 's=$(date +%s%N); la-boiste-agent motd >/dev/null 2>&1; e=$(date +%s%N); echo $(( (e - s) / 1000000 ))'
  [ "$status" -eq 0 ]
  [ "$(printf '%s\n' "$output" | tail -n 1)" -lt 500 ]
}
