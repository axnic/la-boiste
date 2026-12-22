package main

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"la-boiste/cmd/la-boiste/approval"
	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
	"la-boiste/internal/netrule"
	"la-boiste/internal/render"
	"la-boiste/internal/runtime/state"
)

// who names a machine in the checks.
func who(m config.Machine) string {
	if m.Name == "" {
		return "sandbox"
	}
	return "mcp " + m.Name
}

// hostRow checks the tools of the Host.
func hostRow() *row {
	r := &row{name: "Host", sym: render.Done}
	var ok []string
	if b, err := exec.Command("msb", "--version").Output(); err != nil {
		r.sym, r.detail = render.Failed, "msb is not installed (la-boiste needs it to run MicroVMs)"
		return r
	} else {
		f := strings.Fields(string(b))
		ok = append(ok, "msb "+strings.TrimPrefix(f[len(f)-1], "v"))
	}
	for _, t := range []string{"ssh", "git"} {
		if _, err := exec.LookPath(t); err != nil {
			r.sym, r.detail = render.Warn, t+" is not installed"
			return r
		}
		ok = append(ok, t)
	}
	r.detail = strings.Join(ok, ", ")
	return r
}

// hostPaths resolves the paths that the configuration names on the Host.
type hostPaths struct {
	dir string // the folder of the configuration file
}

// ex is the path on the Host: ~ is the home folder.
func (h hostPaths) ex(p string) string {
	if x, err := config.HostPath(p); err == nil {
		return x
	}
	return p
}

func (h hostPaths) exists(p string) bool {
	_, err := os.Stat(h.ex(p))
	return err == nil
}

func (h hostPaths) rel(p string) string { return relTo(h.dir, p) }

// semantic checks what the schema cannot see in a valid configuration: one row
// for each check, in the order of the report.
func semantic(s *config.Spec, file string) []*row {
	h := hostPaths{dir: filepath.Dir(file)}
	return []*row{
		{name: "Configuration", sym: render.Done, detail: "parsed, valid against the schema"},
		checkVolumes(s, h),
		checkNetwork(s),
		checkSecrets(s, h),
		checkCommands(s),
		checkImages(s, h),
		checkMCP(s),
		checkHostKeys(s, file),
	}
}

func checkVolumes(s *config.Spec, h hostPaths) *row {
	vr := &row{name: "Volumes", sym: render.Done}
	mounted := map[string]bool{}
	mounts := func(who string, w config.Workload) {
		for _, p := range slices.Sorted(maps.Keys(w.Mounts)) {
			m := w.Mounts[p]
			if m.Kind == "file" {
				if !h.exists(m.Path) {
					vr.fail([]string{who, "mounts"}, fmt.Sprintf("%q = host file %s", p, h.rel(m.Path)), "the file does not exist", h.ex(m.Path))
				}
			} else {
				mounted[m.Name] = true
			}
		}
	}
	for m := range s.Machines() {
		mounts(who(m), m.Workload)
	}
	vr.detail = fmt.Sprintf("%d declared, %d mounted", len(s.Volumes), len(mounted))
	return vr
}

func checkNetwork(s *config.Spec) *row {
	nr := &row{name: "Network", sym: render.Done}
	rules, local := 0, 0
	for _, r := range s.Allow() {
		if netrule.Local(r) {
			local++
		}
	}
	for m := range s.Machines() {
		rules += len(m.Allow)
	}
	nr.detail = fmt.Sprintf("%d rules, none opens the local network", rules)
	if local > 0 {
		nr.detail = fmt.Sprintf("%d rules, %d opens the local network", rules, local)
	}
	return nr
}

// checkSecrets covers the values, the secrets, the build secrets and the registries.
func checkSecrets(s *config.Spec, h hostPaths) *row {
	sr := &row{name: "Secrets", sym: render.Done}
	count := 0
	src := func(path []string, label string, c config.Source) {
		count++
		switch {
		case c.File != "":
			if !h.exists(c.File) {
				sr.fail(path, fmt.Sprintf("%s = file %q", label, c.File), "the file does not exist", h.ex(c.File))
			}
		case c.Env != "":
			if _, ok := os.LookupEnv(c.Env); !ok {
				sr.notes = append(sr.notes, fmt.Sprintf("the variable %s is not set (%s)", c.Env, strings.Join(path, " ")))
			}
		}
	}
	work := func(who string, w config.Workload, allow []string) {
		for _, n := range slices.Sorted(maps.Keys(w.Env)) {
			if f := w.Env[n].From; f != nil {
				src([]string{who, "env"}, fmt.Sprintf("%q", n)+" = { from", *f)
			}
		}
		for _, n := range slices.Sorted(maps.Keys(w.Secrets)) {
			sec := w.Secrets[n]
			src([]string{who, "secrets", fmt.Sprintf("%q = {", n)}, "from", sec.From)
			for _, host := range sec.SendTo {
				if !opensHTTPS(allow, host) {
					sr.notes = append(sr.notes, fmt.Sprintf("%s secret %s is sent to %s, but no rule opens HTTPS (port 443, tcp) to it", who, n, host))
				}
			}
		}
	}
	for m := range s.Machines() {
		work(who(m), m.Workload, m.Allow)
	}
	for _, host := range slices.Sorted(maps.Keys(s.Toolset.Registries)) {
		src([]string{"registries", fmt.Sprintf("%q = {", host)}, "password_from", s.Toolset.Registries[host].Password.From)
	}
	sr.detail = "none"
	if count > 0 {
		sr.detail = fmt.Sprintf("%d sources, files exist", count)
	}
	return sr
}

