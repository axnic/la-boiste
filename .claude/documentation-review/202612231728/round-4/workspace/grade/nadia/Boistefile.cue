// Quickstart + JupyterLab + a 24G dataset volume. Proposal, not applied.
// Compare with examples/quickstart/Boistefile.cue before you copy it.

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "quickstart"

// Only the declared volumes survive a rebuild.
volumes: {
	work:   {kind: "dir"}  // your clones
	claude: {kind: "dir"}  // sign-in and history of Claude Code
	// Dataset: 20 GB of files need a bit more than 20 GB of ext4 (metadata and
	// reserved blocks). The size is fixed: changing it later means removing the
	// volume, with its data. Hence 24G.
	dataset: {kind: "disk", size: "24G"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: {
		"/home/agent/work": volumes.work
		"/home/agent/data": volumes.dataset
	}

	// Everything that is not listed is denied. GitHub is on HTTPS only.
	allowOutbound: list.Concat([boiste.claude.outbounds, ["github.com:443", "api.github.com:443"]])

	// JupyterLab, with python and uv (mise). The versions are the example of the
	// documentation (not verified): check that they exist before you build.
	image: from: mise: tools: {
		python:           "3.13.1"
		uv:               "0.5.11"
		"pipx:jupyterlab": "4.3.4"
	}

	// The build reaches the hosts of mise and of PyPI, and nothing else.
	image: build: allowOutbound: list.Concat([
		boiste.mise.base,
		boiste.mise.tools,
		boiste.mise.npm,
		["pypi.org:443", "files.pythonhosted.org:443"],
	])
}
