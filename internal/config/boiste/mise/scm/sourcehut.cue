package scm

// SourceHut: git over HTTPS, and git over SSH.
// https://man.sr.ht/git.sr.ht/
// "#use" opens the HTTPS hosts only. Git over SSH needs "#ssh: true": a rule on
// port 22 turns the strict mode of the network filter off for the whole machine.
sourcehut: {
	outbounds:    {"git.sr.ht:443": true}
	sshOutbounds: {"git.sr.ht:22": true}
	// The host key, for git over SSH: the CLI reads it once.
	knownHosts: "git.sr.ht": "auto"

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
