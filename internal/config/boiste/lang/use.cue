package lang

import "la-boiste.dev/boiste"

// The function that every language product shares. A product gives the tools
// to install and the variables that carry the URL of a package registry.
#Use: {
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

	// The hosts that the build of the tools needs, other than the ones that the
	// "mise" image adds itself.
	#buildOutbounds: *{} | {[string]: true}

	// false: the image is not a "mise" image, or it has "dotfiles" (they bring
	// the tools): "#mise" is empty.
	#install: *true | bool

	// What this product adds to the inputs of the "mise" image: join it with
	// "mise.#Image & ...#mise".
	#mise: {
		if #install {
			tools: {#tools, ...}
			buildOutbound: {for h, _ in #buildOutbounds {(h): true}, ...}
		}
		...
	}

	// Commands that run in the MicroVM at each start (see "provision" of the
	// sandbox), by name.
	#provision: *{} | {[string]: {run!: string, optional: *false | bool}}

	// A registry of your own, instead of the public one. null: the public one.
	#registry: *null | boiste.#Registry

	out: {
		env: #caEnv

		if len(#provision) > 0 {provision: #provision}

		if #registry != null {
			env: {for n in #registryEnv {(n): #registry.url}}
			allowOutbound: {"\(#registry.host):443": true}

			// The MicroVM holds a placeholder: msb puts the token in the
			// headers of the requests to the host only.
			if #registry.token != _|_ {
				if #tokenEnv == "" {
					_tokenError: error("registry.token: \(#tokenError)")
				}
				if #tokenEnv != "" {
					env: #tokenEnvExtra
					secrets: (#tokenEnv): {from: #registry.token, sendTo: {(#registry.host): true}}
				}
			}
		}

		...
	}

	...
}
