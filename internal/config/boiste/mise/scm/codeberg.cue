package scm

// Codeberg: git over HTTPS, the API, and git over SSH.
// https://docs.codeberg.org/security/ssh-fingerprint/
// "#use" opens the HTTPS hosts only. Git over SSH needs "#ssh: true": a rule on
// port 22 turns the strict mode of the network filter off for the whole machine.
codeberg: {
	outbounds:    {"codeberg.org:443": true}
	sshOutbounds: {"codeberg.org:22": true}
	// The host key, for git over SSH: the CLI reads it once.
	knownHosts: "codeberg.org": "auto"

	// true: git over SSH.
	#ssh:  *false | bool
	_keys: knownHosts

	#use: {
		// With "@public" in the rules of the sandbox, these hosts are open already.
		allowOutbound: {
			let public = [if allowOutbound["@public"] != _|_ {allowOutbound["@public"]}, false][0]
			if public != true {for h, _ in outbounds {(h): *true | bool | null}}
			...
		}
		if #ssh {
			allowOutbound: {for h, _ in sshOutbounds {(h): *true | bool | null}, ...}
			knownHosts:    {_keys, ...}
		}
		...
	}
}
