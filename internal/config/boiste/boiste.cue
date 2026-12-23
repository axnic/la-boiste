// Helpers for Boistefile.cue files. Plain CUE: no network, no access to the Host.
//
// Five packages, one import each:
//
//	import "la-boiste.dev/boiste"         // this one: #OnPort, #OnPorts, #Registry
//	import "la-boiste.dev/boiste/mise"    // the managed image: #Sandbox
//	import "la-boiste.dev/boiste/agentic" // harnesses: claude, codex, gemini, ...
//	import "la-boiste.dev/boiste/scm"     // Git forges: github, gitlab, ...
//	import "la-boiste.dev/boiste/lang"    // programming languages: node, python, ...
//
// A product is a field with its name. A product can hold:
//
//   - parameters, as definitions: "#state" (and "#config") for a harness,
//     "#version" or "#registry" for a language, "#ssh" for a forge,
//     "#install: false" for an image that is not managed.
//   - outbounds: the "host:443" rules of the product, as data.
//   - #use: the result, to unify into "sandbox". It holds no parameter: select
//     it from the product with its parameters, "(agentic.claude & {#state: v}).#use".
//     It opens the hosts of the product (a rule set to false closes one), keeps
//     the state of a harness in volumes, and adds to "#mise" (the inputs of
//     "mise.#Sandbox"): the harness, the tools, the build hosts.
//
//	sandbox: mise.#Sandbox &
//		(agentic.claude & {#state: volumes.claude}).#use &
//		scm.github.#use &
//	{
//		#mise: shell: "zsh"
//		allowOutbound: "claude.ai:443": false // closes one rule
//	}
//
// This package holds the functions of every package ("#OnPort", "#OnPorts").
//
// The hosts and the paths come from the documentation of each product. A forge
// opens HTTPS only. Git over SSH (port 22 and the host key) is "#ssh: true": a
// rule on port 22 turns the strict mode off. A forge without knownHosts
// (azuredevops) gets its keys from a scan of its SSH server (trust on first use).
package boiste

// --- Functions ---------------------------------------------------------------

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

// A package registry of your own, for the "#registry" parameter of the
// functions of the "lang" package. "url" is what the tool reads, "host" is the
// domain of that URL: the function opens "<host>:443" in "allowOutbound".
// "token" is a source on the Host (same forms as "from" of a secret): the
// function makes a secret of it, sent to "host" only, so the real token stays
// on the Host. Only the products that read a bearer token from a variable
// accept it.
#Registry: {
	url!:  string
	host!: string
	token?: {env!: string} | {command!: string} | {file!: string}
}
