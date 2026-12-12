#!/usr/bin/env bats
# The last backend: once the only remaining backend is removed, vmcp.yaml goes (it exists only with backends), and the
# supervisor stops the vMCP. The agent-sandbox stays up.

load '../lib/common'

@test "retirer le dernier backend supprime vmcp.yaml et arrête le vMCP, l'agent-sandbox reste debout" {
  # The idle stop of 068 left the stack down: the removals reload a running supervisor, so the stack comes back first.
  ensure_sandbox_up
  run boiste mcp remove flaky
  [ "$status" -eq 0 ]
  run boiste mcp remove echo
  [ "$status" -eq 0 ]
  wait_until 60 vmcp_stopped
  [ ! -e "$VMCP_YAML" ]
  [ "$(jq '.mcpServers | length' "$BOISTE_MCP_CONFIG")" -eq 0 ]
  sandbox_running
}
