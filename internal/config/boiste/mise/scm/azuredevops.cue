package scm

import "la-boiste.dev/boiste/mise/hosts"

// Azure DevOps Services: git over HTTPS, and git over SSH. No knownHosts: the
// keys come from a scan of its SSH server (trust on first use).
// https://learn.microsoft.com/en-us/azure/devops/organizations/security/allow-list-ip-url
// "#use" opens the HTTPS hosts only. Git over SSH needs "#ssh: true": a rule on
// port 22 turns the strict mode of the network filter off for the whole machine.
azuredevops: {
	outbounds:    hosts.scm.azuredevops.https
	sshOutbounds: hosts.scm.azuredevops.ssh
	// true: git over SSH.
	#ssh: *false | bool

	#use: {
		allowOutbound: {for h, _ in outbounds {(h): *true | bool | null}, ...}
		if #ssh {
			allowOutbound: {for h, _ in sshOutbounds {(h): *true | bool | null}, ...}
		}
		...
	}
}
