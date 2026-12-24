// Full reference
//
// Every option of the schema, with several entries where an option
// accepts more than one.
//
//	Check: cue vet -c ../../internal/config/schema.cue Boistefile.cue
//
// Sections: shared values, volumes, sandbox (image, build, resources, mounts,
// network, SSH and Git), toolset (registries, MCP servers).

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

// Name of the environment. It prefixes the volumes on the Host.
name: "my-project"

// --- Shared values -----------------------------------------------------------

// Your own variables must start with "_" or "#". The schema refuses
// any other unknown key.
_github: ["github.com", "api.github.com"]

// Added to the sandbox and to every MCP server. It does not apply to the build.
allowOutbound: ["otel.example.com"]

// One build list for the sandbox and the servers that have a Dockerfile: a
// different list recreates the builder and loses its layer cache. A list is
// the whole list: nothing is added. base, tools and npm: the managed image
// below. dl.google.com: the Go of "tools". Docker Hub: the pull of the base
// image of the memory server.
// Not verified with a build of this list: see docs/verification.md.
_build: list.Concat([boiste.mise.base, boiste.mise.tools, boiste.mise.npm, [
	"dl.google.com:443",
	"registry-1.docker.io:443", "auth.docker.io:443",
	"production.cloudfront.docker.com:443",
]])

// --- Volumes -----------------------------------------------------------------

// No folder of the Host is mounted: clone the code in the sandbox.
//
// kind "dir":  a folder that msb manages. It cannot hold the storage of a
//              container engine.
volumes: {
	work:   {kind: "dir"}
	memory: {kind: "disk", size: "2G"}
	claude: {kind: "dir"}
	docker: {kind: "disk", size: "20G"}
}

// --- Sandbox: image ----------------------------------------------------------

sandbox: {
	image: {
		// "from" takes one of three forms:
		//
		//	from: "ghcr.io/me/agent:1"
		//	from: dockerfile: {path: "./img/Dockerfile", context: "./img", target: "dev", args: VERSION: "1"}
		//	from: dockerfile: {inline: "FROM cgr.dev/chainguard/wolfi-base", context: "./img"}
		//	from: mise: {...}   managed image, used below
		from: mise: {
			// Also: opencode, copilot, qwen, auggie, goose.
			harness: {claude: true, codex: true, gemini: true}
			shell:   "zsh" // zsh | bash | fish

			// One engine at most. Or: containerEngine: podman: {} (rootless, as the agent)
			containerEngine: docker: {}

			tools:    {node: "24", go: "1.26", python: "3.13"} // installed by mise
			packages: ["openssh-keygen", "jq", "ripgrep"]      // installed by apk

			aliases:  {ll: "ls -la", gs: "git status"}
			// dotfiles: {repository: "https://github.com/me/dotfiles", ref: "main"}
			// With "dotfiles", "tools" and "aliases" are an error: the repository brings them.

			// SSH host keys of the Git forges.
			knownHosts: {
				"github.com":   "auto" // read once, recorded in Boistefile.lock
				"git.corp.lan": "ssh-ed25519 AAAA..."
			}

			// "sign" is the public key that signs the commits, read from a source
			// like "env". The private key stays on the Host.
			// Or write the key: sign: "ssh-ed25519 AAAA..."
			git: {name: "Me", email: "me@example.org", sign: from: file: "~/.ssh/lb_signing.pub"} // a new key: see how-to-sign-commits.md#push-the-commit
		}

		// --- Sandbox: build --------------------------------------------------

		build: {
			// Without "allowOutbound", the build reaches the whole public
			// Internet. A build script can then send a build secret anywhere.
			allowOutbound: _build
			resources: {cpus: 4, memory: "6G"}

			// Build secrets support the "env" source only. Only a Dockerfile step
			// can read one:
			//
			//	secrets: NPM_TOKEN: from: env: "NPM_TOKEN"
		}
	}

	// --- Sandbox: resources --------------------------------------------------

	// Default: 2 CPUs, 2G of memory. "disk" is the root disk.
	resources: {cpus: 4, memory: "8G", disk: "20G"}

	// --- Sandbox: environment and secrets ------------------------------------

	// Plain variables. A value read with "from" (env, command or file) enters the MicroVM:
	// the agent can read it.
	env: {
		EDITOR:            "nano"
		CLAUDE_CONFIG_DIR: "/home/agent/.claude"
		LOG_TOKEN: from: command: "fnox get LOG_TOKEN"
	}

	// msb secrets. The sandbox holds a placeholder. The real value goes to
	// "sendTo" only, in HTTP headers. A use that is not HTTP gets the
	// placeholder.
	secrets: GH_TOKEN: {
		from: command: "fnox get GITHUB_AGENT_TOKEN"
		sendTo: ["api.github.com"]
	}

	// --- Sandbox: mounts ----------------------------------------------------

	// Path in the sandbox: declared volume.
	// A volume, read-only: volumes.work & {mode: "ro"}
	// One file of the Host: {kind: "file", path: "~/...", mode: "ro" | "rw"}
	mounts: {
		"/home/agent/work":    volumes.work
		"/home/agent/.claude": volumes.claude
		"/var/lib/docker":     volumes.docker // engine storage needs a "disk" volume
	}

	// --- Sandbox: network ----------------------------------------------------

	// One string for each rule: target[:port][/udp].
	// A domain rule without a port does not turn strict mode off
	// (docs/sandbox/network-reference.md#rules).
	// IP, CIDR and UDP rules work. The behavior of wildcard rules is not known.
	// A domain rule with a port other than 443, or with /udp, turns strict mode off
	// (docs/sandbox/network-reference.md#strict-mode).
	allowOutbound: list.Concat([_github, [
		"api.anthropic.com",       // domain, no port: see the Rules table
		"claude.ai",
		"platform.claude.com",
		"*.githubusercontent.com", // subdomains: a bare domain does not cover them
		"gitlab.com:22",           // one TCP port: turns strict mode off
		"192.168.1.20:5432",       // address of the local network
		"10.8.0.0/16:443",         // CIDR block
		"162.159.200.1:123/udp",   // UDP to an IP: strict mode stays on
	]])
	// Not set: auto. true keeps strict mode on, and a rule that needs it off
	// does not work. false turns it off.
	// strict: true
}

