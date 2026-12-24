// Custom Dockerfile: the Dockerfile of a dev container, reused as the image.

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

		// This list closes the build network. It is the whole list.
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
