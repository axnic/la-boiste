#!/usr/bin/env bats
# The last backend: once the only remaining backend is removed, vmcp.yaml keeps the built-in backend (the vMCP always runs), and
# the vMCP and the agent-sandbox stay up. The placeholder is not listed, so the status shows no MCP linked.

load '../lib/common'

@test "retirer le dernier backend garde le vMCP debout avec son backend intégré, l'agent-sandbox reste debout" {
  # The idle stop of 068 left the stack down: the removals reload a running supervisor, so the stack comes back first.
  ensure_sandbox_up
  run la-boiste mcp remove flaky
  [ "$status" -eq 0 ]
  run la-boiste mcp remove echo
  [ "$status" -eq 0 ]
  wait_until 60 vmcp_running
  grep -q 'name: builtin' "$VMCP_YAML"
  [ "$(jq '.mcpServers | length' "$BOISTE_MCP_CONFIG")" -eq 0 ]
  sandbox_running
}
