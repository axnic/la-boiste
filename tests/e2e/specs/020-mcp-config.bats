#!/usr/bin/env bats
# MCP configuration: what `la-boiste mcp` accepts, writes, links and removes. The following specs rely on the two
# test servers linked here (echo and flaky).

load '../lib/common'

@test "mcp add relie les deux serveurs de test au vMCP" {
  # The supervisor recreates the vMCP on each change: it runs only while the agent-sandbox does.
  ensure_sandbox_up
  run la-boiste mcp add echo http://mcp-echo:8080/mcp
  [ "$status" -eq 0 ]
  run la-boiste mcp add flaky http://mcp-flaky:8081/mcp
  [ "$status" -eq 0 ]
  wait_until 60 vmcp_running
}

@test "le mcp.json de l'essai ne contient que les deux serveurs de test" {
  [ "$(jq -c '.mcpServers | keys' "$BOISTE_MCP_CONFIG")" = '["echo","flaky"]' ]
}

@test "vmcp.yaml pointe sur les MCP de test, pas sur le proxy de l'hôte" {
  grep -q 'url: "http://mcp-echo:8080/mcp"' "$VMCP_YAML"
  grep -q 'url: "http://mcp-flaky:8081/mcp"' "$VMCP_YAML"
  ! grep -q 'host.docker.internal' "$VMCP_YAML"
}

@test "mcp add refuse un nom invalide, des identifiants dans l'URL, un paramètre sensible, un schéma non http et un doublon, sans rien écrire" {
  before=$(files_sum "$BOISTE_MCP_CONFIG" "$VMCP_YAML")
  run la-boiste mcp add Bad_Name http://mcp-echo:8080/mcp
  [ "$status" -ne 0 ]
  [[ "$output" == *"nom invalide"* ]]
  run la-boiste mcp add creds 'http://u:p@mcp-echo:8080/mcp'
  [ "$status" -ne 0 ]
  [[ "$output" == *"identifiants"* ]]
  run la-boiste mcp add tok 'http://mcp-echo:8080/mcp?token=abc'
  [ "$status" -ne 0 ]
  [[ "$output" == *"nom sensible"* ]]
  run la-boiste mcp add ftp 'ftp://mcp-echo/mcp'
  [ "$status" -ne 0 ]
  [[ "$output" == *"schéma"* ]]
  run la-boiste mcp add echo http://autre:8080/mcp
  [ "$status" -ne 0 ]
  [[ "$output" == *"déjà dans"* ]]
  [ "$before" = "$(files_sum "$BOISTE_MCP_CONFIG" "$VMCP_YAML")" ]
}

@test "mcp remove retire un backend, régénère vmcp.yaml, et le superviseur recrée le vMCP" {
  run la-boiste mcp add tmp http://mcp-tmp:9000/mcp
  [ "$status" -eq 0 ]
  grep -q 'mcp-tmp' "$VMCP_YAML"
  before=$(compose ps -aq vmcp)
  run la-boiste mcp remove tmp
  [ "$status" -eq 0 ]
  ! grep -q 'mcp-tmp' "$VMCP_YAML"
  # The CLI does not run compose: the new container is the supervisor's doing, done before the command returns.
  [ "$before" != "$(compose ps -aq vmcp)" ]
  vmcp_running
  [ "$(jq -c '.mcpServers | keys' "$BOISTE_MCP_CONFIG")" = '["echo","flaky"]' ]
}

@test "mcp.json et vmcp.yaml sont en 0600, et vmcp.yaml.bak garde la version d'avant le dernier changement" {
  has_mode "$BOISTE_MCP_CONFIG" 600
  has_mode "$VMCP_YAML" 600
  [ -f "$VMCP_YAML.bak" ]
  has_mode "$VMCP_YAML.bak" 600
  # The .bak is the file before the last change (mcp remove tmp): it still names mcp-tmp, the live one does not.
  grep -q 'mcp-tmp' "$VMCP_YAML.bak"
  ! grep -q 'mcp-tmp' "$VMCP_YAML"
}

@test "une entrée désactivée ou stdio n'est jamais reliée au vMCP" {
  saved="$BATS_TEST_TMPDIR/mcp.json"
  cp "$BOISTE_MCP_CONFIG" "$saved"
  jq '.mcpServers += {"off": {"type": "http", "url": "http://mcp-off:9000/mcp", "disabled": true},
                       "local": {"command": "npx", "args": ["some-mcp"]}}' "$saved" >"$BOISTE_MCP_CONFIG"
  # mcp remove regenerates vmcp.yaml from the whole mcp.json: the two extra entries are read and must be left out.
  run la-boiste mcp remove flaky
  local st=$status
  local leaked=0
  grep -qE 'mcp-off|npx' "$VMCP_YAML" && leaked=1
  # Back to the two test servers: the saved file still has flaky, so drop it, then add it again (this regenerates vmcp.yaml).
  jq 'del(.mcpServers.flaky)' "$saved" >"$BOISTE_MCP_CONFIG"
  la-boiste mcp add flaky http://mcp-flaky:8081/mcp >/dev/null
  [ "$st" -eq 0 ]
  [ "$leaked" -eq 0 ]
  grep -q 'mcp-flaky' "$VMCP_YAML"
}

@test "mcp list liste les entrées avec leur état et le bilan, sans rien demander ni écrire" {
  before=$(cat "$BOISTE_MCP_CONFIG")
  run la-boiste mcp list
  [ "$status" -eq 0 ]
  [[ "$output" == *"echo"* ]]
  [[ "$output" == *"flaky"* ]]
  [[ "$output" == *"MCP joignable(s), "* ]]
  [[ "$output" == *"en échec"* ]]
  [ "$before" = "$(cat "$BOISTE_MCP_CONFIG")" ]
}

@test "mcp sans sous-commande et mcp suggest n'existent plus" {
  run la-boiste mcp
  [ "$status" -ne 0 ]
  run la-boiste mcp suggest echo
  [ "$status" -ne 0 ]
}
