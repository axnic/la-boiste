package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "quickstart"

// Only the declared volumes survive a rebuild.
volumes: {
	work:    {kind: "dir"} // your clones, notebooks
	claude:  {kind: "dir"} // sign-in and history of Claude Code
	dataset: {kind: "dir"} // 20 GB of competition data
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: {
		"/home/agent/work":    volumes.work
		"/home/agent/dataset": volumes.dataset
	}

	allowOutbound: list.Concat([boiste.claude.outbounds, [
		"github.com:443",
		"api.github.com:443",
		"huggingface.co:443",
		"pypi.org:443",
		"files.pythonhosted.org:443",
	]])

	image: from: mise: tools: {
		python:            "3.13"
		uv:                "latest"
		"pipx:jupyterlab": "latest"
	}
	image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm, boiste.mise.tools, [
		"pypi.org:443",
		"files.pythonhosted.org:443",
	]])
}
