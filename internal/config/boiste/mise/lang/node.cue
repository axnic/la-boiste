package lang

import (
	"list"
	"strings"

	"la-boiste.dev/boiste/mise"
)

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
	#aliases: ["javascript", "nodejs"]
	// Hosts of "npm install": the public registry.
	outbounds: {"registry.npmjs.org:443": true}

	// Hosts of the build of an image that installs Node.js with mise.
	buildOutbounds: {"nodejs.org:443": true}

	// Node.js and npm. #version: a version of Node.js ("22", "lts"...).
	#version:      *"lts" | string
	#tools:        {node: #version}
	#registryTool: {name: "npm", scoped: true, token: true, tokenPre: "REGISTRY_", tokenSuf: "_TOKEN", file: "/home/agent/.npmrc", render: #npmrc}
	#pkgEnv:       npm_config_cache: "\(#pkgMount)/npm"

	// pnpm. It reads the .npmrc of npm.
	pnpm: #Product & _nodeCA & {
		outbounds: node.outbounds

		// Node.js, the version list and the attestations of pnpm.
		buildOutbounds: mise.#buildHosts.tools

		#version:      *"lts" | string
		#pnpm:         *"latest" | string
		#tools:        {node: #version, pnpm: #pnpm}
		#registryTool: node.#registryTool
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
		#registryTool: {name: "yarn", scoped: true, token: true, tokenPre: "REGISTRY_", tokenSuf: "_TOKEN", file: "/home/agent/.yarnrc.yml", render: #yarnrc}
		// The global folder holds the cache of Yarn.
		#pkgEnv: YARN_GLOBAL_FOLDER: "\(#pkgMount)/yarn"
	}

	// Bun.
	bun: #Product & _nodeCA & {
		outbounds:      node.outbounds
		buildOutbounds: {"mise-versions.jdx.dev:443": true}
		#version:       *"latest" | string
		#tools:         {bun: #version}
		#registryTool: {name: "bun", scoped: true, token: true, tokenPre: "REGISTRY_", tokenSuf: "_TOKEN", file: "/home/agent/.bunfig.toml", render: #bunfig}
		#pkgEnv:        BUN_INSTALL_CACHE_DIR: "\(#pkgMount)/bun"
	}

	// Deno.
	deno: #Product & _nodeCA & {
		// JSR, the npm registry and the URL imports of deno.land.
		outbounds:      node.outbounds & {"jsr.io:443": true, "deno.land:443": true}
		buildOutbounds: {"dl.deno.land:443": true, "mise-versions.jdx.dev:443": true}
		#version:       *"latest" | string
		#tools:         {deno: #version}
		#pkgEnv:        DENO_DIR: "\(#pkgMount)/deno"
		// Deno has its own root certificates: the CA of the msb filter.
		#caEnv: DENO_CERT: #msbCA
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
		#registryTool: node.#registryTool
		// "AUBE_*" wins over the "npm_config_*" that pnpm sets.
		#pkgEnv: {
			AUBE_STORE_DIR: "\(#pkgMount)/aube/store"
			AUBE_CACHE_DIR: "\(#pkgMount)/aube/cache"
		}
	}
}

// .npmrc (npm, pnpm): the token is a "${VAR}" that npm reads from the
// environment, where the MicroVM holds the placeholder.
#npmrc: {
	in: #RegistryIn
	out: strings.Join(list.Concat([
		[for e in in.default {"registry=\(e.url)"}],
		[for e in in.others {"\(e.scope):registry=\(e.url)"}],
		[for e in in.entries if e.token != _|_ {"\(strings.TrimPrefix(strings.TrimSuffix(e.url, "/"), "https:"))/:_authToken=${\(in.tokenVar[e.name])}"}],
	]), "\n") + "\n"
}

// .yarnrc.yml (Yarn Berry).
#yarnrc: {
	in: #RegistryIn
	out: strings.Join(list.Concat([
		[for e in in.default {"npmRegistryServer: \"\(e.url)\""}],
		[for e in in.default if e.token != _|_ {"npmAlwaysAuth: true\nnpmAuthToken: \"${\(in.tokenVar[e.name])}\""}],
		[if len(in.others) > 0 {"npmScopes:"}],
		[for e in in.others {"  \(strings.TrimPrefix(e.scope, "@")):\n    npmRegistryServer: \"\(e.url)\"" + [if e.token != _|_ {"\n    npmAlwaysAuth: true\n    npmAuthToken: \"${\(in.tokenVar[e.name])}\""}, ""][0]}],
	]), "\n") + "\n"
}

// bunfig.toml (Bun): "$VAR" in a token is read from the environment.
#bunfig: {
	in: #RegistryIn
	out: strings.Join(list.Concat([
		[if len(in.default) > 0 {"[install]"}],
		[for e in in.default {"registry = { url = \"\(e.url)\"" + [if e.token != _|_ {", token = \"$\(in.tokenVar[e.name])\""}, ""][0] + " }"}],
		[if len(in.others) > 0 {"[install.scopes]"}],
		[for e in in.others {"\"\(e.scope)\" = { url = \"\(e.url)\"" + [if e.token != _|_ {", token = \"$\(in.tokenVar[e.name])\""}, ""][0] + " }"}],
	]), "\n") + "\n"
}
