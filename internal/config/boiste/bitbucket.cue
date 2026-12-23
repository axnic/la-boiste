package boiste

// Bitbucket Cloud: git over HTTPS, the API, and git over SSH.
// https://support.atlassian.com/bitbucket-cloud/docs/what-are-the-bitbucket-cloud-ip-addresses-i-should-use-to-configure-my-corporate-firewall/
bitbucket: {
	outbounds: {"bitbucket.org:443": true, "api.bitbucket.org:443": true, "bitbucket.org:22": true}
	knownHosts: "bitbucket.org": "auto"
}
