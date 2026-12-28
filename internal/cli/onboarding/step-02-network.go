package onboarding

import "fmt"

var networkStep = onboardStep{
	key: "network", ask: "Which servers can the sandbox reach? In both cases, it does not reach your computer. A server of your local network stays closed until you open it by its name.",
	options: []string{
		"closed: only the services of the agents, your Git host and the package registries of your languages. The safest one. You add a host when something is missing, and the sandbox is made again",
		"open: every server of the Internet. " + openRisk + " Much simpler: packages, documentation and clones work with no host to add",
	},
	set: setNetwork,
}

// openRisk is what an open network gives up. The user sees it before the choice,
// and again with the complete file.
const openRisk = "⚠️ HIGH RISK: a hostile text that the agent reads (a web page, an issue, a dependency) can make it send your code, and all that is in the sandbox (the sign-in of the agent too), to any server. The network filter does not stop it. Only for public code, with no private data."

func setNetwork(o *onboarding, v string) error {
	o.Open = v == "open"
	if v != "open" && v != "closed" {
		return fmt.Errorf("use closed or open")
	}

	return nil
}
