package scm

import "la-boiste.dev/boiste/mise/hosts"

// GitLab.com: git over HTTPS, the API, and git over SSH.
// https://docs.gitlab.com/user/gitlab_com/
// "#use" opens the HTTPS hosts only. Git over SSH needs "#ssh: true": a rule on
// port 22 turns the strict mode of the network filter off for the whole machine.
gitlab: {
	outbounds:    hosts.scm.gitlab.https
	sshOutbounds: hosts.scm.gitlab.ssh
	// The host key, for git over SSH: the CLI reads it once.
	knownHosts: "gitlab.com": "auto"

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
