package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise"
)

name: "t1"
volumes: claude: kind: "dir"
sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude}).#use & {
	allowOutbound: ["api.example.com:443"]
	secrets: API_KEY: {
		from: file: "./secrets/api-key"
		sendTo: ["api.example.com"]
	}
}
