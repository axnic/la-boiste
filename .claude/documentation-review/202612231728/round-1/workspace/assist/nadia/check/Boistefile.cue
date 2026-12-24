// Quickstart: Claude Code in a sandbox, with JupyterLab and a 20 GB dataset.
// Changes against examples/quickstart/Boistefile.cue are marked "added".

package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "quickstart"

// Only the declared volumes survive a rebuild.
volumes: {
	work:    {kind: "dir"}  // your clones and the JupyterLab venv (added: the venv lives here)
	claude:  {kind: "dir"}  // sign-in and history of Claude Code
	dataset: {kind: "disk", size: "24G"} // added: 20 GB of data, 4 GB headroom for the ext4 disk
}

sandbox: {
	// Claude Code in the managed image. Its sign-in and history survive a rebuild.
	(boiste.claude.#use & {#state: volumes.claude}).out

	// added: Python and uv for JupyterLab.
	image: from: mise: tools: {python: "3.13", uv: "latest"}

	mounts: {
		"/home/agent/work":    volumes.work
		"/home/agent/dataset": volumes.dataset // added
	}

	// Everything that is not listed is denied. GitHub is on HTTPS only.
	// added: pypi.org and files.pythonhosted.org for pip and uv (JupyterLab install).
	allowOutbound: list.Concat([
		boiste.claude.outbounds,
		["github.com:443", "api.github.com:443"],
		(boiste.#OnPort & {#port: 443, #hosts: ["pypi.org", "files.pythonhosted.org"]}).out,
	])

	// The build of the image reaches only these hosts.
	// added: boiste.mise.tools for the python tool.
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm, boiste.mise.tools])
}