// --- Toolset: registries -----------------------------------------------------

// Credentials stay on the Host. The registry proxy adds them to the requests.
// A secret value comes from "env" (variable of the Host), from "command"
// (run on the Host, the value is its output) or from "file" (file of the Host).
toolset: {
	registries: {
		"ghcr.io": {
			username: "me"
			password: from: command: "fnox get GITHUB_AGENT_TOKEN"
			push: ["me/*", "my-org/tools-*"] // repositories that accept a push
		}
		"registry.gitlab.com": {
			username: "me"
			password: from: command: "fnox get GITLAB_TOKEN"
			push: ["group/project/*"]
		}
		"registry-1.docker.io": {
			username: "me"
			password: from: env: "DOCKERHUB_TOKEN" // no "push": pull only
		}
	}

	// --- Toolset: MCP servers ------------------------------------------------

	// Each server runs in its own MicroVM.
	mcp: {
		// Common to all MCP servers.
		allowOutbound: ["sentry.example.com"]

		// Default for each server: 1 CPU, 512M of memory.
		servers: {
			// HTTP server with a secret. The MicroVM holds a placeholder only.
			// The real value goes to the "sendTo" servers only.
			grafana: {
				transport: "streamable-http" // "port" is required, "path" is optional
				image: from: "grafana/mcp-grafana:2.10.0"
				port: 8000
				path: "/mcp" // default: the URL path of the MCP endpoint
				// Replaces the command of the image. No shell. The server must listen
				// on all interfaces: the Daemon does not reach its loopback.
				command: "/app/mcp-grafana -t streamable-http -address 0.0.0.0:8000"
				env: GRAFANA_URL: "https://grafana.example.com"
				allowOutbound: ["grafana.example.com"]
				secrets: GRAFANA_SERVICE_ACCOUNT_TOKEN: {
					from: command: "fnox get GRAFANA_TOKEN"
					sendTo: ["grafana.example.com"]
				}
			}

			// stdio server: no "port" and no "path". It runs the command of its
			// image. "command" replaces it.
			kubernetes: {
				transport: "stdio"
				image: from: "example/mcp-kubernetes:1.0.0"
				resources:     {cpus: 1, memory: "512M", disk: "2G"}
				allowOutbound: ["k8s.example.com"]
				mounts: "/etc/mcp/kubeconfig": {kind: "file", path: "~/.kube/mcp-readonly", mode: "ro"}
			}

			// Server with a volume, built from a Dockerfile. Same "image" forms
			// as the sandbox, except "mise".
			memory: {
				transport: "stdio"
				image: {
					from: dockerfile: {path: "../mcp-servers/memory/Dockerfile", context: "../mcp-servers/memory"}
					// The pull of the base image follows this list too.
					build: allowOutbound: _build
				}
				// "perClient" (default): one session, and one stdio process, for
				// each client session. The processes share the files of the
				// MicroVM. The state here is one file, so "shared".
				sessions: "shared"
				env: MEMORY_FILE_PATH: "/data/memory.json"
				mounts: "/data":       volumes.memory
			}
		}
	}
}
