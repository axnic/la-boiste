package scm

// Azure DevOps Services: git over HTTPS, and git over SSH. No knownHosts: the
// keys come from a scan of its SSH server (trust on first use).
// https://learn.microsoft.com/en-us/azure/devops/organizations/security/allow-list-ip-url
// "#use" opens the HTTPS hosts only. Git over SSH needs "#ssh: true": a rule on
// port 22 turns the strict mode of the network filter off for the whole machine.
azuredevops: {
	outbounds:    {"dev.azure.com:443": true}
	sshOutbounds: {"ssh.dev.azure.com:22": true}
	// true: git over SSH.
	#ssh: *false | bool

	#use: {
		// With "@public" in the rules of the sandbox, these hosts are open already.
		allowOutbound: {
			let public = [if allowOutbound["@public"] != _|_ {allowOutbound["@public"]}, false][0]
			if public != true {for h, _ in outbounds {(h): *true | bool | null}}
			...
		}
		if #ssh {
			allowOutbound: {for h, _ in sshOutbounds {(h): *true | bool | null}, ...}
		}
		...
	}
}
