package diagnostic

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
	"la-boiste/internal/grammar"
)

// Inputs is what the semantic checks read besides the spec.
type Inputs struct {
	// Dir is the folder of the configuration file: a path below it is shown
	// relative to it.
	Dir string
	// Host gives the files, the variables and the programs of the Host.
	Host Host
	// Pending is the commands of the spec that the user has not approved yet.
	Pending []string
	// Lock is Boistefile.lock, or nil when it cannot be read.
	Lock *lockfile.Lock
}

// Semantic checks what the schema cannot see in a valid configuration: the
// files it names on the Host, the variables it reads, the commands that wait
// for an approval and the host keys to resolve. It returns one check for each
// subject, in the order of the report.
func Semantic(spec *config.Spec, in Inputs) []Check {
	return []Check{
		{Name: "Configuration", Status: Passed, Detail: "parsed, valid against the schema"},
		volumes(spec, in),
		network(spec),
		secrets(spec, in),
		commands(spec, in.Pending),
		images(spec, in),
		mcpServers(spec),
		hostKeys(spec, in.Lock),
	}
}

// missing returns the problem of a path of the configuration that does not
// exist on the Host, or false when it exists. what is "file" or "folder".
func (in Inputs) missing(path []string, line, what, configPath string) (Problem, bool) {
	hostPath := expand(configPath)
	if in.Host.Exists(hostPath) {
		return Problem{}, false
	}

	return Problem{Path: path, Line: line, Message: "the " + what + " does not exist", HostPath: hostPath}, true
}

// relative shows a path relative to the folder of the configuration when it
// is below it.
func (in Inputs) relative(path string) string {
	if r, err := filepath.Rel(in.Dir, path); err == nil && !strings.HasPrefix(r, "..") {
		return r
	}

	return path
}

func volumes(spec *config.Spec, in Inputs) Check {
	c := Check{Name: "Volumes", Status: Passed}
	mounted := map[string]bool{}

	for m := range spec.Machines() {
		for _, target := range slices.Sorted(maps.Keys(m.Workload.Mounts)) {
			mount := m.Workload.Mounts[target]
			if mount.Kind != "file" {
				mounted[mount.Name] = true

				continue
			}

			line := fmt.Sprintf("%q = host file %s", target, in.relative(mount.Path))
			if p, ok := in.missing([]string{m.Label(), "mounts"}, line, "file", mount.Path); ok {
				c.Problems = append(c.Problems, p)
			} else if _, err := config.HostFile(mount.Path); errors.Is(err, config.ErrHostDir) {
				c.Problems = append(c.Problems, Problem{Path: []string{m.Label(), "mounts"}, Line: line, Message: err.Error()})
			}
		}
	}

	c.Detail = fmt.Sprintf("%d declared, %d mounted", len(spec.Volumes), len(mounted))

	return c
}

func network(spec *config.Spec) Check {
	rules, local, dead := 0, 0, 0

	var warnings []string

	warned := map[string]bool{}

	byName := false // a name can have a private address

	// Each rule is counted as local and warned once, for all the machines.
	for m := range spec.Machines() {
		rules += len(m.Allow) + len(m.Workload.DenyOutbound) + len(m.Workload.Profiles)

		for _, r := range m.Allow {
			if warned[r] || !config.OpensLocalNetwork(r) {
				continue
			}

			warned[r] = true
			local++

			warnings = append(warnings, fmt.Sprintf("%q: opens the local network. A name with a private address resolves only with allowPrivateDomains: true. An address opens every name behind it (%s)", r, docURL("sandbox/network-reference.md#private-domains")))
		}

		for _, g := range m.Workload.Profiles {
			if warned["profile "+g] {
				continue
			}

			warned["profile "+g] = true

			if g == "private" {
				local++

				warnings = append(warnings, fmt.Sprintf("profile private: opens the local network, and the behavior of such a rule is not known (%s)", docURL("security-model.md#known-limits")))
			} else {
				warnings = append(warnings, fmt.Sprintf("profile public: opens every public address and name, so the agent can send data to any server (%s)", docURL("security-model.md#known-limits")))
			}
		}

		if m.Workload.AllowPrivateDomains {
			byName = true

			warnings = append(warnings, fmt.Sprintf("%s: allowPrivateDomains is true, so each declared name can be a server of the local network. The other names of the local network stay closed (%s)", m.Label(), docURL("sandbox/network-reference.md#private-domains")))
		}

		w, n := strictWarning(m)
		warnings, dead = append(warnings, w...), dead+n
	}

	return Check{Name: "Network", Status: Passed, Detail: networkDetail(rules, local, byName), Warnings: warnings, DeadRules: dead}
}

