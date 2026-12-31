// Package preset holds named bundles of tools, one struct for each category, one
// file for each struct: container.cue, dev.cue, and for "devops" one file for each category
// (devops_<category>.cue). A
// preset is used like a product: "(preset.devops.kubernetes & {#free: true}).#use".
// The IDEs (package "ide") and the ADEs (package "ade") have the same shape.
package preset

import "la-boiste.dev/boiste/mise/lang"

// A preset has the same names as a product of "lang" (outbounds, buildOutbounds,
// "#tools", "#packages", "#install", "#use") and can require other presets.
//
// A tool in "#tools" has a default version, *"latest" | string, so that the user
// can pin it: "#tools: kubectl: \"1.33\"".
#Preset: {
	// The hosts of the preset itself, without the ones of the required presets.
	outbounds:      *{} | {[string]: true}
	buildOutbounds: *{} | {[string]: true}
	#tools:         {[string]: string}
	#packages:      *{} | {[string]: true}
	#install:       *true | bool

	// The variables that make a tool of the preset trust the CA of the msb
	// network filter (see "lang.#msbCA").
	#caEnv: *{} | {[string]: string}

	// The presets that this one needs. "#use" holds what they hold, and what the
	// presets that they require hold. Two presets that require the same one
	// merge: tools, packages and hosts are sets.
	#requires: *[] | [...{...}]

	// true: the open-source tool in place of the common one (for example tofu
	// in place of terraform). The required presets get the same value.
	#free: *false | bool

	// This preset and all the ones that it requires, as one set of each kind.
	// The "#use" of the required presets are not embedded one in the other: CUE
	// then refuses a tool that "#free" selects ("field set was already referenced").
	_install: #install

	// The container engine of a preset: the image then holds it, and the sandbox
	// starts it behind the registry proxy. Two engines are a CUE error.
	#engine?: "docker" | "podman"

	// The volume of the storage of the engine, at "#statePath". Without it, the
	// storage is in the memory of the MicroVM and a stop deletes it.
	#state?:     _
	#statePath?: string

	#closure: {
		let free = #free
		let required = [for r in #requires {(r & {#free: free}).#closure}]
		tools: {
			#tools
			for c in required {c.tools}
		}
		packages: {
			#packages
			for c in required {c.packages}
		}
		caEnv: {
			#caEnv
			for c in required {c.caEnv}
		}
		run: {
			outbounds
			for c in required {c.run}
		}
		build: {
			buildOutbounds
			for c in required {c.build}
		}
		engines: {
			if #engine != _|_ {(#engine): true}
			for c in required {c.engines}
		}
	}

	#use: (lang.#Product & {
		outbounds:      #closure.run
		buildOutbounds: #closure.build
		#tools:         #closure.tools
		#packages:      #closure.packages
		#caEnv:         #closure.caEnv
		#install:       _install
		for e, _ in #closure.engines {#engine: e}
		// "ade.codex" has a "#state" of its own and no "#statePath".
		if #statePath != _|_ if #state != _|_ {#engineState: #state, #statePath: _path}
	}).#use

	_path: #statePath
}
