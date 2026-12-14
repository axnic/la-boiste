#!/usr/bin/env bats
# What a agent-sandbox client sees. The checks go through the agent-sandbox: the vMCP answers there, lists the tools of mcp-echo only,
# and calls them. The supervisor reads each backend's state from the vMCP's health check, through the agent-sandbox: mcp-echo must be
# healthy and mcp-flaky unhealthy in share/status, and la-boiste must never restart mcp-flaky.

load '../lib/common'

@test "le vMCP répond à initialize et à tools/list depuis l'agent-sandbox" {
  run vmcp_rpc tools/list
  [ "$status" -eq 0 ]
  echo "$output" | jq -e '.result.tools | length > 0'
}

@test "tools/list ne liste que les outils de mcp-echo, préfixés echo_" {
  run vmcp_rpc tools/list
  [ "$status" -eq 0 ]
  echo "$output" | jq -e '[.result.tools[].name] | index("echo_echo") != null'
  echo "$output" | jq -e '[.result.tools[].name] | all(startswith("flaky_") | not)'
}

@test "tools/call traverse le vMCP jusqu'à mcp-echo" {
  run vmcp_rpc tools/call '{"name":"echo_echo","arguments":{"message":"e2e-ping"}}'
  [ "$status" -eq 0 ]
  echo "$output" | jq -e '.result.content[0].text == "e2e-ping"'
}

@test "le superviseur lit mcp-echo healthy et mcp-flaky unhealthy dans share/status" {
  run la-boiste up
  [ "$status" -eq 0 ]
  wait_until 180 status_as_expected
}

@test "la-boiste ne relance jamais mcp-flaky, même quand le superviseur fait un tour" {
  before_ts=$(jq -r .updated_at "$BOISTE_STATE/share/status")
  before=$(docker inspect -f '{{.State.StartedAt}} {{.RestartCount}}' "$(compose ps -aq mcp-flaky)")
  wait_until 150 status_changed "$before_ts"
  after=$(docker inspect -f '{{.State.StartedAt}} {{.RestartCount}}' "$(compose ps -aq mcp-flaky)")
  [ "$before" = "$after" ]
}

@test "share/status est un JSON complet, sans aucun secret" {
  f="$BOISTE_STATE/share/status"
  jq -e '.started and .updated_at and (.vmcp.state | type == "string") and (.registry.state | type == "string")' "$f"
  ! grep -qiE 'token|password|secret' "$f"
}

@test "share/status est en lecture seule dans l'agent-sandbox" {
  run sandbox_exec sh -c 'echo x >> /run/boiste/status'
  [ "$status" -ne 0 ]
}

# mcp add and mcp remove send SIGHUP to the running supervisor: share/status follows within 20 s, where the next round would take
# up to 60 s. The log names each reload, so the test tells the signal from a round.
@test "mcp add puis mcp remove : le superviseur relit mcp.json par SIGHUP, share/status suit en moins de 20 s" {
  run la-boiste up
  [ "$status" -eq 0 ]
  reloads=$(grep -c 'backends relus' "$BOISTE_STATE/supervisor.log" || true)
  run la-boiste mcp add sighup http://mcp-sighup:9100/mcp
  [ "$status" -eq 0 ]
  wait_until 20 backend_listed sighup
  run la-boiste mcp remove sighup
  [ "$status" -eq 0 ]
  wait_until 20 backend_unlisted sighup
  [ "$(grep -c 'backends relus' "$BOISTE_STATE/supervisor.log")" -ge $((reloads + 2)) ]
}

# The agent reads its backends from its own gRPC server, not from share/status: the tools of mcp-echo are listed there, and
# none of mcp-flaky's. The gRPC server needs mTLS, which is not wired yet, so the spec is skipped until it runs.
@test "la-boiste-agent status liste les outils de mcp-echo, et aucun de mcp-flaky" {
  skip "le serveur de l'agent ne démarre pas sans mTLS"
  run sandbox_agent env BOISTE_LANG=fr la-boiste-agent status
  [[ "$output" == *"MCP echo"* ]]
  [[ "$output" != *"MCP flaky"* ]]
}
