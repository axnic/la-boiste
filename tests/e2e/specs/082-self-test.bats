#!/usr/bin/env bats
# boiste-agent status, from inside the agent-sandbox: the agent's gRPC server runs beside sshd and answers the checks of the agent.
# The server reads the CA key as boiste-agent only: the agent user cannot read it, so the agent's own commands cannot reach the checks
# and say so.

load '../lib/common'

@test "_ serve refuse de démarrer sans la clé de la CA (l'agent ne la lit pas), et le dit" {
  ensure_sandbox_up
  run sandbox_agent env BOISTE_LANG=fr boiste-agent _ serve
  [ "$status" -eq 1 ]
  [[ "$output" == *"clé de la CA"* ]]
}

@test "status : la commande de l'agent passe par son serveur, qui tient la clé de la CA, et sort à 0" {
  ensure_sandbox_up
  run sandbox_agent env BOISTE_LANG=fr boiste-agent status
  [ "$status" -eq 0 ]
  [[ "$output" == *"État OK"* ]]
}

@test "l'hôte n'a pas le binaire de l'agent : boiste-agent n'existe que dans l'agent-sandbox" {
  [ ! -e "${E2E_BOISTE%/*}/boiste-agent" ]
}

@test "status liste le vMCP, le registre, BuildKit et les outils de chaque backend" {
  ensure_sandbox_up
  run boiste status
  [[ "$output" == *"vMCP"* ]]
  [[ "$output" == *"registre"* ]]
  [[ "$output" == *"BuildKit"* ]]
  [[ "$output" == *"mcp echo"* ]]
}

@test "status sort en erreur si le vMCP est arrêté" {
  ensure_sandbox_up
  compose stop vmcp
  run boiste status
  compose start vmcp
  wait_until 60 vmcp_running
  [ "$status" -ne 0 ]
  [[ "$output" == *"vMCP"* ]]
}
