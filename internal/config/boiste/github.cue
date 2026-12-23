package boiste

// GitHub: git over HTTPS and the API, and git over SSH (port 22). A rule on port
// 22 for a domain turns the strict mode of the network filter off for the whole
// machine (docs/sandbox/network-reference.md#strict-mode). To keep it on, use
// boiste.#OnPort with port 443 and the hosts of this helper.
github: {
	outbounds: {"github.com:443": true, "api.github.com:443": true, "github.com:22": true}
	knownHosts: "github.com": "auto"
}
