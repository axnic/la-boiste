package lang

import (
	"list"
	"strings"

	"la-boiste.dev/boiste"
)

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

	// How the tool reads its registries: "npm" (npm and pnpm: .npmrc), "yarn"
	// (.yarnrc.yml), "bun" (bunfig.toml), "pip", "uv", "go" (GOPROXY) or "cargo"
	// (config.toml). "": not supported yet, "#registries" is then an error.
	#registryTool: *"" | "npm" | "yarn" | "bun" | "pip" | "uv" | "go" | "cargo"

	// Variables that make the tool trust the CA of the msb network filter
	// (name: value). A "su - agent" session does not keep the variables that
	// msb sets in the guest, so each tool that needs one gets it in the image.
	#caEnv: *{} | {[string]: string}

	// false: the image is not a managed image, or it has "dotfiles" (they bring
	// the tools): "#use" adds no "#mise".
	#install: *true | bool

	// Commands that run in the MicroVM at each start (see "provision" of the
	// sandbox), by name.
	#provision: *{} | {[string]: {run!: string, optional: *false | bool}}

	// Registries of your own, by name (see "boiste.#Registries"). Empty: the
	// public registry.
	#registries: boiste.#Registries

	// The old parameter. It is not an alias: without this, "#registry" would be
	// ignored and the public registry would stay open.
	#registry?: _

	// The entries in the order of their names, and the default one.
	_names:   list.SortStrings([for n, _ in #registries {n}])
	_entries: [for n in _names let e = #registries[n] {e & {name: n}}]
	_default: [for e in _entries if e.default {e}]
	_others:  [for e in _entries if !e.default {e}]

	// The result to unify into "sandbox". Every host is open (a rule set to
	// false closes it), except the public registry when a "#registries" entry
	// is the default. The tools and the build hosts join "#mise". The registries
	// become the files and the variables that the tool reads (see "#registryTool").
	#use: {
		env: {#caEnv, ...}

		if len(#provision) > 0 {provision: {#provision, ...}}

		// With a default registry of your own, the public one stays closed.
		allowOutbound: {if len(_default) == 0 {for h, _ in outbounds {(h): *true | bool}}, ...}

		if #install {
			#mise: {
				tools: {#tools, ...}
				buildOutbound: {for h, _ in buildOutbounds {(h): *true | bool}, ...}
				...
			}
		}

		// Validation: Load checks the regular and the hidden fields, not the
		// definitions, so the entries are copied here, by tool.
		_check: {(#registryTool): #registries, ...}

		if #registry != _|_ {_oldError: error("#registry was replaced by #registries: a map by name, see the boiste library reference")}

		if len(#registries) > 0 {
			allowOutbound: {for e in _entries {"\(e.host):443": *true | bool}, ...}

			if len(_default) > 1 {_defaultError: error("#registries: one default entry at most, not \(len(_default))")}
			if #registryTool == "" {_toolError: error("#registries: not supported yet for this product")}

			for e in _entries {
				let urlHost = strings.Split(strings.Split(strings.TrimPrefix(e.url, "sparse+"), "://")[1], "/")[0]
				if urlHost != e.host {
					_hostError: error("registries.\(e.name): host must be the domain of the url (\(urlHost)), no port, no credential")
				}
				if e.scope != _|_ && !list.Contains(["npm", "yarn", "bun"], #registryTool) {
					_scopeError: error("registries.\(e.name).scope: only npm, pnpm, Yarn and Bun have scoped registries")
				}
				if list.Contains(["npm", "yarn", "bun"], #registryTool) && (e.default == (e.scope != _|_)) {
					_kindError: error("registries.\(e.name): set default: true or a scope, one of the two")
				}
				if e.token != _|_ && list.Contains(["pip", "uv", "go"], #registryTool) {
					_tokenError: error("registries.\(e.name).token: the credentials go in the URL as basic auth, and msb does not replace a placeholder inside a base64 header")
				}

				// The MicroVM holds a placeholder: msb puts the token in the
				// headers of the requests to the host only.
				if e.token != _|_ {
					secrets: {(_tokenVar[e.name]): {from: e.token, sendTo: {(e.host): true}}, ...}
				}
			}

			// A name that differs by "-" and "_" only would share a variable.
			_clash: {(#registryTool): {for e in _entries {(_upper[e.name]): e.name}}, ...}

			if #registryTool == "npm" {
				files: {"/home/agent/.npmrc": {content: _npmrc, ...}, ...}
			}
			if #registryTool == "yarn" {
				files: {"/home/agent/.yarnrc.yml": {content: _yarnrc, ...}, ...}
			}
			if #registryTool == "bun" {
				files: {"/home/agent/.bunfig.toml": {content: _bunfig, ...}, ...}
			}
			if #registryTool == "pip" {
				env: {
					if len(_default) > 0 {PIP_INDEX_URL: _default[0].url}
					if len(_others) > 0 {PIP_EXTRA_INDEX_URL: strings.Join([for e in _others {e.url}], " ")}
					...
				}
			}
			if #registryTool == "uv" {
				env: {
					if len(_default) > 0 {UV_DEFAULT_INDEX: _default[0].url}
					if len(_others) > 0 {UV_INDEX: strings.Join([for e in _others {e.url}], " ")}
					...
				}
			}
			if #registryTool == "go" {
				// "," : the next proxy only after a 404 or a 410.
				env: GOPROXY: strings.Join(list.Concat([[for e in _default {e.url}], [for e in _others {e.url}], [if len(_default) == 0 {"https://proxy.golang.org,direct"}]]), ",")
			}
			if #registryTool == "cargo" {
				files: {"/home/agent/.cargo/config.toml": {content: _cargo, ...}, ...}
			}
		}

		...
	}

	// The name of each entry in capitals, and the variable of its token.
	_upper:    {for e in _entries {(e.name): strings.Replace(strings.ToUpper(e.name), "-", "_", -1)}}
	_tokenVar: {for e in _entries {(e.name): [if #registryTool == "cargo" {"CARGO_REGISTRIES_\(_upper[e.name])_TOKEN"}, "REGISTRY_\(_upper[e.name])_TOKEN"][0]}}

	// .npmrc (npm, pnpm): the token is a "${VAR}" that npm reads from the
	// environment, where the MicroVM holds the placeholder.
	_npmrc: strings.Join(list.Concat([
		[for e in _default {"registry=\(e.url)"}],
		[for e in _others {"\(e.scope):registry=\(e.url)"}],
		[for e in _entries if e.token != _|_ {"\(strings.TrimPrefix(strings.TrimSuffix(e.url, "/"), "https:"))/:_authToken=${\(_tokenVar[e.name])}"}],
	]), "\n") + "\n"

	// .yarnrc.yml (Yarn Berry).
	_yarnrc: strings.Join(list.Concat([
		[for e in _default {"npmRegistryServer: \"\(e.url)\""}],
		[for e in _default if e.token != _|_ {"npmAlwaysAuth: true\nnpmAuthToken: \"${\(_tokenVar[e.name])}\""}],
		[if len(_others) > 0 {"npmScopes:"}],
		[for e in _others {"  \(strings.TrimPrefix(e.scope, "@")):\n    npmRegistryServer: \"\(e.url)\"" + [if e.token != _|_ {"\n    npmAlwaysAuth: true\n    npmAuthToken: \"${\(_tokenVar[e.name])}\""}, ""][0]}],
	]), "\n") + "\n"

	// bunfig.toml (Bun): "$VAR" in a token is read from the environment.
	_bunfig: strings.Join(list.Concat([
		[if len(_default) > 0 {"[install]"}],
		[for e in _default {"registry = { url = \"\(e.url)\"" + [if e.token != _|_ {", token = \"$\(_tokenVar[e.name])\""}, ""][0] + " }"}],
		[if len(_others) > 0 {"[install.scopes]"}],
		[for e in _others {"\"\(e.scope)\" = { url = \"\(e.url)\"" + [if e.token != _|_ {", token = \"$\(_tokenVar[e.name])\""}, ""][0] + " }"}],
	]), "\n") + "\n"

	// config.toml of cargo. The default replaces crates.io. A token is in the
	// variable CARGO_REGISTRIES_<NAME>_TOKEN.
	_cargo: strings.Join(list.Concat([
		[for e in _entries {"[registries.\(e.name)]\nindex = \"\(e.url)\"\n"}],
		[for e in _default {"[registry]\ndefault = \"\(e.name)\"\n\n[source.crates-io]\nreplace-with = \"\(e.name)\"\n"}],
	]), "\n")

	...
}
