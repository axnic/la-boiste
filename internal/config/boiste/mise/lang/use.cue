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
// The CA of the msb network filter in the MicroVM (msb writes it when the TLS
// interception is on). The only copy of the path.
#msbCA: "/.msb/tls/ca.pem"

// Where "#use" mounts the "#runtime" volume. All products use the same path, so
// that they share the one volume. The only copy of the path.
#pkgMount: "/home/agent/.runtime"

// How a tool reads its registries. A product sets it in "#registryTool", next to
// the renderer of its format; "#Product" holds no code for one tool.
//
//   - name: the name of the tool. Products with one name share their "#registries".
//   - scoped: the tool has scoped registries (an entry has a "scope" or is the default).
//   - token: the tool takes a token (a "${VAR}" that it reads from the environment).
//   - tokenPre, tokenSuf: the name of the variable of the token is
//     tokenPre + NAME + tokenSuf.
//   - file: the file that the tool reads, in the home of the agent; with no
//     "file", "render" gives variables ("env").
//   - render: the function that makes the content of the file, or the variables.
#RegistryTool: {
	name!:     string & !=""
	scoped!:   bool
	token!:    bool
	tokenPre!: string
	tokenSuf!: string
	file?:     string
	render!:   _
}

// What a renderer reads: the entries of "#registries" in the order of their
// names ("entries"), the default one ("default"), the others, and the variable
// of the token of each entry, by name.
#RegistryIn: {
	entries: [...]
	default: [...]
	others:  [...]
	tokenVar: [string]: string
}

