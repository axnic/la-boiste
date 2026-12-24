package scm

import "la-boiste.dev/boiste/mise/hosts"

// GitHub: git over HTTPS and the API. "#use" opens "github.com:443" and
// "api.github.com:443". Git over SSH needs "#ssh: true": it adds the rule
// "github.com:22" and the host key. A rule on port 22 for a domain turns the
// strict mode of the network filter off for the whole machine
// (docs/sandbox/network-reference.md#strict-mode).
github: {
	// The hosts of HTTPS, and the host of SSH.
	outbounds:    hosts.scm.github.https
	sshOutbounds: hosts.scm.github.ssh
	// The host key, for git over SSH: the CLI reads it once.
	knownHosts: "github.com": "auto"

	// true: git over SSH.
	#ssh:  *false | bool
	_keys: knownHosts

	// The result to unify into "sandbox".
	#use: {
		allowOutbound: {for h, _ in outbounds {(h): *true | bool | null}, ...}
		if #ssh {
			allowOutbound: {for h, _ in sshOutbounds {(h): *true | bool | null}, ...}
			knownHosts:    {_keys, ...}
		}
		...
	}
}
