#!/usr/bin/env bats
# The supervisor on the host: wake is idempotent, the status reads the supervisor's checks and fails on a backend that is down, and the
# supervisor leaves when the agent-sandbox container stops without restarting the agent-sandbox.

load '../lib/common'

@test "la-boiste wake est idempotent : un second appel ne lance pas un second superviseur" {
  supervisor_up
  started=$(grep -c 'superviseur prêt' "$BOISTE_STATE/supervisor.log")
  run la-boiste wake
  [ "$status" -eq 0 ]
  supervisor_up
  [ "$(grep -c 'superviseur prêt' "$BOISTE_STATE/supervisor.log")" -eq "$started" ]
}

@test "la-boiste status lit les checks du superviseur : agent-sandbox et registry en marche" {
  run la-boiste status
  [ "$status" -eq 0 ]
  [[ "$output" == *"agent-sandbox"* ]]
  [[ "$output" == *"registry"* ]]
}

@test "le superviseur joint l'la-boiste-agent en mTLS : son check est vert, et le CLI de l'agent aussi" {
  run la-boiste status
  [ "$status" -eq 0 ]
  [[ "$output" == *"la-boiste-agent"* ]]
  run ssh_sandbox 'BOISTE_LANG=fr la-boiste-agent status'
  [ "$status" -eq 0 ]
}

@test "la-boiste status sort en erreur et nomme le backend en panne (flaky)" {
  wait_until 120 flaky_failing
  run la-boiste status
  [ "$status" -ne 0 ]
  [[ "$output" == *"mcp flaky"* ]]
}

@test "agent-sandbox arrêté : le superviseur sort seul, sans relancer l'agent-sandbox, et le journal le dit" {
  run compose stop agent-sandbox
  [ "$status" -eq 0 ]
  wait_until 150 supervisor_stopped
  grep -q 'agent-sandbox : conteneur arrêté, le superviseur sort' "$BOISTE_STATE/supervisor.log"
  sandbox_stopped
}

@test "la-boiste up relance l'agent-sandbox, et wake relance le superviseur" {
  run la-boiste up
  [ "$status" -eq 0 ]
  wait_until 240 sandbox_healthy
  run la-boiste wake
  [ "$status" -eq 0 ]
  supervisor_up
}
