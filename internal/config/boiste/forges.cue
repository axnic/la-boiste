package boiste

// Helpers for the main Git forges: the hosts of each forge, and the host keys
// that the CLI can read from a source of the forge. GitHub is in boiste.cue.
// The hosts come from the documentation of each forge. They are not tested in
// a sandbox. Port 22 is for git over SSH: the egress filter works on HTTP and
// TLS, so it can block SSH.

// --- Known destinations ------------------------------------------------------

outbounds: {
	// GitLab.com: git over HTTPS, the API, and git over SSH.
	// https://docs.gitlab.com/user/gitlab_com/
	GitLab: ["gitlab.com:443", "gitlab.com:22"]

	// Bitbucket Cloud: git over HTTPS, the API, and git over SSH.
	// https://support.atlassian.com/bitbucket-cloud/docs/what-are-the-bitbucket-cloud-ip-addresses-i-should-use-to-configure-my-corporate-firewall/
	Bitbucket: ["bitbucket.org:443", "api.bitbucket.org:443", "bitbucket.org:22"]

	// Codeberg: git over HTTPS, the API, and git over SSH.
	// https://docs.codeberg.org/security/ssh-fingerprint/
	Codeberg: ["codeberg.org:443", "codeberg.org:22"]

	// Azure DevOps Services: git over HTTPS, and git over SSH.
	// https://learn.microsoft.com/en-us/azure/devops/organizations/security/allow-list-ip-url
	AzureDevOps: ["dev.azure.com:443", "ssh.dev.azure.com:22"]

	// SourceHut: git over HTTPS, and git over SSH.
	// https://man.sr.ht/git.sr.ht/
	SourceHut: ["git.sr.ht:443", "git.sr.ht:22"]
}

// --- Host keys ---------------------------------------------------------------

// Values for "knownHosts" of a "mise" image. With "auto", the CLI reads the
// keys from a source that the forge gives over HTTPS, and records them in
// Boistefile.lock. Azure DevOps has no helper: its keys come from a scan of
// its SSH server (trust on first use).
//
//	knownHosts: boiste.knownHosts.GitHub & boiste.knownHosts.GitLab
knownHosts: {
	GitHub: {"github.com": "auto"}
	GitLab: {"gitlab.com": "auto"}
	Bitbucket: {"bitbucket.org": "auto"}
	Codeberg: {"codeberg.org": "auto"}
	SourceHut: {"git.sr.ht": "auto"}
}