// strictWarning tells what the strict mode of msb does to a machine: the rules
// that need it off, and whether it is off (auto) or on (the file says so). It
// also returns the number of rules that do not work: those rules when it is on.
func strictWarning(m config.Machine) ([]string, int) {
	var need []string

	for _, r := range m.Allow {
		if config.NeedsRelaxed(r) && !slices.Contains(need, r) {
			need = append(need, r)
		}
	}

	if len(need) == 0 {
		return nil, 0
	}

	list, doc := strings.Join(need, ", "), docURL("sandbox/network-reference.md#strict-mode")

	if s := m.Workload.Strict; s != nil && *s {
		return []string{fmt.Sprintf("%s: strict is true, so these rules do not work: %s (a domain with a port other than 443, or UDP, needs strict off) (%s)", m.Label(), list, doc)}, len(need)
	}

	return []string{fmt.Sprintf("%s: strict is off, because of these rules: %s. A domain rule then applies to the addresses of the domain, and a name that shares an address with it passes too, on ports other than 80 and 443. HTTP and HTTPS still check the name. This is the expected way for SSH or a database (%s)", m.Label(), list, doc)}, 0
}

// networkDetail counts the rules and the rules that open the local network.
func networkDetail(rules, local int, byName bool) string {
	noun := "rules"
	if rules == 1 {
		noun = "rule"
	}

	switch {
	case byName:
		return fmt.Sprintf("%d %s, the local network is open by name", rules, noun)
	case local == 0:
		return fmt.Sprintf("%d %s, none opens the local network", rules, noun)
	case local == 1:
		return fmt.Sprintf("%d %s, 1 opens the local network", rules, noun)
	}

	return fmt.Sprintf("%d %s, %d open the local network", rules, noun, local)
}

// secrets checks the sources of the values, the secrets and the registry
// passwords: a file must exist, a variable should be set, and a secret should
// reach the servers it is sent to.
func secrets(spec *config.Spec, in Inputs) Check {
	c := Check{Name: "Secrets", Status: Passed}
	files, variables, cmds, missingFiles := 0, 0, 0, 0

	for h := range spec.Sources() {
		var path []string

		var label string

		switch h.Field {
		case config.FieldEnv:
			path, label = []string{h.Owner, "env"}, fmt.Sprintf("%q = { from", h.Key)
		case config.FieldSecrets:
			path, label = []string{h.Owner, "secrets"}, fmt.Sprintf("%q = { from", h.Key)
		case config.FieldPassword:
			path, label = []string{h.Owner}, fmt.Sprintf("%q = { password_from", h.Key)
		default:
			continue // the build secrets and the git sign: images checks their files
		}

		switch from := h.From; {
		case from.File != "":
			files++

			line := fmt.Sprintf("%s = file %q", label, from.File)
			if p, ok := in.missing(path, line, "file", from.File); ok {
				c.Problems = append(c.Problems, p)
				missingFiles++
			}
		case from.Command != "":
			cmds++ // the Commands check shows the commands that wait for an approval
		case from.Env != "":
			variables++

			if _, ok := in.Host.LookupEnv(from.Env); !ok {
				c.Warnings = append(c.Warnings, fmt.Sprintf("the variable %s is not set (%s)", from.Env, h))
			}
		}
	}

	for m := range spec.Machines() {
		for _, n := range slices.Sorted(maps.Keys(m.Workload.Secrets)) {
			for _, host := range m.Workload.Secrets[n].SendTo {
				if !opensHTTPS(m.Allow, m.Workload.DenyOutbound, m.Workload.Profiles, host) {
					c.Warnings = append(c.Warnings, fmt.Sprintf("%s secret %s is sent to %s, but no rule opens HTTPS (port 443, tcp) to it", m.Label(), n, host))
				}
			}
		}
	}

	c.Detail = secretsDetail(files, missingFiles, variables, cmds)

	return c
}

// secretsDetail counts the sources by kind, as "3 sources: 2 files exist,
// 1 command". "exist" is said only when no file is missing.
func secretsDetail(files, missingFiles, variables, cmds int) string {
	total := files + variables + cmds
	if total == 0 {
		return "none"
	}

	var parts []string

	if files > 0 {
		part := plural(files, "file", "files")
		switch {
		case missingFiles > 0:
		case files == 1:
			part += " exists"
		default:
			part += " exist"
		}

		parts = append(parts, part)
	}

	if variables > 0 {
		parts = append(parts, plural(variables, "variable", "variables"))
	}

	if cmds > 0 {
		parts = append(parts, plural(cmds, "command", "commands"))
	}

	return plural(total, "source", "sources") + ": " + strings.Join(parts, ", ")
}

// plural is "1 one" or "n many".
func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}

	return fmt.Sprintf("%d %s", n, many)
}

