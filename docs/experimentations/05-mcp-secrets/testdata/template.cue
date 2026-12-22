// Template of the experiment: one MCP server with one secret, a network
// allow list and two read-only mounts. The values known only at run time
// (host paths, upstream port and CA) come from an overlay of the program.
mcp: test: {
	image: dockerfile: inline: "FROM alpine:3.21" // mcptest is written into the VM at start
	port: 8000
	network: {
		// Domain rules also gate DNS: only these names resolve (T8).
		allow: {"example.com": true, "host.microsandbox.internal": true}
		// The fake upstream runs on the host, on one TCP port.
		rules: [{action: "allow", destination: "host", protocols: ["tcp"], ports: [string]}]
		tls: {
			upstreamCaCerts: [string]
			interceptedPorts: [443, ...int]
		}
	}
	secrets: MCP_API_TOKEN: {
		from: env: "LB_MS_API_TOKEN"
		allow: ["host.microsandbox.internal"]
		// URL-safe: no "$", so a client that URL-encodes it does not break
		// the substitution (T4).
		placeholder: "LB_PH_MCP_API_TOKEN"
		// Only the Authorization header gets the real value: a header that
		// the upstream reflects cannot carry it back (T6).
		substitute: headerFields: ["authorization"]
	}
	volumes: {
		"/run/kube/token": {bind: string, readonly: true}
		"/run/kubedir": {bind: string, readonly: true}
	}
}
