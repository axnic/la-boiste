package onboarding

import (
	"fmt"
	"strings"
)

// hostsStep asks which hosts the products that the library does not have reach.
func hostsStep(o *setup) step {
	names := strings.Join(toInstall(o), ", ")

	return step{
		key: "hosts", when: func(o *setup) bool { return hasOthers(o) && !o.Open },
		ask:     "To work, " + names + " must reach these hosts from the sandbox. Do you accept them? The agent in the sandbox can also send data to them.",
		find:    "Find the hosts of " + names + " in the documentation. For a language, find its package registry. For an agent, find its API and its sign-in. Propose as few hosts as possible. Do not use a wildcard if you can avoid it.",
		options: []string{"<host>,<host>: the hosts that you found. Say what each one is for", "none: no other host. A language cannot download libraries, and an agent does not work"},
		hint:    "other hosts, with commas",
		set:     func(o *setup, v string) error { return setHosts(&o.Hosts, v) },
	}
}

// setHosts reads the hosts of a list, on port 443 only.
func setHosts(to *[]string, v string) error {
	*to = nil

	if v == noAnswer {
		return nil
	}

	for _, h := range values(v) {
		h = strings.TrimSuffix(h, ":443")
		if !hostName.MatchString(h) {
			return fmt.Errorf("use names of hosts with commas between them, or none. The port is 443")
		}

		*to = appendOnce(*to, h)
	}

	return nil
}
