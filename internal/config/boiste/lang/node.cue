package lang

import "la-boiste.dev/boiste/mise"

// Node.js with npm, and the other package managers of Node.js. Each #use
// installs its tools with mise. The hosts of each product were tested with a
// closed network on a MicroVM (msb 0.8.5); the base hosts of a mise image
// (the "mise" package) are not in these sets. A Node.js image also
// needs the apk package "libatomic" at run time (not a host).

node: {
	// Hosts of "npm install": the public registry.
	outbounds: {"registry.npmjs.org:443": true}

	// Hosts of the build of an image that installs Node.js with mise.
	buildOutbounds: {"nodejs.org:443": true}

	// Node.js and npm. #version: a version of Node.js ("22", "lts"...).
	#use: #Use & {
		#buildOutbounds: buildOutbounds
		#version:     *"lts" | string
		#tools:       {node: #version}
		#registryEnv: ["NPM_CONFIG_REGISTRY"]
		#caEnv:       {NODE_EXTRA_CA_CERTS: "/.msb/tls/ca.pem"}
		#tokenError:    "npm reads its token from the variable npm_config_//<host>/:_authToken, a name that a secret cannot have, or from an .npmrc file that this helper cannot write"
	}

	// pnpm. It reads NPM_CONFIG_REGISTRY too.
	pnpm: {
		outbounds: node.outbounds

		// Node.js, the version list and the attestations of pnpm.
		buildOutbounds: mise.#buildHosts.tools

		#use: #Use & {
			#buildOutbounds: buildOutbounds
			#version:     *"lts" | string
			#pnpm:        *"latest" | string
			#tools:       {node: #version, pnpm: #pnpm}
			#registryEnv: ["NPM_CONFIG_REGISTRY"]
			#caEnv:       {NODE_EXTRA_CA_CERTS: "/.msb/tls/ca.pem"}
			#tokenError:    "npm reads its token from the variable npm_config_//<host>/:_authToken, a name that a secret cannot have, or from an .npmrc file that this helper cannot write"
		}
	}

	// Yarn (Berry).
	yarn: {
		// The default registry of Yarn is registry.yarnpkg.com.
		outbounds: node.outbounds & {"registry.yarnpkg.com:443": true}
		buildOutbounds: node.buildOutbounds & {"repo.yarnpkg.com:443": true}

		#use: #Use & {
			#buildOutbounds: buildOutbounds
			#version:     *"lts" | string
			#yarn:        *"latest" | string
			#tools:       {node: #version, yarn: #yarn}
			#registryEnv: ["YARN_NPM_REGISTRY_SERVER"]
			#caEnv:       {NODE_EXTRA_CA_CERTS: "/.msb/tls/ca.pem"}
			#tokenEnv:      "YARN_NPM_AUTH_TOKEN"
			// Yarn sends the token on a read request only with this.
			#tokenEnvExtra: {YARN_NPM_ALWAYS_AUTH: "true"}
		}
	}

	// Bun.
	bun: {
		outbounds: node.outbounds
		buildOutbounds: {"mise-versions.jdx.dev:443": true}

		#use: #Use & {
			#buildOutbounds: buildOutbounds
			#version:     *"latest" | string
			#tools:       {bun: #version}
			#registryEnv: ["BUN_CONFIG_REGISTRY"]
			#caEnv:       {NODE_EXTRA_CA_CERTS: "/.msb/tls/ca.pem"}
			#tokenEnv:    "BUN_CONFIG_TOKEN"
		}
	}
}
