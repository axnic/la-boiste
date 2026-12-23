package lang

import (
	"list"
	"strings"
)

// How each tool reads its registries. "#Product" (use.cue) reads this table and
// holds no code for one tool.
//
//   - scoped: the tool has scoped registries (an entry has a "scope" or is the default).
//   - token: the tool takes a token (a "${VAR}" that it reads from the environment).
//   - tokenPre, tokenSuf: the name of the variable of the token is
//     tokenPre + NAME + tokenSuf.
//   - file: the file that the tool reads, in the home of the agent; with no
//     "file", "render" gives variables ("env").
//   - render: the function that makes the content of the file, or the variables.
//
// "" is a product with no support yet: "#registries" is then an error.
#registryTools: {
	"":   {scoped: false, token: false, tokenPre: "REGISTRY_", tokenSuf: "_TOKEN"}
	npm:  {scoped: true, token: true, tokenPre: "REGISTRY_", tokenSuf: "_TOKEN", file: "/home/agent/.npmrc", render: #npmrc}
	yarn: {scoped: true, token: true, tokenPre: "REGISTRY_", tokenSuf: "_TOKEN", file: "/home/agent/.yarnrc.yml", render: #yarnrc}
	bun:  {scoped: true, token: true, tokenPre: "REGISTRY_", tokenSuf: "_TOKEN", file: "/home/agent/.bunfig.toml", render: #bunfig}
	pip:  {scoped: false, token: false, tokenPre: "REGISTRY_", tokenSuf: "_TOKEN", render: #pipEnv}
	uv:   {scoped: false, token: false, tokenPre: "REGISTRY_", tokenSuf: "_TOKEN", render: #uvEnv}
	go:   {scoped: false, token: false, tokenPre: "REGISTRY_", tokenSuf: "_TOKEN", render: #goEnv}
	// A token is in the variable CARGO_REGISTRIES_<NAME>_TOKEN.
	cargo: {scoped: false, token: true, tokenPre: "CARGO_REGISTRIES_", tokenSuf: "_TOKEN", file: "/home/agent/.cargo/config.toml", render: #cargoToml}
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

// config.toml of cargo. The default replaces crates.io.
#cargoToml: {
	in: #RegistryIn
	out: strings.Join(list.Concat([
		[for e in in.entries {"[registries.\(e.name)]\nindex = \"\(e.url)\"\n"}],
		[for e in in.default {"[registry]\ndefault = \"\(e.name)\"\n\n[source.crates-io]\nreplace-with = \"\(e.name)\"\n"}],
	]), "\n")
}

// pip, uv and Go read variables, not a file.
#pipEnv: {
	in: #RegistryIn
	out: {
		if len(in.default) > 0 {PIP_INDEX_URL: in.default[0].url}
		if len(in.others) > 0 {PIP_EXTRA_INDEX_URL: strings.Join([for e in in.others {e.url}], " ")}
	}
}

#uvEnv: {
	in: #RegistryIn
	out: {
		if len(in.default) > 0 {UV_DEFAULT_INDEX: in.default[0].url}
		if len(in.others) > 0 {UV_INDEX: strings.Join([for e in in.others {e.url}], " ")}
	}
}

// "," : the next proxy only after a 404 or a 410.
#goEnv: {
	in: #RegistryIn
	out: GOPROXY: strings.Join(list.Concat([[for e in in.default {e.url}], [for e in in.others {e.url}], [if len(in.default) == 0 {"https://proxy.golang.org,direct"}]]), ",")
}
