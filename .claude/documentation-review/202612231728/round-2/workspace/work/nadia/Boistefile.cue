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
	work:   {kind: "dir"} // your clones
	claude: {kind: "dir"} // sign-in and history of Claude Code
	data:   {kind: "dir"} // datasets (about 20 GB), survives a rebuild
}

sandbox: {
	// Claude Code in the managed image. Expected, not verified: its sign-in and
	// history survive a rebuild. If it asks you to sign in again, do it again.
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.work
	mounts: "/home/agent/data": volumes.data

	// Python, uv and JupyterLab (mise). GUESS: the "pipx:" backend of mise for JupyterLab.
	image: from: mise: tools: {python: "3.12", uv: "latest", "pipx:jupyterlab": "latest"}

	// Everything that is not listed is denied. GitHub is on HTTPS only (clone and
	// push over HTTPS): boiste.github.outbounds adds port 22, which turns strict
	// mode off.
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		["github.com:443", "api.github.com:443"],
		(boiste.#OnPort & {#port: 443, #hosts: ["pypi.org", "files.pythonhosted.org", "huggingface.co"]}).out,
	])

	// The build of the image reaches only these hosts. Without this list, it
	// reaches the whole public Internet.
	image: build: allowOutbound: list.Concat([
		boiste.mise.base,
		boiste.mise.tools,
		boiste.mise.npm,
		// GUESS: JupyterLab comes from PyPI at build time.
		(boiste.#OnPort & {#port: 443, #hosts: ["pypi.org", "files.pythonhosted.org"]}).out,
	])
}
