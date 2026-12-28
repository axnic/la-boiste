package onboarding

var networkStep = step{
	key: "network", ask: "Which servers can the sandbox reach? In both cases, it cannot reach your computer. A server of your local network stays closed until you open it by its name.",
	options: []string{
		"closed: only the services of the agents, your Git host and the package registries of your languages. This is the safest choice. If something is missing, you add its host. Then la-boiste makes the sandbox again",
		"open: every server of the Internet. " + openRisk + " This is simpler: packages, documentation and clones work, and you add no host",
	},
	set: setNetwork,
}

// openRisk is what an open network gives up. The user sees it before the choice,
// and again with the complete file.
const openRisk = "⚠️ HIGH RISK: the agent can read a hostile text, for example in a web page, an issue or a dependency. This text can make it send your code to any server. It can also send all the data of the sandbox, with its sign-in. The network filter does not stop this. Use it only for public code, with no private data."

func setNetwork(o *setup, v string) error {
	o.Open = v == "open"

	return oneOf(v, "closed", "open")
}
