package lang

import "la-boiste.dev/boiste"

// Node.js with npm, and the other package managers of Node.js. Each #use
// installs Node.js with mise. The hosts come from the documentation of each
// tool, not from a build of this helper.
node: {
	// Hosts of "npm install": the public registry.
	outbounds: {"registry.npmjs.org:443": true}

	// Hosts of the build of an image that installs Node.js with mise.
	buildOutbounds: boiste.mise.tools

	// Node.js and npm. #version: a version of Node.js ("22", "lts"...).
	#use: #Use & {
		#version:     *"lts" | string
		#tools:       {node: #version}
		#registryEnv: ["NPM_CONFIG_REGISTRY"]
	}

	// pnpm. It reads NPM_CONFIG_REGISTRY too.
	pnpm: {
		#use: #Use & {
			#version:     *"lts" | string
			#pnpm:        *"latest" | string
			#tools:       {node: #version, pnpm: #pnpm}
			#registryEnv: ["NPM_CONFIG_REGISTRY"]
		}
	}

	// Yarn (Berry).
	yarn: {
		#use: #Use & {
			#version:     *"lts" | string
			#yarn:        *"latest" | string
			#tools:       {node: #version, yarn: #yarn}
			#registryEnv: ["YARN_NPM_REGISTRY_SERVER"]
		}
	}

	// Bun.
	bun: {
		#use: #Use & {
			#version:     *"latest" | string
			#tools:       {bun: #version}
			#registryEnv: ["BUN_CONFIG_REGISTRY"]
		}
	}
}
