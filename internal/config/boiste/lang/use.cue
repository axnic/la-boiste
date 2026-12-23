package lang

import "la-boiste.dev/boiste"

// What every language product shares. A product gives the tools to install
// (the "#tools" parameter, from its own parameters like "#version") and the
// variables that carry the URL of a package registry. Select the result with
// "#use": "(lang.node & {#version: \"22\"}).#use". "#use" holds no parameter, so
// that several of them unify into one "sandbox".
#Product: {
	// The hosts of the run time, "host:443". "#use" opens them.
	outbounds: {[string]: true}

	// The hosts that the build of the tools needs, other than the ones that the
	// managed image adds itself.
	buildOutbounds: *{} | {[string]: true}

	// mise tools to install, by name, with their version.
	#tools: {[string]: string}

	// Names of the environment variables that hold the URL of the registry.
	#registryEnv: [...string]

	// Variables that make the tool trust the CA of the msb network filter
	// (name: value). A "su - agent" session does not keep the variables that
	// msb sets in the guest, so each tool that needs one gets it in the image.
	#caEnv: *{} | {[string]: string}

	// The variable that the tool reads for a bearer token, and the other
	// variables that it needs to send it. "": the tool cannot take a token
	// from a variable, "token" of a registry is then an error.
	#tokenEnv:      *"" | string
	#tokenEnvExtra: {[string]: string}
	#tokenError:    *"" | string

	// false: the image is not a managed image, or it has "dotfiles" (they bring
	// the tools): "#use" adds no "#mise".
	#install: *true | bool

	// Commands that run in the MicroVM at each start (see "provision" of the
	// sandbox), by name.
	#provision: *{} | {[string]: {run!: string, optional: *false | bool}}

	// A registry of your own, instead of the public one. null: the public one.
	#registry: *null | boiste.#Registry

	// The result to unify into "sandbox". Every host is open (a rule set to
	// false closes it), except the public registry when "#registry" is set,, and the tools and the build hosts join "#mise".
	#use: {
		env: {#caEnv, ...}

		if len(#provision) > 0 {provision: {#provision, ...}}

		// With a registry of your own, the public one stays closed.
		allowOutbound: {if #registry == null {for h, _ in outbounds {(h): *true | bool}}, ...}

		if #install {
			#mise: {
				tools: {#tools, ...}
				buildOutbound: {for h, _ in buildOutbounds {(h): *true | bool}, ...}
				...
			}
		}

		if #registry != null {
			env: {for n in #registryEnv {(n): #registry.url}, ...}
			allowOutbound: {"\(#registry.host):443": *true | bool, ...}

			// The MicroVM holds a placeholder: msb puts the token in the
			// headers of the requests to the host only.
			if #registry.token != _|_ {
				if #tokenEnv == "" {
					_tokenError: error("registry.token: \(#tokenError)")
				}
				if #tokenEnv != "" {
					env: {#tokenEnvExtra, ...}
					secrets: {(#tokenEnv): {from: #registry.token, sendTo: {(#registry.host): true}}, ...}
				}
			}
		}

		...
	}

	...
}
