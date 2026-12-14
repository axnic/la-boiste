#!/usr/bin/env bats
# down stops every service of the stack (agent-sandbox, vMCP, guard, registry, buildkit), then the supervisor. It keeps the volumes: the Claude login, the host identity and the work are
# named volumes, and down does not remove them. The test MCP servers are not the agent-sandbox's: run.sh removes them.

load '../lib/common'

@test "down arrête tous les services du projet, le superviseur, et garde tous les volumes" {
  before=$(docker volume ls -q | grep "^${E2E_PROJECT}_" | sort)
  [ -n "$before" ]
  run la-boiste down
  [ "$status" -eq 0 ]
  wait_until 120 sandbox_stopped
  wait_until 60 vmcp_stopped
  wait_until 30 supervisor_stopped
  for svc in guard registry buildkit; do
    wait_until 60 bash -c "! docker ps -q --filter label=com.docker.compose.project=${E2E_PROJECT} --filter label=com.docker.compose.service=$svc | grep -q ."
  done
  after=$(docker volume ls -q | grep "^${E2E_PROJECT}_" | sort)
  [ "$before" = "$after" ]
}

@test "après down, la-boiste status montre le superviseur arrêté, et l'agent-sandbox est arrêtée" {
  run la-boiste status
  [[ "$output" == *"Superviseur arrêté"* ]]
  sandbox_stopped
}
