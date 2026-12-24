package scm

import "la-boiste.dev/boiste/mise/hosts"

// Codeberg: git over HTTPS, the API, and git over SSH.
// https://docs.codeberg.org/security/ssh-fingerprint/
// "#use" opens the HTTPS hosts only. Git over SSH needs "#ssh: true": a rule on
// port 22 turns the strict mode of the network filter off for the whole machine.
codeberg: {
	outbounds:    hosts.scm.codeberg.https
	sshOutbounds: hosts.scm.codeberg.ssh
	// The host key, for git over SSH: the CLI reads it once.
	knownHosts: "codeberg.org": "auto"

	// true: git over SSH.
	#ssh:  *false | bool
	_keys: knownHosts

	#use: {
		allowOutbound: {for h, _ in outbounds {(h): *true | bool | null}, ...}
		if #ssh {
			allowOutbound: {for h, _ in sshOutbounds {(h): *true | bool | null}, ...}
			knownHosts:    {_keys, ...}
		}
		...
	}
}
