package lang

import "la-boiste.dev/boiste/mise"

// Node.js with npm, and the other package managers of Node.js. Each #use
// installs its tools with mise. The hosts of each product were tested with a
// closed network on a MicroVM (msb 0.8.5); the base hosts of a mise image
// (the "mise" package) are not in these sets. A Node.js image also
// needs the apk package "libatomic" at run time (not a host): "#packages"
// adds it.

// The CA of the msb filter, for the Node.js tools: one file (see "#msbCA").
// The tool and the variable are the same for every Node.js product but the
// package manager, which each product sets.
_nodeCA: {#caEnv: NODE_EXTRA_CA_CERTS: #msbCA, #packages: {libatomic: true}}

node: #Product & _nodeCA & {
	// Hosts of "npm install": the public registry.
	outbounds: {"registry.npmjs.org:443": true}

	// Hosts of the build of an image that installs Node.js with mise.
	buildOutbounds: {"nodejs.org:443": true}

	// Node.js and npm. #version: a version of Node.js ("22", "lts"...).
	#version:      *"lts" | string
	#tools:        {node: #version}
	#registryTool: "npm"
	#pkgEnv:       npm_config_cache: "\(#pkgMount)/npm"

	// pnpm. It reads the .npmrc of npm.
	pnpm: #Product & _nodeCA & {
		outbounds: node.outbounds

		// Node.js, the version list and the attestations of pnpm.
		buildOutbounds: mise.#buildHosts.tools

		#version:      *"lts" | string
		#pnpm:         *"latest" | string
		#tools:        {node: #version, pnpm: #pnpm}
		#registryTool: "npm"
		// pnpm 11 reads "pnpm_config_*", older versions read "npm_config_*".
		#pkgEnv: {
			pnpm_config_store_dir: "\(#pkgMount)/pnpm"
			npm_config_store_dir:  "\(#pkgMount)/pnpm"
		}
	}

	// Yarn (Berry).
	yarn: #Product & _nodeCA & {
		// The default registry of Yarn is registry.yarnpkg.com.
		outbounds:      node.outbounds & {"registry.yarnpkg.com:443": true}
		buildOutbounds: node.buildOutbounds & {"repo.yarnpkg.com:443": true}

		#version:      *"lts" | string
		#yarn:         *"latest" | string
		#tools:        {node: #version, yarn: #yarn}
		#registryTool: "yarn"
		// The global folder holds the cache of Yarn.
		#pkgEnv: YARN_GLOBAL_FOLDER: "\(#pkgMount)/yarn"
	}

	// Bun.
	bun: #Product & _nodeCA & {
		outbounds:      node.outbounds
		buildOutbounds: {"mise-versions.jdx.dev:443": true}
		#version:       *"latest" | string
		#tools:         {bun: #version}
		#registryTool:  "bun"
		#pkgEnv:        BUN_INSTALL_CACHE_DIR: "\(#pkgMount)/bun"
	}

	// aube. https://aube.sh. It reads the .npmrc of npm, and it trusts the
	// system store.
	aube: #Product & _nodeCA & {
		// "aube add" asks OSV for malicious packages and api.npmjs.org for the
		// download count. Without them it goes on, with no check.
		outbounds: node.outbounds & {"api.osv.dev:443": true, "api.npmjs.org:443": true}

		// mise reads the skill of aube from the source repository.
		buildOutbounds: {
			for h, v in mise.#buildHosts.tools {(h): v}
			"raw.githubusercontent.com:443": true
		}

		#version:      *"lts" | string
		#aube:         *"latest" | string
		#tools:        {node: #version, aube: #aube}
		#registryTool: "npm"
		// "AUBE_*" wins over the "npm_config_*" that pnpm sets.
		#pkgEnv: {
			AUBE_STORE_DIR: "\(#pkgMount)/aube/store"
			AUBE_CACHE_DIR: "\(#pkgMount)/aube/cache"
		}
	}
}
