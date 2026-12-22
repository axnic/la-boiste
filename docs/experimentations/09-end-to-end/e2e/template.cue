// The one template of experiment 09: the whole sandbox of the PRD
// validation plan. It holds no secret value. The run adds one line, the
// public key of the test agent: ssh: agent: allow: ["ssh-ed25519 ..."].

image: managed: {
	shell: "bash"
	packages: {
		"openssh-client": "latest" // git over SSH
		"openssh-keygen": "latest" // git commit signing with gpg.format ssh
		curl:             "latest"
	}
	features: docker: {}
}

resources: {cpus: 2, memory: "3G"}

volumes: {
	"/home/agent/work":   named: "work"  // the projects
	"/home/agent/orca":   named: "orca"  // the worktrees that Orca makes
	"/home/agent/.orcad": named: "orcad" // the data of the Orca server
	"/var/lib/docker": {named: "docker", kind: "disk", size: "4G"}
}

git: {name: "LB E2E", email: "e2e@lb.test", sign: true}

// Egress of the agent VM. Docker pulls go through the registry proxy of the
// host, not through this list.
network: allow: "example.com": true

mcp: tools: {
	image: dockerfile: inline: "FROM alpine:3.21"
	port: 8080
	network: allow: "example.com": true
	secrets: MCP_TOKEN: {from: env: "LB_E2E_MCP_TOKEN", allow: ["example.com"]}
}
