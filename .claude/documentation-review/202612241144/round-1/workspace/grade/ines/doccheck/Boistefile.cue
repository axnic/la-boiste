package lb

name: "doccheck"
volumes: work: kind: "dir"
sandbox: {
	image: from: "alpine:3.21"
	allowOutbound: ["api.example.com:443"]
	secrets: API_KEY: {
		from: env: "API_KEY"
		sendTo: ["api.example.com"]
	}
}