#Product: {
	// Other names that users give to this product ("golang" for "go"). init and
	// onboarding accept them. No alias is the name of a product of the package.
	#aliases: *[] | [...string]

	// The hosts of the run time, "host:443". "#use" opens them.
	outbounds: {[string]: true}

	// The hosts that the build of the tools needs, other than the ones that the
	// managed image adds itself.
	buildOutbounds: *{} | {[string]: true}

	// mise tools to install, by name, with their version.
	#tools: {[string]: string}

	// apk packages that the tools need at run time (a name: true set).
	#packages: *{} | {[string]: true}

	// How the tool reads its registries (see "#RegistryTool"). The default, with no
	// name: not supported yet, "#registries" is then an error.
	#registryTool: *{name: "", scoped: false, token: false, tokenPre: "REGISTRY_", tokenSuf: "_TOKEN"} | #RegistryTool

	// Variables that make the tool trust the CA of the msb network filter
	// (name: value). A "su - agent" session does not keep the variables that
	// msb sets in the guest, so each tool that needs one gets it in the image.
	#caEnv: *{} | {[string]: string}

	// A volume of "volumes" for the downloaded packages: they stay after a
	// rebuild. "#use" mounts it at "#pkgMount" and sets "#pkgEnv". null: the
	// packages stay in the root disk.
	#runtime: *null | {kind: "dir" | "disk", ...}

	// The container engine of a preset, and the volume of its storage at
	// "#statePath". null: none.
	#engine?:      "docker" | "podman"
	#engineState?: {kind: "disk", ...}
	#statePath?:   string

	// The variables that move the package stores and caches into "#pkgMount"
	// (name: value). "#use" sets them only with "#runtime".
	#pkgEnv: *{} | {[string]: string}

	// false: the image is not a managed image, or it has "dotfiles" (they bring
	// the tools): "#use" adds no "#mise".
	#install: *true | bool

	// Commands that run in the MicroVM at each start (see "provision" of the
	// sandbox), by name.
	#provision: *{} | {[string]: {run!: string, optional: *false | bool}}

	// Registries of your own, by name (see "boiste.#Registries"). Empty: the
	// public registry.
	#registries: boiste.#Registries

	// The removed parameter. Without this field an open "#Product" would ignore
	// "#registry" and the public registry would stay open: it is an error.
	#registry?: _

	// The entries in the order of their names, and the default one.
	_names:   list.SortStrings([for n, _ in #registries {n}])
	_entries: [for n in _names let e = #registries[n] {e & {name: n}}]
	_default: [for e in _entries if e.default {e}]
	_others:  [for e in _entries if !e.default {e}]

	// The result to unify into "sandbox". Every host is open (a rule set to
	// null removes it, false denies it), except the public registry when a "#registries" entry
	// is the default. The tools and the build hosts join "#mise". The registries
	// become the files and the variables that the tool reads (see "#registryTool").
	#use: {
		// Copied key by key: "#caEnv" has a pattern for strings, and "env" also takes
		// {from: ...} values.
		env: {
			for k, v in #caEnv {(k): v}
			if #runtime != null for k, v in #pkgEnv {(k): v}
			...
		}

		if #runtime != null {mounts: {(#pkgMount): #runtime, ...}}

		if len(#provision) > 0 {provision: {#provision, ...}}

		if #engineState != _|_ {mounts: {(#statePath): #engineState, ...}}

		// With a default registry of your own, the public one stays closed.
		// With "@public" in the rules of the sandbox, these hosts are open already.
		allowOutbound: {
			let public = (boiste.#IsPublic & {#rules: allowOutbound}).out
			if len(_default) == 0 && !public {for h, _ in outbounds {(h): *true | bool | null}}
			...
		}

		if #install {
			#mise: {
				tools:         {#tools, ...}
				if len(#packages) > 0 {packages: {#packages, ...}}
				buildOutbound: {for h, _ in buildOutbounds {(h): *true | bool | null}, ...}
				if #engine != _|_ {containerEngine: #engine}
				...
			}
		}

		if #registry != _|_ {_removedRegistryError: error("#registry was replaced by #registries: a map by name, see the boiste library reference")}

		// Validation: Load checks the regular and the hidden fields, not the
		// definitions, so the entries are copied here, by tool.
		_check: {(_tool.name): #registries, ...}

		if len(#registries) > 0 {
			allowOutbound: {for e in _entries {"\(e.host):443": *true | bool | null}, ...}

			if len(_default) > 1 {_defaultError: error("#registries: one default entry at most, not \(len(_default))")}
			if _tool.name == "" {_toolError: error("#registries: not supported yet for this product")}

			for e in _entries {
				let urlHost = strings.Split(strings.Split(strings.TrimPrefix(e.url, "sparse+"), "://")[1], "/")[0]
				if urlHost != e.host {
					_hostError: error("registries.\(e.name): host must be the domain of the url (\(urlHost)), no port, no credential")
				}
				if e.scope != _|_ && !_tool.scoped {
					_scopeError: error("registries.\(e.name).scope: only npm, pnpm, aube, Yarn and Bun have scoped registries")
				}
				if _tool.scoped && (e.default == (e.scope != _|_)) {
					_kindError: error("registries.\(e.name): set default: true or a scope, one of the two")
				}
				if e.token != _|_ && !_tool.token {
					_tokenError: error("registries.\(e.name).token: the credentials go in the URL as basic auth, and a placeholder in that URL is not known to work")
				}

				// The MicroVM holds a placeholder: msb puts the token in the
				// headers of the requests to the host only. The variable is named
				// by the entry, so one name is one host in the whole sandbox:
				// "_registryHost" makes two hosts for one name an error that names
				// the variable, and the same token never goes to a second host.
				if e.token != _|_ {
					secrets: {(_tokenVar[e.name]): {from: e.token, sendTo: (e.host): true, _registryHost: e.host}, ...}
				}
			}

			// A name that differs by "-" and "_" only would share a variable.
			_clash: {(_tool.name): {for e in _entries {(_upper[e.name]): e.name}}, ...}

			// The file that the tool reads, or its variables.
			if _tool.render != _|_ {
				let out = (_tool.render & {in: _in}).out
				if _tool.file != _|_ {files: {(_tool.file): {content: out, ...}, ...}}
				if _tool.file == _|_ {env: {for k, v in out {(k): v}, ...}}
			}
		}
		...
	}

	_tool: #registryTool

	// What the renderers read.
	_in: {entries: _entries, default: _default, others: _others, tokenVar: _tokenVar}

	// The name of each entry in capitals, and the variable of its token.
	_upper:    {for e in _entries {(e.name): strings.Replace(strings.ToUpper(e.name), "-", "_", -1)}}
	_tokenVar: {for e in _entries {(e.name): _tool.tokenPre + _upper[e.name] + _tool.tokenSuf}}
	...
}