// checkCommands lists the commands that wait for the approval of the user.
func checkCommands(s *config.Spec) *row {
	cr := &row{name: "Commands", sym: render.Done, detail: "none"}
	if cmds := s.Commands(); len(cmds) > 0 {
		cr.detail = fmt.Sprintf("%d, run on the Host once approved", len(cmds))
		if d, err := state.Open(s.Name); err == nil {
			if pending, _ := approval.Pending(d, cmds); len(pending) > 0 {
				cr.sym, cr.detail = render.Warn, fmt.Sprintf("%d will ask for your approval at the first start", len(pending))
				cr.notes = append(cr.notes, pending...)
			}
		}
	}
	return cr
}

func checkImages(s *config.Spec, h hostPaths) *row {
	ir := &row{name: "Image", sym: render.Done}
	var desc []string
	img := func(who string, i config.Image) {
		switch {
		case i.Ref != "":
			desc = append(desc, who+": reference")
		case i.Dockerfile != nil:
			desc = append(desc, who+": Dockerfile")
			if d := i.Dockerfile; d.Path != "" && !h.exists(d.Path) {
				ir.fail([]string{who, "image", "dockerfile"}, fmt.Sprintf("path = %q", h.rel(d.Path)), "the file does not exist", h.ex(d.Path))
			} else if d.Context != "" && !h.exists(d.Context) {
				ir.fail([]string{who, "image", "dockerfile"}, fmt.Sprintf("context = %q", h.rel(d.Context)), "the folder does not exist", h.ex(d.Context))
			}
		default:
			harness := ""
			if i.Mise != nil && len(i.Mise.Harness) > 0 {
				harness = " (" + strings.Join(i.Mise.Harness, ", ") + ")"
			}
			desc = append(desc, who+": managed"+harness)
		}
		if i.Build != nil {
			for _, n := range slices.Sorted(maps.Keys(i.Build.Secrets)) {
				if f := i.Build.Secrets[n].From; f.File != "" && !h.exists(f.File) {
					ir.fail([]string{who, "image", "build secrets"}, fmt.Sprintf("%q = file %q", n, f.File), "the file does not exist", h.ex(f.File))
				}
			}
		}
		if m := i.Mise; m != nil && m.Git != nil && m.Git.Sign != nil && m.Git.Sign.From != nil && m.Git.Sign.From.File != "" && !h.exists(m.Git.Sign.From.File) {
			ir.fail([]string{who, "image", "git"}, fmt.Sprintf("sign = file %q", m.Git.Sign.From.File), "the file does not exist", h.ex(m.Git.Sign.From.File))
		}
	}
	for m := range s.Machines() {
		img(who(m), m.Image)
	}
	ir.detail = strings.Join(desc, ", ")
	return ir
}

func checkMCP(s *config.Spec) *row {
	mr := &row{name: "MCP servers", sym: render.Done, detail: "none"}
	if n := len(s.Toolset.MCP.Servers); n > 0 {
		mr.detail = fmt.Sprintf("%d declared", n)
	}
	return mr
}

func checkHostKeys(s *config.Spec, file string) *row {
	kr := &row{name: "Host keys", sym: render.Skip, detail: `no "auto" host key`}
	if lk, err := lockfile.Load(lockfile.Path(file)); err == nil {
		auto, todo := 0, 0
		for d, v := range s.KnownHosts() {
			if v == "auto" {
				auto++
				if len(lk.KnownHosts[d]) == 0 {
					todo++
				}
			}
		}
		switch {
		case todo > 0:
			kr.sym, kr.detail = render.Warn, fmt.Sprintf(`%d "auto" host key(s) not resolved: la-boiste lock`, todo)
		case auto > 0:
			kr.sym, kr.detail = render.Done, fmt.Sprintf(`%d "auto" host key(s) recorded in Boistefile.lock`, auto)
		}
	}
	return kr
}

// relTo shows a path relative to the folder of the file when it is below it.
func relTo(dir, p string) string {
	if r, err := filepath.Rel(dir, p); err == nil && !strings.HasPrefix(r, "..") {
		return r
	}
	return p
}

// opensHTTPS reports whether a rule lets the host be reached on port 443/tcp.
func opensHTTPS(rules []string, host string) bool {
	for _, r := range rules {
		if strings.HasSuffix(r, "/udp") {
			continue
		}
		t, port, hasPort := strings.Cut(r, ":")
		if hasPort && port != "443" {
			continue
		}
		if t == host || strings.HasPrefix(t, "*.") && strings.HasSuffix(host, t[1:]) {
			return true
		}
	}
	return false
}
