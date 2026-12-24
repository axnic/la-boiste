package scm

import "la-boiste.dev/boiste/mise/hosts"

// Bitbucket Cloud: git over HTTPS, the API, and git over SSH.
// https://support.atlassian.com/bitbucket-cloud/docs/what-are-the-bitbucket-cloud-ip-addresses-i-should-use-to-configure-my-corporate-firewall/
// "#use" opens the HTTPS hosts only. Git over SSH needs "#ssh: true": a rule on
// port 22 turns the strict mode of the network filter off for the whole machine.
bitbucket: {
	outbounds:    hosts.scm.bitbucket.https
	sshOutbounds: hosts.scm.bitbucket.ssh
	// The host key, for git over SSH: the CLI reads it once.
	knownHosts: "bitbucket.org": "auto"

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
