package onboarding

var buildHostsStep = onboardStep{
	key: "build-hosts", when: func(o *onboarding) bool { return hasOthers(o) && len(o.Tools) > 0 },
	ask:     "To install it, the build of the image must download from these hosts. Do you accept them? The agent in the sandbox cannot reach them.",
	find:    "Find the hosts from which mise downloads these tools: the page of the tool on https://mise.jdx.dev. For pipx:, pypi.org and files.pythonhosted.org. For npm:, registry.npmjs.org. github.com, release-assets.githubusercontent.com and nodejs.org are open already.",
	options: []string{"<host>,<host>: the hosts that you found. Say what each one is for", "none: no other host. The installation can fail"},
	hint:    "other hosts, with commas",
	set:     func(o *onboarding, v string) error { return setHosts(&o.BuildHosts, v) },
}
