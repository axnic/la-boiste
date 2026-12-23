// Helpers for Boistefile.cue files. Plain CUE: no network, no access to the Host.
//
// Five packages, one import each:
//
//	import "la-boiste.dev/boiste"         // this one: #OnPort, #OnPorts, #Registry
//	import "la-boiste.dev/boiste/mise"    // the managed image: #Image
//	import "la-boiste.dev/boiste/agentic" // harnesses: claude, codex, gemini, ...
//	import "la-boiste.dev/boiste/scm"     // Git forges: github, gitlab, ...
//	import "la-boiste.dev/boiste/lang"    // programming languages: node, python, ...
//
// A product is a field with its name. A product can hold:
//
//   - outbounds: the "host:port" rules of the product, for "allowOutbound".
//   - knownHosts: the host keys that the CLI can read from a source of a forge,
//     for "knownHosts" of the sandbox.
//   - #use: a function that configures a harness in the sandbox. It adds the
//     harness to "#mise" (the inputs of the "mise" image) and keeps its state in
//     volumes. Give the volumes in "#state" (and "#config"), and embed "out" in
//     "sandbox". With an image that is not "mise", set "#install: false".
//
//	sandbox: {
//		(agentic.claude.#use & {#state: volumes.claude}).out
//		(mise.#Image & #mise).out
//		knownHosts:    scm.github.knownHosts
//		allowOutbound: agentic.claude.outbounds & scm.github.outbounds
//	}
//
// This package holds the functions of every package ("#OnPort", "#OnPorts").
//
// The hosts and the paths come from the documentation of each product. For a
// forge, port 22 is for git over SSH: the egress filter works on HTTP and TLS,
// so it can block SSH. A forge without knownHosts (azuredevops) gets its keys
// from a scan of its SSH server (trust on first use).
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
