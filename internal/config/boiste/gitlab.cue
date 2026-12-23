package boiste

// GitLab.com: git over HTTPS, the API, and git over SSH.
// https://docs.gitlab.com/user/gitlab_com/
gitlab: {
	outbounds: {"gitlab.com:443": true, "gitlab.com:22": true}
	knownHosts: "gitlab.com": "auto"
}
