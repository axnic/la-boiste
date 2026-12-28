package onboarding

import (
	"fmt"
	"strings"
)

// hostsStep asks which hosts the products that the library does not have reach.
func hostsStep(o *onboarding) onboardStep {
	names := strings.Join(toInstall(o), ", ")

	return onboardStep{
		key: "hosts", when: func(o *onboarding) bool { return hasOthers(o) && !o.Open },
		ask:     "To work, " + names + " must reach these hosts from the sandbox. Do you accept them? The agent in the sandbox can also send data to them.",
		find:    "Find in the documentation the hosts of " + names + ": for a language, its package registry; for an agent, its API and its sign-in. Propose the fewest hosts, and no wildcard if you can.",
		options: []string{"<host>,<host>: the hosts that you found. Say what each one is for", "none: no other host. A language cannot download libraries, and an agent does not work"},
		hint:    "other hosts, with commas",
		set:     func(o *onboarding, v string) error { return setHosts(&o.Hosts, v) },
	}
}

// setHosts reads the hosts of a list, on port 443 only.
func setHosts(to *[]string, v string) error {
	*to = nil

	if v == noAnswer {
		return nil
	}

	for h := range strings.SplitSeq(v, ",") {
		h = strings.TrimSuffix(strings.TrimSpace(h), ":443")
		if !hostName.MatchString(h) {
			return fmt.Errorf("use names of hosts with commas between them, or none. The port is 443")
		}

		*to = append(*to, h)
	}

	return nil
}