// opensHTTPS reports whether the rules let host be reached on port 443/tcp: an
// allow rule or the public profile opens it, and a deny rule closes it.
func opensHTTPS(allow, deny, profiles []string, host string) bool {
	if matchesHTTPS(deny, host) {
		return false
	}

	return matchesHTTPS(allow, host) || config.IsPublic(profiles)
}

// matchesHTTPS reports whether a rule of the list applies to host on 443/tcp.
func matchesHTTPS(rules []string, host string) bool {
	for _, r := range rules {
		if strings.HasSuffix(r, "/udp") {
			continue
		}

		target, port, hasPort := strings.Cut(r, ":")
		if hasPort && port != "443" {
			continue
		}

		if target == host || strings.HasPrefix(target, "*.") && strings.HasSuffix(host, target[1:]) {
			return true
		}
	}

	return false
}

// commands lists the commands that wait for the approval of the user.
func commands(spec *config.Spec, pending []string) Check {
	cmds := spec.Commands()
	switch {
	case len(cmds) == 0:
		return Check{Name: "Commands", Status: Passed, Detail: "none"}
	case len(pending) > 0:
		return Check{
			Name:     "Commands",
			Status:   Warning,
			Detail:   fmt.Sprintf("%d will ask for your approval at the first start", len(pending)),
			Warnings: pending,
		}
	}

	return Check{Name: "Commands", Status: Passed, Detail: fmt.Sprintf("%d, run on the Host once approved", len(cmds))}
}

// images checks the files that the images of the machines read on the Host.
func images(spec *config.Spec, in Inputs) Check {
	c := Check{Name: "Image", Status: Passed}

	var kinds []string

	check := func(path []string, line, what, configPath string) {
		if p, ok := in.missing(path, line, what, configPath); ok {
			c.Problems = append(c.Problems, p)
		}
	}

	for m := range spec.Machines() {
		label, image := m.Label(), m.Image
		switch {
		case image.Ref != "":
			kinds = append(kinds, label+": reference")
		case image.Dockerfile != nil:
			kinds = append(kinds, label+": Dockerfile")
			path := []string{label, "image", "dockerfile"}
			// The context is checked only when the Dockerfile exists: one
			// error at a time for the same image.
			d := image.Dockerfile
			switch {
			case d.Path != "" && !in.Host.Exists(expand(d.Path)):
				check(path, fmt.Sprintf("path = %q", in.relative(d.Path)), "file", d.Path)
			case d.Context != "":
				check(path, fmt.Sprintf("context = %q", in.relative(d.Context)), "folder", d.Context)
			}
		}

		if image.Build != nil {
			for _, n := range slices.Sorted(maps.Keys(image.Build.Secrets)) {
				if f := image.Build.Secrets[n].From; f.File != "" {
					check([]string{label, "image", "build secrets"}, fmt.Sprintf("%q = file %q", n, f.File), "file", f.File)
				}
			}
		}
	}

	for h := range spec.Sources() {
		if h.From.File == "" {
			continue
		}

		switch h.Field {
		case config.FieldSSHAgent:
			check([]string{h.Owner, "sshAgent", "key"}, fmt.Sprintf("from = file %q", h.From.File), "file", h.From.File)
		case config.FieldFiles:
			check([]string{h.Owner, "files"}, fmt.Sprintf("%q = file %q", h.Key, h.From.File), "file", h.From.File)
		}
	}

	c.Detail = strings.Join(kinds, ", ")

	return c
}

func mcpServers(spec *config.Spec) Check {
	detail := "none"
	if n := len(spec.Toolset.MCP.Servers); n > 0 {
		detail = fmt.Sprintf("%d declared", n)
	}

	c := Check{Name: "MCP servers", Status: Passed, Detail: detail}

	for _, n := range spec.HostServers() {
		if w := config.SandboxWarning(n, spec.Toolset.MCP.Servers[n].Command); w != "" {
			c.Status = Warning
			c.Warnings = append(c.Warnings, w)
		}
	}

	return c
}

// hostKeys counts the "auto" host keys and the ones that the lock does not
// hold yet.
func hostKeys(spec *config.Spec, lock *lockfile.Lock) Check {
	skipped := Check{Name: "Host keys", Status: Skipped, Detail: `no "auto" host key`}
	if lock == nil {
		return skipped
	}

	auto, unresolved := 0, 0

	for domain, key := range spec.KnownHosts() {
		if key != "auto" {
			continue
		}

		auto++

		if len(lock.KnownHosts[domain]) == 0 {
			unresolved++
		}
	}

	switch {
	case unresolved > 0:
		return Check{Name: "Host keys", Status: Warning, Detail: grammar.Count(unresolved, `"auto" host key`) + " not resolved: la-boiste lock"}
	case auto > 0:
		return Check{Name: "Host keys", Status: Passed, Detail: grammar.Count(auto, `"auto" host key`) + " recorded in Boistefile.lock"}
	}

	return skipped
}
