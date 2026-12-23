package lang

import "la-boiste.dev/boiste"

// Node.js with npm, and the other package managers of Node.js. Each #use
// installs its tools with mise. The hosts of each product were tested with a
// closed network on a MicroVM (msb 0.8.5); the base hosts of a mise image
// (boiste.mise.base) are not in these sets: join them. A Node.js image also
// needs the apk package "libatomic" at run time (not a host).

node: {
	// Hosts of "npm install": the public registry.
	outbounds: {"registry.npmjs.org:443": true}

	// Hosts of the build of an image that installs Node.js with mise.
	buildOutbounds: {"nodejs.org:443": true}

	// Node.js and npm. #version: a version of Node.js ("22", "lts"...).
	#use: #Use & {
		#version:     *"lts" | string
		#tools:       {node: #version}
		#registryEnv: ["NPM_CONFIG_REGISTRY"]
	}

	// pnpm. It reads NPM_CONFIG_REGISTRY too.
	pnpm: {
		outbounds: node.outbounds

		// Node.js, the version list and the attestations of pnpm.
		buildOutbounds: boiste.mise.tools

		#use: #Use & {
			#version:     *"lts" | string
			#pnpm:        *"latest" | string
			#tools:       {node: #version, pnpm: #pnpm}
			#registryEnv: ["NPM_CONFIG_REGISTRY"]
		}
	}

	// Yarn (Berry).
	yarn: {
		// The default registry of Yarn is registry.yarnpkg.com.
		outbounds: node.outbounds & {"registry.yarnpkg.com:443": true}
		buildOutbounds: node.buildOutbounds & {"repo.yarnpkg.com:443": true}

		#use: #Use & {
			#version:     *"lts" | string
			#yarn:        *"latest" | string
			#tools:       {node: #version, yarn: #yarn}
			#registryEnv: ["YARN_NPM_REGISTRY_SERVER"]
		}
	}

	// Bun.
	bun: {
		outbounds: node.outbounds
		buildOutbounds: {"mise-versions.jdx.dev:443": true}

		#use: #Use & {
			#version:     *"latest" | string
			#tools:       {bun: #version}
			#registryEnv: ["BUN_CONFIG_REGISTRY"]
		}
	}
}
