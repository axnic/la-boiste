// Part of the project schema that this experiment uses: the mcp block, its
// network, secrets and volumes. Copied from the schema draft of the project,
// reduced. A template holds values only, never a secret value.

mcp: [string]: #MCP

#MCP: {
	image!: {dockerfile!: {inline!: string}}
	port!:  int & >0 & <65536
	path:   *"/mcp" | string
	network?: #Network
	secrets?: [string]: #Secret
	volumes?: [string]: #Mount
}

#Domains: [string]: bool

#Network: {
	allow?: #Domains // non-empty: all other destinations are refused
	rules?: [...{
		action!:      "allow" | "deny"
		direction?:   "egress" | "ingress" | "any"
		destination!: string
		protocols?: [..."tcp" | "udp"]
		ports?: [...string]
	}]
	tls?: {
		verifyUpstream?: bool
		interceptedPorts?: [...int]
		upstreamCaCerts?: [...string]
	}
}

// A value always comes from somewhere else, never from the file.
#Source: {env!: string} | {command!: [string, ...string]} | {store!: string}

#Secret: {
	from!: #Source
	allow!: [string, ...string] // hosts that get the real value
	passthrough?: [...string]
	placeholder?:        string
	requireTlsIdentity?: bool
	substitute?: {headers?: bool, headerFields?: [...string], query?: bool, body?: bool}
	onViolation?: "block" | "block-and-log" | "block-and-terminate"
}

#Mount: {
	bind!:     string
	readonly?: bool
	owner?: {uid!: int, gid!: int}
	hostPermissions?: "private" | "mirror"
}
