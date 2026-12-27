// Helpers for Boistefile.cue files. Plain CUE: no network, no access to the Host.
//
// Five packages, one import each:
//
//	import "la-boiste.dev/boiste"         // this one: #OnPort, #OnPorts, #IsPublic, #Registries
//	import "la-boiste.dev/boiste/mise"    // the managed image: #Sandbox
//	import "la-boiste.dev/boiste/mise/agentic" // harnesses: claude, codex, gemini, ...
//	import "la-boiste.dev/boiste/mise/scm"     // Git forges: github, gitlab, ...
//	import "la-boiste.dev/boiste/mise/lang"    // programming languages: node, python, ...
//
// A product is a field with its name. A product can hold:
//
//   - parameters, as definitions: "#state" (and "#config") for a harness,
//     "#version" or "#registries" for a language, "#ssh" for a forge,
//     "#install: false" for an image that is not managed.
//   - outbounds: the "host:443" rules of the product, as data.
//   - #use: the result, to unify into "sandbox". It holds no parameter: select
//     it from the product with its parameters, "(agentic.claude & {#state: v}).#use".
//     It opens the hosts of the product (a rule set to null removes one, false denies it), keeps
//     the state of a harness in volumes, and adds to "#mise" (the inputs of
//     "mise.#Sandbox"): the harness, the tools, the build hosts.
//
//	sandbox: mise.#Sandbox &
//		(agentic.claude & {#state: volumes.claude}).#use &
//		scm.github.#use &
//	{
//		#mise: shell: "zsh"
//		allowOutbound: "claude.ai:443": null // removes one rule
//	}
//
// This package holds the functions of every package ("#OnPort", "#OnPorts",
// "#IsPublic").
//
// The hosts and the paths come from the documentation of each product. A forge
// opens HTTPS only. Git over SSH (port 22 and the host key) is "#ssh: true": a
// rule on port 22 turns the strict mode off. A forge without knownHosts
// (azuredevops) gets its keys from a scan of its SSH server (trust on first use).
package boiste

// --- Functions ---------------------------------------------------------------

// Reports whether the profile "@public" is on in a set of outbound rules: true
// only when its value is true (not false, null or absent).
//
//	(boiste.#IsPublic & {#rules: allowOutbound}).out
#IsPublic: {
	#rules: _
	out:    *(#rules["@public"] & true) | false
}

// Restricts each host to one port.
//
//	(boiste.#OnPort & {#port: 443, #hosts: ["github.com", "api.github.com"]}).out
#OnPort: {
	#port:  int & >0 & <65536
	#hosts: [...string]
	out:    {for h in #hosts {"\(h):\(#port)": true}}
}

// Opens each port of the list on each host.
//
//	(boiste.#OnPorts & {#ports: [22, 443], #hosts: ["git.example.com"]}).out
//	// {"git.example.com:22": true, "git.example.com:443": true}
#OnPorts: {
	#ports: [int & >0 & <65536, ...int & >0 & <65536]
	#hosts: [...string]
	out:    {for h in #hosts for p in #ports {"\(h):\(p)": true}}
}

// The package registries of your own, for the "#registries" parameter of the
// functions of the "lang" package: a map by name. The name is safe: it goes
// into files and into variable names. An entry:
//
//   - "url": what the tool reads (https, no credential in it, no special
//     character: it goes into files).
//   - "host": the domain of that URL. The function opens "<host>:443" in
//     "allowOutbound".
//   - "default": true for the registry that replaces the public one. At most
//     one. With one, the public hosts of the product are closed.
//   - "scope": "@name", for the registries of npm, pnpm, Yarn and Bun: the
//     packages of that scope come from this registry.
//   - "token": a source on the Host (same forms as "from" of a secret). The
//     function makes a secret of it, sent to "host" only, so the real token
//     stays on the Host. A tool that cannot take a token without a secret in a
//     URL refuses it with an error.
#Registries: {[=~"^[a-z][a-z0-9_-]{0,31}$"]: #Registry}

#Registry: {
	url!:    =~"^(sparse\\+)?https://[A-Za-z0-9._~:/?&=%+-]+$"
	host!:   =~"^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$"
	default: *false | bool
	scope?:  =~"^@[a-z0-9][a-z0-9._~-]*$"
	token?:  {env!: string} | {command!: string} | {file!: string}
}
