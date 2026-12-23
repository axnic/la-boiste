package boiste

// Codeberg: git over HTTPS, the API, and git over SSH.
// https://docs.codeberg.org/security/ssh-fingerprint/
codeberg: {
	outbounds: {"codeberg.org:443": true, "codeberg.org:22": true}
	knownHosts: "codeberg.org": "auto"
}
