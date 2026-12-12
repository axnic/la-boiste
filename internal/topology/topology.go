// Package topology holds the addresses the environment probes reach, as the agent sees them on the compose network.
// The result of a probe is rpc.Check.
package topology

// Topology: the addresses the probes reach, as the agent sees them on the compose network.
const (
	VMCPAddr     = "vmcp:4483"
	RegistryAddr = "registry:5000"
	BuildKitAddr = "buildkit:1234"

	VMCPURL     = "http://" + VMCPAddr + "/mcp"
	RegistryURL = "http://" + RegistryAddr

	// MCPServerName is the name the managed MCP config gives the vMCP server.
	MCPServerName = "boiste"

	// BuiltinService is the compose service of the built-in MCP server, the backend the vMCP always links (see
	// internal/mcpbuiltin). BuiltinURL is its address on the compose network.
	BuiltinService = "mcp-boiste"
	BuiltinURL     = "http://mcp-boiste:4486/mcp"

	// SSHPort is the default port of the agent's sshd on the host.
	SSHPort = 2222

	// RunDir is where the agent sees the supervisor's status files.
	RunDir = "/run/boiste"
)
