package onboarding

// accessStep asks how git signs in to the Git host. SourceHut has no HTTPS
// choice: a push needs SSH there.
func accessStep(o *onboarding) onboardStep {
	s := onboardStep{
		key: "git-access", ask: "How does git in the sandbox reach your repositories? A private repository, or a push, needs a sign-in.",
		options: []string{"public: public repositories only, and no push. No sign-in"},
		when:    func(o *onboarding) bool { return o.HasForge() },
		set:     setAccess,
	}

	if o.AnyTakesToken() {
		s.options = append(s.options, "https: private repositories and pushes. The file sets a git helper that signs in with a token. At the end, you get the command or the page that makes this token, with the smallest rights. It stays on your computer: the agent can use it, but cannot read it")
	}

	s.options = append(s.options, "ssh: private repositories and pushes, with an SSH key made for this sandbox. At the end, you make the key and register it. The private key stays in the SSH agent of your computer, which must run at each start. It opens port 22 to your Git host: there, the network filter checks the address of the server and not its name")

	return s
}

func setAccess(o *onboarding, v string) error {
	allowed := []string{"public", "https", "ssh"}
	if o.HasForge() && !o.AnyTakesToken() {
		allowed = []string{"public", "ssh"}
	}

	o.Token, o.SSH = v == "https", v == "ssh"

	return oneOf(new(string), v, allowed)
}
