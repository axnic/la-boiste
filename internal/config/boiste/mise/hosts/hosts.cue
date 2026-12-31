// Package hosts lists the outbound hosts of every product in one place, to
// read or to check them. The hosts are in the file of each product (agentic,
// lang, preset, ade, ide, scm), next to the links to its documentation: change them there.
//
// No product reads this package. "#use" of a product opens its hosts as "*true
// | bool | null", so that "host:443": null in "allowOutbound" removes one
// (false denies it). The build hosts that every managed image needs are in the
// "mise" package ("#buildHosts").
package hosts

import (
	ades "la-boiste.dev/boiste/mise/ade"
	products "la-boiste.dev/boiste/mise/agentic"
	ides "la-boiste.dev/boiste/mise/ide"
	languages "la-boiste.dev/boiste/mise/lang"
	bundles "la-boiste.dev/boiste/mise/preset"
	forges "la-boiste.dev/boiste/mise/scm"
)

// The harnesses. The set of a harness that has no known host is empty.
agentic: {
	aider:       products.aider.outbounds
	amp:         products.amp.outbounds
	ante:        products.ante.outbounds
	antigravity: products.antigravity.outbounds
	auggie:      products.auggie.outbounds
	autohand:    products.autohand.outbounds
	claude:      products.claude.outbounds
	cline:       products.cline.outbounds
	codebuddy:   products.codebuddy.outbounds
	codex:       products.codex.outbounds
	commandcode: products.commandcode.outbounds
	continue:    products.continue.outbounds
	copilot:     products.copilot.outbounds
	crush:       products.crush.outbounds
	cursor:      products.cursor.outbounds
	devin:       products.devin.outbounds
	droid:       products.droid.outbounds
	freebuff:    products.freebuff.outbounds
	gemini:      products.gemini.outbounds
	goose:       products.goose.outbounds
	grok:        products.grok.outbounds
	hermes:      products.hermes.outbounds
	jcode:       products.jcode.outbounds
	kilo:        products.kilo.outbounds
	kimi:        products.kimi.outbounds
	kiro:        products.kiro.outbounds
	mimocode:    products.mimocode.outbounds
	minimax:     products.minimax.outbounds
	mistralvibe: products.mistralvibe.outbounds
	muse:        products.muse.outbounds
	omp:         products.omp.outbounds
	openclaude:  products.openclaude.outbounds
	openclaw:    products.openclaw.outbounds
	opencode:    products.opencode.outbounds
	opencode2:   products.opencode2.outbounds
	pi:          products.pi.outbounds
	primeagent:  products.primeagent.outbounds
	qoder:       products.qoder.outbounds
	qodercn:     products.qodercn.outbounds
	qwen:        products.qwen.outbounds
	reasonix:    products.reasonix.outbounds
	trae:        products.trae.outbounds
}

// The hosts of the install in the build of the managed image.
agenticBuild: {
	aider:       products.aider.buildOutbounds
	ante:        products.ante.buildOutbounds
	antigravity: products.antigravity.buildOutbounds
	cursor:      products.cursor.buildOutbounds
	devin:       products.devin.buildOutbounds
	hermes:      products.hermes.buildOutbounds
	jcode:       products.jcode.buildOutbounds
	kiro:        products.kiro.buildOutbounds
	mimocode:    products.mimocode.buildOutbounds
	minimax:     products.minimax.buildOutbounds
	mistralvibe: products.mistralvibe.buildOutbounds
	muse:        products.muse.buildOutbounds
	omp:         products.omp.buildOutbounds
	primeagent:  products.primeagent.buildOutbounds
	qoder:       products.qoder.buildOutbounds
	qodercn:     products.qodercn.buildOutbounds
	trae:        products.trae.buildOutbounds
}

