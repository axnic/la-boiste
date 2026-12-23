// Custom Dockerfile: a Python API with its own image.

package lb

import (
	"la-boiste.dev/boiste/agentic"
)

name: "api-python"

// --- Volumes -----------------------------------------------------------------

volumes: {
	work: kind:   "dir"
	claude: kind: "dir"
}

// --- Sandbox: image ----------------------------------------------------------

sandbox: {
	// Sign-in and history of Claude Code survive a rebuild. The Dockerfile
	// installs Claude Code: "#install: false".
	(agentic.claude.#use & {#state: volumes.claude, #install: false}).out

	image: {
		from: dockerfile: {
			path:    "./image/Dockerfile"
			context: "./image"
			target:  "dev"
			args: PYTHON: "3.13"
		}

		// --- Sandbox: build --------------------------------------------------

		// This list closes the build network. It is the whole list.
		build: {
			allowOutbound: {
				"cgr.dev":                                                   true // base image
				"apk.cgr.dev":                                               true // apk
				"9236a389bd48b984df91adc1bc924620.r2.cloudflarestorage.com": true // layers and apk files of Chainguard
				"registry.npmjs.org":                                        true // Claude Code and its native binary
				"pypi.org":                                                  true
				"files.pythonhosted.org":                                    true
				"pypi.example.com":                                          true // your private index
			}
			// URL of your private index, with its token. Optional in the Dockerfile.
			secrets: PIP_INDEX_URL: from: env: "PIP_INDEX_URL"
		}
	}

	resources: {cpus: 4, memory: "8G"}

	mounts: "/home/agent/work": volumes.work

	// --- Sandbox: network ----------------------------------------------------

	// Separate from the build network.
	allowOutbound:
		agentic.claude.outbounds &
			{
				"github.com":             true
				"pypi.org":               true
				"files.pythonhosted.org": true
			}
}
