package boiste

// Bitbucket Cloud: git over HTTPS, the API, and git over SSH.
// https://support.atlassian.com/bitbucket-cloud/docs/what-are-the-bitbucket-cloud-ip-addresses-i-should-use-to-configure-my-corporate-firewall/
bitbucket: {
	outbounds: ["bitbucket.org:443", "api.bitbucket.org:443", "bitbucket.org:22"]
	knownHosts: {"bitbucket.org": "auto"}
}
