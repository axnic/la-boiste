package boiste

// SourceHut: git over HTTPS, and git over SSH.
// https://man.sr.ht/git.sr.ht/
sourcehut: {
	outbounds: ["git.sr.ht:443", "git.sr.ht:22"]
	knownHosts: {"git.sr.ht": "auto"}
}
