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
	// Dataset of 20 GB. A disk has a fixed capacity: 24G leaves room for the
	// ext4 file system. It cannot grow later without a copy (see the docs).
	dataset: {kind: "disk", size: "24G"}
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: {
		"/home/agent/work": volumes.work
		"/home/agent/data": volumes.dataset
	}

	// Everything that is not listed is denied. GitHub is on HTTPS only (clone and
	// push over HTTPS): boiste.github.outbounds adds port 22, which turns strict
	// mode off.
	allowOutbound: list.Concat([boiste.claude.outbounds, ["github.com:443", "api.github.com:443"]])

	// JupyterLab, installed in the image with mise (pipx backend). Not verified
	// yet on a MicroVM. Start it and open it with the forward of the docs.
	image: from: mise: tools: {
		python:           "3.13"
		"pipx:jupyterlab": "latest"
	}

	// The build of the image reaches only these hosts. Without this list, it
	// reaches the whole public Internet. The PyPI hosts are for the pipx tool
	// (not verified: see the docs).
	image: build: allowOutbound: list.Concat([
		boiste.mise.base,
		boiste.mise.tools,
		boiste.mise.npm,
		(boiste.#OnPort & {#port: 443, #hosts: ["pypi.org", "files.pythonhosted.org"]}).out,
	])
}
