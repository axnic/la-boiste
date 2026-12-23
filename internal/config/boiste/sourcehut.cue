package boiste

// SourceHut: git over HTTPS, and git over SSH.
// https://man.sr.ht/git.sr.ht/
sourcehut: {
	outbounds: {"git.sr.ht:443": true, "git.sr.ht:22": true}
	knownHosts: "git.sr.ht": "auto"
}
