package agentic

import (
	"list"

	"la-boiste.dev/boiste"
)

// What every harness shares. A product is "name: #Harness & {...}".
#Harness: {
	// Other names that users give to this harness (see "#Product" of "lang").
	#aliases: *[] | [...string]

	// The hosts of the service of the harness. "#use" opens them (a rule set to
	// null removes one, false denies it).
	outbounds: {[string]: true}

	// The hosts that the install needs in the build, other than the ones that
	// the managed image adds itself. "#use" opens them in the build.
	buildOutbounds: *{} | {[string]: true}

	// The name of the harness in the set "harness" of the managed image.
	#harness: string

	// How the managed image installs the harness: "#npm" are the packages of the
	// npm global prefix (/usr/local on Wolfi, root owned), "#cmds" are other shell
	// commands, run after npm.
	#npm:  *[] | [...string]
	#cmds: *[] | [...string]

	// false: do not add this harness to the managed image (the "mise" package).
	#install: *true | bool

	// The npm registry that installs the harness in the image (a step of the
	// build, not of the run): one default entry, with no scope and no token. The
	// build then reaches that host and not registry.npmjs.org. Empty: the public
	// registry. See "boiste.#Registries".
	#registries: boiste.#Registries

	let _entries = [for n, e in #registries {e & {name: n}}]
	let _default = [for e in _entries if e.default {e}]

	#use: {
		// With "@public" in the rules of the sandbox, these hosts are open already.
		allowOutbound: {
			let public = (boiste.#IsPublic & {#rules: allowOutbound}).out
			if !public {for h, _ in outbounds {(h): *true | bool | null}}
			...
		}

		if #install {#mise: {buildOutbound: {for h, _ in buildOutbounds {(h): *true | bool | null}, ...}, ...}}
		if #install {#mise: {harness: {(#harness): {npm: #npm, cmds: #cmds}, ...}, ...}}
		if #install && len(#registries) > 0 {
			#mise: {npmRegistry: _default[0].url, ...}
		}
		if len(#registries) > 0 {
			if len(_default) != 1 {_defaultError: error("#registries of a harness: one default entry, not \(len(_default))")}
			if len(_entries) != len(_default) {_scopeError: error("#registries of a harness: the default entry only, no scope")}
			if list.Contains([for e in _entries {e.token != _|_}], true) {
				_tokenError: error("#registries of a harness: no token, the install of the image has no secret for it")
			}
		}
		...
	}
}
