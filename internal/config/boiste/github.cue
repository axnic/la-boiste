package boiste

// GitHub: git over HTTPS, the API, and git over SSH.
github: {
	outbounds: ["github.com:443", "api.github.com:443", "github.com:22"]
	knownHosts: {"github.com": "auto"}
}