// The languages. "run": the hosts of the package manager at run time. "build":
// the hosts of the build of an image that installs the tool with mise.
lang: {
	node:   {run: languages.node.outbounds, build: languages.node.buildOutbounds}
	pnpm:   {run: languages.node.pnpm.outbounds, build: languages.node.pnpm.buildOutbounds}
	yarn:   {run: languages.node.yarn.outbounds, build: languages.node.yarn.buildOutbounds}
	bun:    {run: languages.node.bun.outbounds, build: languages.node.bun.buildOutbounds}
	deno:   {run: languages.node.deno.outbounds, build: languages.node.deno.buildOutbounds}
	aube:   {run: languages.node.aube.outbounds, build: languages.node.aube.buildOutbounds}
	python: {run: languages.python.outbounds, build: languages.python.buildOutbounds}
	uv:     {run: languages.python.uv.outbounds, build: languages.python.uv.buildOutbounds}
	poetry: {run: languages.python.poetry.outbounds, build: languages.python.poetry.buildOutbounds}
	go:     {run: languages.go.outbounds, build: languages.go.buildOutbounds}
	rust:   {run: languages.rust.outbounds, build: languages.rust.buildOutbounds}
	java:   {build: languages.java.buildOutbounds}
	maven:  {run: languages.java.maven.outbounds, build: languages.java.maven.buildOutbounds}
	gradle: {run: languages.java.gradle.outbounds, build: languages.java.gradle.buildOutbounds}
	dotnet: {run: languages.dotnet.outbounds, build: languages.dotnet.buildOutbounds}
	php: {run: languages.php.outbounds, build: languages.php.buildOutbounds}
	ruby: {run: languages.ruby.outbounds, build: languages.ruby.buildOutbounds}
	kotlin: {run: languages.kotlin.outbounds, build: languages.kotlin.buildOutbounds}
	scala: {run: languages.scala.outbounds, build: languages.scala.buildOutbounds}
	clojure: {run: languages.clojure.outbounds, build: languages.clojure.buildOutbounds}
	lein: {run: languages.clojure.lein.outbounds, build: languages.clojure.lein.buildOutbounds}
	groovy: {run: languages.groovy.outbounds, build: languages.groovy.buildOutbounds}
	perl: {run: languages.perl.outbounds, build: languages.perl.buildOutbounds}
	dart:   {run: languages.dart.outbounds, build: languages.dart.buildOutbounds}
	elixir: {run: languages.elixir.outbounds, build: languages.elixir.buildOutbounds}
	erlang: {run: languages.erlang.outbounds, build: languages.erlang.buildOutbounds}
	haskell: {run: languages.haskell.outbounds, build: languages.haskell.buildOutbounds}
	julia:  {run: languages.julia.outbounds, build: languages.julia.buildOutbounds}
	ocaml:  {run: languages.ocaml.outbounds, build: languages.ocaml.buildOutbounds}
	r:      {run: languages.r.outbounds, build: languages.r.buildOutbounds}
	lua:    {run: languages.lua.outbounds, build: languages.lua.buildOutbounds}
	crystal: {run: languages.crystal.outbounds, build: languages.crystal.buildOutbounds}
	zig: {run: languages.zig.outbounds, build: languages.zig.buildOutbounds}
	swift: {run: languages.swift.outbounds, build: languages.swift.buildOutbounds}
	nim: {run: languages.nim.outbounds, build: languages.nim.buildOutbounds}
	cpp: {run: languages.cpp.outbounds, build: languages.cpp.buildOutbounds}
	conan: {run: languages.cpp.conan.outbounds, build: languages.cpp.conan.buildOutbounds}
	bash: {run: languages.bash.outbounds, build: languages.bash.buildOutbounds}
	typescript: {run: languages.typescript.outbounds, build: languages.typescript.buildOutbounds}
	racket: {run: languages.racket.outbounds, build: languages.racket.buildOutbounds}
}

// The presets, by category: their own hosts, without the ones of the presets that
// they require.
preset: {
	for c, set in {container: bundles.container, devops: bundles.devops, dev: bundles.dev} {
		(c): {for n, p in set {(n): {run: p.outbounds, build: p.buildOutbounds}}}
	}
}

// The ADEs and the IDEs: their own hosts ("ade.codex" has the ones of
// "agentic.codex").
ade: {
	orca: {run: ades.orca.outbounds, build: ades.orca.buildOutbounds}
	cursor: {run: ades.cursor.outbounds, build: ades.cursor.buildOutbounds}
	devin: {run: ades.devin.outbounds, build: ades.devin.buildOutbounds}
	codex: {run: ades.codex.outbounds, build: ades.codex.buildOutbounds}
	warp: {run: ades.warp.outbounds, build: ades.warp.buildOutbounds}
}
ide: {
	vscode: {run: ides.vscode.outbounds, build: ides.vscode.buildOutbounds}
	jetbrains: {run: ides.jetbrains.outbounds, build: ides.jetbrains.buildOutbounds}
	zed: {run: ides.zed.outbounds, build: ides.zed.buildOutbounds}
	neovim: {run: ides.neovim.outbounds, build: ides.neovim.buildOutbounds}
	emacs: {run: ides.emacs.outbounds, build: ides.emacs.buildOutbounds}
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
