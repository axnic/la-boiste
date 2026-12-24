// Helpers for Boistefile.cue files. Plain CUE: no network, no access to the Host.
//
//	import "la-boiste.dev/boiste"
//
// One file for each product. A product is a field with its name: a forge
// (github, gitlab, ...), a harness (claude, codex, ...) or the build of a
// "mise" image (mise). A product can hold:
//
//   - outbounds: the "host:port" rules of the product, for "allowOutbound".
//   - knownHosts: the host keys that the CLI can read from a source of a forge,
//     for "knownHosts" of a "mise" image.
//   - #use: a function that configures a harness in the sandbox. It installs
//     the harness in the "mise" image and keeps its state in volumes. Give the
//     volumes in "#state" (and "#config"), and embed "out" in "sandbox". With
//     an image that is not "mise", set "#install: false".
//
//	sandbox: {
//		(boiste.claude.#use & {#state: volumes.claude}).out
//		image: from: mise: knownHosts: boiste.github.knownHosts
//		allowOutbound: list.Concat([boiste.claude.outbounds, boiste.github.outbounds])
//	}
//
// The hosts and the paths come from the documentation of each product. For a
// forge, port 22 is for git over SSH: SSH to a forge needs a domain rule on port
// 22, which turns strict mode off (see Strict mode in
// docs/sandbox/network-reference.md). A forge without
// knownHosts (azuredevops) gets its keys from a scan of its SSH server (trust
// on first use).
package boiste

// --- Functions ---------------------------------------------------------------

// Restricts each host to one port.
//
//	(boiste.#OnPort & {#port: 443, #hosts: ["github.com", "api.github.com"]}).out
#OnPort: {
	#port:  int & >0 & <65536
	#hosts: [...string]
	out:    [for h in #hosts {"\(h):\(#port)"}]
}

// Opens each port of the list on each host: the hosts in order, and for each
// host the ports in order.
//
//	(boiste.#OnPorts & {#ports: [22, 443], #hosts: ["git.example.com"]}).out
//	// ["git.example.com:22", "git.example.com:443"]
#OnPorts: {
	#ports: [int & >0 & <65536, ...int & >0 & <65536]
	#hosts: [...string]
	out:    [for h in #hosts for p in #ports {"\(h):\(p)"}]
}
