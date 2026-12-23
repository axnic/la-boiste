package lang

import "la-boiste.dev/boiste/mise"

// Node.js with npm, and the other package managers of Node.js. Each #use
// installs its tools with mise. The hosts of each product were tested with a
// closed network on a MicroVM (msb 0.8.5); the base hosts of a mise image
// (the "mise" package) are not in these sets. A Node.js image also
// needs the apk package "libatomic" at run time (not a host).

node: #Product & {
	// Hosts of "npm install": the public registry.
	outbounds: {"registry.npmjs.org:443": true}

	// Hosts of the build of an image that installs Node.js with mise.
	buildOutbounds: {"nodejs.org:443": true}

	// Node.js and npm. #version: a version of Node.js ("22", "lts"...).
	#version:     *"lts" | string
	#tools:       {node: #version}
	#registryTool: "npm"
	#caEnv:       {NODE_EXTRA_CA_CERTS: "/.msb/tls/ca.pem"}

	// pnpm. It reads the .npmrc of npm.
	pnpm: #Product & {
		outbounds: node.outbounds

		// Node.js, the version list and the attestations of pnpm.
		buildOutbounds: mise.#buildHosts.tools

		#version:     *"lts" | string
		#pnpm:        *"latest" | string
		#tools:       {node: #version, pnpm: #pnpm}
		#registryTool: "npm"
		#caEnv:       {NODE_EXTRA_CA_CERTS: "/.msb/tls/ca.pem"}
	}

	// Yarn (Berry).
	yarn: #Product & {
		// The default registry of Yarn is registry.yarnpkg.com.
		outbounds: node.outbounds & {"registry.yarnpkg.com:443": true}
		buildOutbounds: node.buildOutbounds & {"repo.yarnpkg.com:443": true}

		#version:     *"lts" | string
		#yarn:        *"latest" | string
		#tools:       {node: #version, yarn: #yarn}
		#registryTool: "yarn"
		#caEnv:       {NODE_EXTRA_CA_CERTS: "/.msb/tls/ca.pem"}
	}

	// Bun.
	bun: #Product & {
		outbounds: node.outbounds
		buildOutbounds: {"mise-versions.jdx.dev:443": true}

		#version:     *"latest" | string
		#tools:       {bun: #version}
		#registryTool: "bun"
		#caEnv:       {NODE_EXTRA_CA_CERTS: "/.msb/tls/ca.pem"}
	}
}
