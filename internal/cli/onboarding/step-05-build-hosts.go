package onboarding

var buildHostsStep = step{
	key: "build-hosts", when: func(o *setup) bool { return hasOthers(o) && len(o.Tools) > 0 },
	ask:     "To install it, the build of the image must download from these hosts. Do you accept them? The agent in the sandbox cannot reach them.",
	find:    "Find the hosts from which mise downloads these tools. See the page of each tool on https://mise.jdx.dev. For pipx:, use pypi.org and files.pythonhosted.org. For npm:, use registry.npmjs.org. The build already reaches github.com, release-assets.githubusercontent.com and nodejs.org.",
	options: []string{"<host>,<host>: the hosts that you found. Say what each one is for", "none: no other host. The installation can fail"},
	hint:    "other hosts, with commas",
	set:     func(o *setup, v string) error { return setHosts(&o.BuildHosts, v) },
}
