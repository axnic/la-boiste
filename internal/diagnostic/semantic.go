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
	rules, local := 0, 0

	for _, r := range spec.Allow() {
		if config.OpensLocalNetwork(r) {
			local++
		}
	}

	for m := range spec.Machines() {
		rules += len(m.Allow)
	}

	return Check{Name: "Network", Status: Passed, Detail: networkDetail(rules, local)}
}

// networkDetail counts the rules and the rules that open the local network.
func networkDetail(rules, local int) string {
	noun := "rules"
	if rules == 1 {
		noun = "rule"
	}

	switch local {
	case 0:
		return fmt.Sprintf("%d %s, none opens the local network", rules, noun)
	case 1:
		return fmt.Sprintf("%d %s, 1 opens the local network", rules, noun)
	}

	return fmt.Sprintf("%d %s, %d open the local network", rules, noun, local)
}

// secrets checks the sources of the values, the secrets and the registry
// passwords: a file must exist, a variable should be set, and a secret should
// reach the servers it is sent to.
func secrets(spec *config.Spec, in Inputs) Check {
	c := Check{Name: "Secrets", Status: Passed}
	count := 0

	for h := range spec.Sources() {
		var path []string

		var label string

		switch h.Field {
		case config.FieldEnv:
			path, label = []string{h.Owner, "env"}, fmt.Sprintf("%q = { from", h.Key)
		case config.FieldSecrets:
			path, label = []string{h.Owner, "secrets", fmt.Sprintf("%q = {", h.Key)}, "from"
		case config.FieldPassword:
			path, label = []string{h.Owner, fmt.Sprintf("%q = {", h.Key)}, "password_from"
		default:
			continue // the build secrets and the git sign: images checks their files
		}

		count++

		switch from := h.From; {
		case from.File != "":
			line := fmt.Sprintf("%s = file %q", label, from.File)
			if p, ok := in.missing(path, line, "file", from.File); ok {
				c.Problems = append(c.Problems, p)
			}
		case from.Env != "":
			if _, ok := in.Host.LookupEnv(from.Env); !ok {
				c.Warnings = append(c.Warnings, fmt.Sprintf("the variable %s is not set (%s)", from.Env, strings.Join(path, " ")))
			}
		}
	}

	for m := range spec.Machines() {
		for _, n := range slices.Sorted(maps.Keys(m.Workload.Secrets)) {
			for _, host := range m.Workload.Secrets[n].SendTo {
				if !opensHTTPS(m.Allow, host) {
					c.Warnings = append(c.Warnings, fmt.Sprintf("%s secret %s is sent to %s, but no rule opens HTTPS (port 443, tcp) to it", m.Label(), n, host))
				}
			}
		}
	}

	c.Detail = "none"
	if count == 1 {
		c.Detail = "1 source, files exist"
	} else if count > 1 {
		c.Detail = fmt.Sprintf("%d sources, files exist", count)
	}

	return c
}

// opensHTTPS reports whether a rule lets host be reached on port 443/tcp.
func opensHTTPS(rules []string, host string) bool {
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
		default:
			harness := ""
			if image.Mise != nil && len(image.Mise.Harness) > 0 {
				harness = " (" + strings.Join(image.Mise.Harness, ", ") + ")"
			}

			kinds = append(kinds, label+": managed"+harness)
		}

		if image.Build != nil {
			for _, n := range slices.Sorted(maps.Keys(image.Build.Secrets)) {
				if f := image.Build.Secrets[n].From; f.File != "" {
					check([]string{label, "image", "build secrets"}, fmt.Sprintf("%q = file %q", n, f.File), "file", f.File)
				}
			}
		}

		if key := signingKey(image); key != "" {
			check([]string{label, "image", "git"}, fmt.Sprintf("sign = file %q", key), "file", key)
		}
	}

	c.Detail = strings.Join(kinds, ", ")

	return c
}

// signingKey is the file of the key that signs the git commits in a managed
// image, or "".
func signingKey(image config.Image) string {
	m := image.Mise
	if m == nil || m.Git == nil || m.Git.Sign == nil || m.Git.Sign.From == nil {
		return ""
	}

	return m.Git.Sign.From.File
}

func mcpServers(spec *config.Spec) Check {
	detail := "none"
	if n := len(spec.Toolset.MCP.Servers); n > 0 {
		detail = fmt.Sprintf("%d declared", n)
	}

	return Check{Name: "MCP servers", Status: Passed, Detail: detail}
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
		return Check{Name: "Host keys", Status: Warning, Detail: fmt.Sprintf(`%d "auto" host key(s) not resolved: la-boiste lock`, unresolved)}
	case auto > 0:
		return Check{Name: "Host keys", Status: Passed, Detail: fmt.Sprintf(`%d "auto" host key(s) recorded in Boistefile.lock`, auto)}
	}

	return skipped
}
