package boiste

// GitLab.com: git over HTTPS, the API, and git over SSH.
// https://docs.gitlab.com/user/gitlab_com/
gitlab: {
	outbounds: ["gitlab.com:443", "gitlab.com:22"]
	knownHosts: {"gitlab.com": "auto"}
}
