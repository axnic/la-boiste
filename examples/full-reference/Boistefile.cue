// Full reference
//
// Every option of the schema in one file, with several entries where an option accepts
// more than one. It is not a scenario: start with the quickstart.
//
//	Check: la-boiste check, then la-boiste plan
//	Also:  cue vet -c ../../internal/config/schema.cue Boistefile.cue
//
// Sections: shared values, volumes, sandbox (products, image, build,
// resources, environment, mounts, files, provision, network), toolset
// (registries, MCP servers).

package lb

import (
	"la-boiste.dev/boiste"
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/lang"
	"la-boiste.dev/boiste/mise"
	"la-boiste.dev/boiste/mise/scm"
)

// Name of the environment. It prefixes the volumes on the Host.
name: "my-project"

// --- Shared values -----------------------------------------------------------

// Your own variables must start with "_" or "#". The schema refuses any other
// unknown key. A set of rules is a plain struct: it unifies with "&".
_observability: (boiste.#OnPort & {#port: 443, #hosts: ["otel.example.com"]}).out

// Added to the sandbox and to every MCP server. It does not apply to the build.
allowOutbound: _observability

// --- Volumes -----------------------------------------------------------------

// No folder of the Host is mounted: clone the code in the sandbox.
//
// kind "dir":  a folder that msb manages. It cannot hold the storage of a
//              container engine.
// kind "disk": a disk image of a fixed size. A container engine needs it.
volumes: {
	work: kind: "dir"
	memory: {kind: "disk", size: "2G"}
	claude: kind: "dir"
	codex: kind:  "dir"
	docker: {kind: "disk", size: "20G"}
}

// --- Sandbox -----------------------------------------------------------------

// The managed image: "mise.#Sandbox" writes the Dockerfile and the closed
// network of its build, and fills the fields that the image needs (the git
// identity, the known hosts, the container engine and its start).
//
// Each "#use" is a product of the library. It opens the hosts of the product
// (a rule set to false closes one), and adds to "#mise" what the product
// installs. Unify them with "&".
//
// Another image, without "mise.#Sandbox": see custom-dockerfile.
sandbox: mise.#Sandbox &

	// Harnesses. Each one keeps its sign-in and its history in its own volume.
	(agentic.claude & {#state: volumes.claude}).#use &
	(agentic.codex & {#state: volumes.codex}).#use &

	// Git forges. HTTPS only by default. "#ssh: true" adds port 22 and the host
	// key, and turns strict mode off (docs/sandbox/network-reference.md#strict-mode).
	(scm.github & {#ssh: true}).#use &
	scm.gitlab.#use &

	// Languages. "#version" picks a version. "#registries" replaces the public
	// registry: here the index of Python (pip). A token needs a tool that reads
	// it from a file: see node-private-registry.
	(lang.node.pnpm & {#version: "24"}).#use &
	(lang.python & {
		#version: "3.13"
		#registries: corp: {
			url:     "https://pypi.example.com/simple/"
			host:    "pypi.example.com"
			default: true
		}
	}).#use &
{
	// The inputs of the managed image.
	#mise: {
		shell: "zsh" // zsh | bash | fish

		// One engine at most. Or: "podman" (rootless, as the agent).
		containerEngine: "docker"

		// Tools of your own, besides the ones of the products.
		tools: {go: "1.26"}

		// System packages (apk), as a set.
		packages: {"openssh-keygen": true, jq: true, ripgrep: true}

		aliases: {ll: "ls -la", gs: "git status"}

		// Or the dotfiles of a public repository, which bring the tools and the
		// aliases ("dotfiles" with "tools" or "aliases" is an error):
		// dotfiles: {repository: "https://github.com/me/dotfiles", ref: "main"}

		// More hosts for the build: dl.google.com serves the Go of "tools". A
		// tool from another source needs its own hosts. A rule set to false is
		// removed from the build.
		buildOutbound: {"dl.google.com:443": true}

		// Build secrets: "env" source only. Only a Dockerfile step can read one.
		// buildSecrets: NPM_TOKEN: from: env: "NPM_TOKEN"

		// SSH host keys of the forges that the products do not know: "type key".
		// Or "auto": read once, recorded in Boistefile.lock (the "#ssh: true" of
		// scm.github does it for github.com).
		knownHosts: "git.corp.lan": "ssh-ed25519 AAAA..."

		// The git identity and the signing key: see daily-driver. It writes
		// /etc/gitconfig, and a sandbox with "git" refuses its own "files" in
		// this version, so the line stays a comment here.
		// git: {name: "Me", email: "me@example.org", sign: from: file: "~/.ssh/lb_signing.pub"} // a new key: see how-to-sign-commits.md#push-the-commit
		// "sign" is the public key, read from a source ("env", "command" or
		// "file"), or written: sign: "ssh-ed25519 AAAA...". The private key stays
		// on the Host.
	}

	// --- Build ---------------------------------------------------------------

	// The build network is closed by the library. More hosts of the build,
	// for example the pull of a base image from Docker Hub:
	image: build: {
		resources: {cpus: 4, memory: "6G"}
		allowOutbound: {
			"registry-1.docker.io:443":             true
			"auth.docker.io:443":                   true
			"production.cloudfront.docker.com:443": true
		}
	}

	// --- Resources -----------------------------------------------------------

	// Default: 2 CPUs, 2G of memory. "disk" is the root disk.
	resources: {cpus: 4, memory: "8G", disk: "20G"}

	// --- Environment and secrets ---------------------------------------------

	// Plain variables. A value read with "from" (env, command or file) enters
	// the MicroVM: the agent can read it. The sandbox of this file cannot use
	// "from" here: a language product (lang) accepts text values only in "env".
	// The MCP server "kubernetes" below shows it.
	env: {
		EDITOR:                      "nano"
		OTEL_EXPORTER_OTLP_ENDPOINT: "https://otel.example.com"
	}

	// msb secrets. The sandbox holds a placeholder. The real value goes to
	// "sendTo" in HTTP headers only. A use that is not HTTP gets the placeholder.
	secrets: GH_TOKEN: {
		from: command:            "fnox get GITHUB_AGENT_TOKEN"
		sendTo: "api.github.com": true
	}

	// --- Mounts --------------------------------------------------------------

	// Path in the sandbox: declared volume.
	// A volume, read-only: volumes.work & {mode: "ro"}
	// One file of the Host: {kind: "file", path: "~/...", mode: "ro" | "rw"}
	mounts: {
		"/home/agent/work": volumes.work
		"/var/lib/docker":  volumes.docker // engine storage needs a "disk" volume
	}

	// --- Files and provision -------------------------------------------------

	// A file that the CLI writes in the MicroVM at each start. "{{key}}" in
	// "content" is a value that the CLI reads on the Host.
	files: "/home/agent/.config/app/settings.toml": {
		content: "endpoint = \"https://otel.example.com\"\nregion = \"{{region}}\"\n"
		values: region: from: file: "~/.config/myapp/region"
		mode: "0600"
	}

	// Shell commands that run as root at each start, in the order of their
	// names. "optional": a failure is a warning, not an error.
	provision: {
		"10-motd": run: "echo ready > /etc/motd"
		"20-warm": {run: "true", optional: true}
	}

	// --- Network -------------------------------------------------------------

	// One entry for each rule: target[:port][/udp]. An IP or CIDR rule without
	// a port opens all ports. A domain rule without a port does not turn strict
	// mode off (docs/sandbox/network-reference.md#rules). IP, CIDR and UDP rules work. The behavior of wildcard rules is
	// not known. A domain rule with a port other than 443, or with /udp, turns
	// strict mode off.
	//
	// The products open the hosts of Claude Code, Codex, GitHub, GitLab, pnpm
	// and Python: do not list them. List what no product knows, and close what
	// you do not need with "false".
	allowOutbound: {
		"git.corp.lan:22":         true  // self-hosted forge over SSH
		"192.168.1.20:5432":       true  // address of the local network
		"10.8.0.0/16:443":         true  // CIDR block
		"162.159.200.1:123/udp":   true  // UDP to an IP: strict mode stays on
		"*.githubusercontent.com": true  // subdomains: a bare domain does not cover them
		"platform.claude.com:443": false // closes a host that a product opened
	}

	// Not set: auto. true keeps strict mode on, and a rule that needs it off
	// does not work. false turns it off.
	// strict: true
}

// --- Toolset: registries -----------------------------------------------------

// Registries of the container engine. Credentials stay on the Host: the
// registry proxy adds them to the requests. A value comes from "env"
// (variable of the Host), "command" (run on the Host, the value is its
// output) or "file" (file of the Host).
toolset: {
	registries: {
		"ghcr.io": {
			username: "me"
			password: from: command: "fnox get GITHUB_AGENT_TOKEN"
			push: {"me/*": true, "my-org/tools-*": true} // repositories that accept a push
		}
		"registry.gitlab.com": {
			username: "me"
			password: from: command: "fnox get GITLAB_TOKEN"
			push: "group/project/*": true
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
		allowOutbound: {"sentry.example.com": true}

		// Default for each server: 1 CPU, 512M of memory.
		servers: {
			// HTTP server with a secret. The MicroVM holds a placeholder only.
			grafana: {
				transport: "streamable-http" // "port" is required, "path" is optional
				image: from: "grafana/mcp-grafana:2.10.0"
				port: 8000
				path: "/mcp" // default: the URL path of the MCP endpoint
				// Replaces the command of the image. No shell. The server must listen
				// on all interfaces: the Daemon does not reach its loopback.
				command: "/app/mcp-grafana -t streamable-http -address 0.0.0.0:8000"
				env: GRAFANA_URL:                     "https://grafana.example.com"
				allowOutbound: "grafana.example.com": true
				secrets: GRAFANA_SERVICE_ACCOUNT_TOKEN: {
					from: command:                 "fnox get GRAFANA_TOKEN"
					sendTo: "grafana.example.com": true
				}
			}

			// stdio server: no "port" and no "path". It runs the command of its
			// image. "command" replaces it.
			kubernetes: {
				transport: "stdio"
				image: from: "example/mcp-kubernetes:1.0.0"
				resources: {cpus: 1, memory: "512M", disk: "2G"}
				env: CLUSTER_NAME: from: command: "fnox get CLUSTER_NAME" // a value from the Host
				allowOutbound: "k8s.example.com": true
				mounts: "/etc/mcp/kubeconfig":    {kind: "file", path: "~/.kube/mcp-readonly", mode: "ro"}
			}

			// Server with a volume, built from a Dockerfile. Same "image" forms
			// as the sandbox, except "mise".
			memory: {
				transport: "stdio"
				image: {
					from: dockerfile: {path: "../mcp-servers/memory/Dockerfile", context: "../mcp-servers/memory"}
					// Use the same build list as the sandbox: a different list
					// recreates the builder and loses its layer cache.
					build: allowOutbound: sandbox.image.build.allowOutbound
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
