package lb
name: "noport"
sandbox: {
	image: from: mise: harness: claude: true
	allowOutbound: ["github.com", "api.anthropic.com:443"]
}
