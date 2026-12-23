package boiste

// GitHub: git over HTTPS and the API. No port 22: SSH to github.com:22 did not
// work in the one test (docs/verification.md). knownHosts stays for a
// Boistefile that adds "github.com:22" itself.
github: {
	outbounds: ["github.com:443", "api.github.com:443"]
	knownHosts: {"github.com": "auto"}
}
