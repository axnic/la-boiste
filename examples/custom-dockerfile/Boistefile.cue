// Custom Dockerfile: a Node.js monorepo (pnpm) with the Dockerfile of its dev
// container as the image.
//
// The image needs a user "agent" (uid 1000), a system CA store, the agent CLI
// (because of "#install: false") and "root" as the last user. A "from" with an
// existing image ("ghcr.io/me/agent:1") has no build and the same needs.
//
// From a Debian or "node" image: "adduser" has another syntax, and "node" images
// already have a user "node" with uid 1000. Rename it to "agent".
//
// In the sandbox:
//   - "#mise: git" has no effect with a Dockerfile: set "git config --global
//     user.name" and "user.email".
//   - If pnpm fails on a certificate: export NODE_EXTRA_CA_CERTS=/.msb/tls/ca.pem
//   - A private repository needs a token, for example:
//     sandbox: secrets: GH_TOKEN: {from: file: "~/.config/la-boiste/github-token", sendTo: "github.com": true}

package lb

import (
	"la-boiste.dev/boiste/mise/agentic"
	"la-boiste.dev/boiste/mise/scm"
)

name: "monorepo"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work: {kind: "dir"}
	claude: {kind: "dir"}
}

// --- Sandbox: image ----------------------------------------------------------

// Sign-in and history of Claude Code survive a rebuild, and its hosts are open.
// The Dockerfile installs Claude Code: "#install: false". "scm.github.#use"
// opens github.com and api.github.com on port 443: clone and push over HTTPS.
sandbox: (agentic.claude & {#state: volumes.claude, #install: false}).#use &
	scm.github.#use &
{
	image: {
		from: dockerfile: {
			path:    "./image/Dockerfile"
			context: "./image"
			target:  "dev"
			args: NODE: "22"
		}

		// --- Sandbox: build --------------------------------------------------

		// This list closes the build network. It is the whole list, and the pull of
		// the base image uses it too. For Docker Hub, add registry-1.docker.io,
		// auth.docker.io and production.cloudfront.docker.com. A "# syntax=" line
		// needs the first two.
		build: allowOutbound: {
			"cgr.dev":                                                   true // base image
			"apk.cgr.dev":                                               true // apk
			"9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com": true // layers and apk files of Chainguard
			"registry.npmjs.org":                                        true // pnpm, Claude Code and its native binary
		}
	}

	resources: {cpus: 4, memory: "8G"}

	mounts: "/home/agent/work": volumes.work

	// --- Sandbox: network ----------------------------------------------------

	// Separate from the build network. Claude and GitHub are open (products).
	allowOutbound: "registry.npmjs.org:443": true // pnpm install
}
