// Package hosts lists the outbound hosts of every product in one place, to
// read or to check them. The hosts are in the file of each product (agentic,
// lang, preset, scm), next to the links to its documentation: change them there.
//
// No product reads this package. "#use" of a product opens its hosts as "*true
// | bool | null", so that "host:443": null in "allowOutbound" removes one
// (false denies it). The build hosts that every managed image needs are in the
// "mise" package ("#buildHosts").
package hosts

import (
	products "la-boiste.dev/boiste/mise/agentic"
	languages "la-boiste.dev/boiste/mise/lang"
	bundles "la-boiste.dev/boiste/mise/preset"
	forges "la-boiste.dev/boiste/mise/scm"
)

// The harnesses. The set of a harness that has no known host is empty.
agentic: {
	auggie:   products.auggie.outbounds
	claude:   products.claude.outbounds
	codex:    products.codex.outbounds
	copilot:  products.copilot.outbounds
	gemini:   products.gemini.outbounds
	goose:    products.goose.outbounds
	opencode: products.opencode.outbounds
	qwen:     products.qwen.outbounds
}

// The languages. "run": the hosts of the package manager at run time. "build":
// the hosts of the build of an image that installs the tool with mise.
lang: {
	node:   {run: languages.node.outbounds, build: languages.node.buildOutbounds}
	pnpm:   {run: languages.node.pnpm.outbounds, build: languages.node.pnpm.buildOutbounds}
	yarn:   {run: languages.node.yarn.outbounds, build: languages.node.yarn.buildOutbounds}
	bun:    {run: languages.node.bun.outbounds, build: languages.node.bun.buildOutbounds}
	aube:   {run: languages.node.aube.outbounds, build: languages.node.aube.buildOutbounds}
	python: {run: languages.python.outbounds, build: languages.python.buildOutbounds}
	uv:     {run: languages.python.uv.outbounds, build: languages.python.uv.buildOutbounds}
	poetry: {run: languages.python.poetry.outbounds, build: languages.python.poetry.buildOutbounds}
	go:     {run: languages.go.outbounds, build: languages.go.buildOutbounds}
	rust:   {run: languages.rust.outbounds, build: languages.rust.buildOutbounds}
	java:   {build: languages.java.buildOutbounds}
	maven:  {run: languages.java.maven.outbounds, build: languages.java.maven.buildOutbounds}
	gradle: {run: languages.java.gradle.outbounds, build: languages.java.gradle.buildOutbounds}
}

// The presets, by category: their own hosts, without the ones of the presets that
// they require.
preset: {
	for c, set in {devops: bundles.devops, dev: bundles.dev} {
		(c): {for n, p in set {(n): {run: p.outbounds, build: p.buildOutbounds}}}
	}
}

// The forges. "https": git over HTTPS and the API, opened by "#use". "ssh": git
// over SSH, opened by "#ssh: true" (a rule on port 22 turns the strict mode of
// the network filter off for the whole machine).
scm: {
	github:      {https: forges.github.outbounds, ssh: forges.github.sshOutbounds}
	gitlab:      {https: forges.gitlab.outbounds, ssh: forges.gitlab.sshOutbounds}
	bitbucket:   {https: forges.bitbucket.outbounds, ssh: forges.bitbucket.sshOutbounds}
	codeberg:    {https: forges.codeberg.outbounds, ssh: forges.codeberg.sshOutbounds}
	azuredevops: {https: forges.azuredevops.outbounds, ssh: forges.azuredevops.sshOutbounds}
	sourcehut:   {https: forges.sourcehut.outbounds, ssh: forges.sourcehut.sshOutbounds}
}
