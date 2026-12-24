// Quickstart: Claude Code in a sandbox. The README of the repository shows
// this file.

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
	dataset: {kind: "disk", size: "24G"} // dataset of 20 GB, with room for ext4
}

sandbox: {
	// Claude Code in the managed image. Expected, not verified: its sign-in and
	// history survive a rebuild. If it asks you to sign in again, do it again.
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: {
		"/home/agent/work": volumes.work
		"/home/agent/data": volumes.dataset
	}

	// Python for JupyterLab. Not pinned: "3.12" is a prefix, the build takes the
	// newest 3.12.
	image: from: mise: tools: python: "3.12"

	// Everything that is not listed is denied. GitHub is on HTTPS only (clone and
	// push over HTTPS): boiste.github.outbounds adds port 22, which turns strict
	// mode off. PyPI is for "pip install jupyterlab" in the sandbox.
	allowOutbound: list.Concat([boiste.claude.outbounds, ["github.com:443", "api.github.com:443", "pypi.org:443", "files.pythonhosted.org:443"]])

	// The build of the image reaches only these hosts. Without this list, it
	// reaches the whole public Internet.
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
}
