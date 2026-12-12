#!/bin/sh
# Runs inside the agent-sandbox, fed to `sh -s` by vmcp_rpc in lib/common.bash. It opens an MCP session on the vMCP
# (http://vmcp:4483/mcp), sends the notifications/initialized notice, then one request, and prints its answer.
# Usage: sh -s -- METHOD [PARAMS_JSON]. The vMCP answers in JSON or with an SSE `data:` line: both are unwrapped.
set -eu

URL=http://vmcp:4483/mcp
TYPE='Content-Type: application/json'
ACCEPT='Accept: application/json, text/event-stream'

method=$1
params=${2:-}
[ -n "$params" ] || params='{}'

session=$(curl -fsS -D - -o /dev/null -X POST "$URL" -H "$TYPE" -H "$ACCEPT" \
	-d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"e2e","version":"0"}}}' |
	tr -d '\r' | sed -n 's/^[Mm]cp-[Ss]ession-[Ii]d: //p')
[ -n "$session" ] || {
	echo "vmcp-rpc: pas de Mcp-Session-Id dans la réponse d'initialize" >&2
	exit 1
}

curl -fsS -o /dev/null -X POST "$URL" -H "$TYPE" -H "$ACCEPT" -H "Mcp-Session-Id: $session" \
	-d '{"jsonrpc":"2.0","method":"notifications/initialized"}'

curl -fsS -X POST "$URL" -H "$TYPE" -H "$ACCEPT" -H "Mcp-Session-Id: $session" \
	-d "{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"$method\",\"params\":$params}" |
	sed -n -e 's/^data: //p' -e '/^{/p'
