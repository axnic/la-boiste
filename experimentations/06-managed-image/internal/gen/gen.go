// Package gen turns a managed spec into a build context: Dockerfile, lb.toml
// (mise override, TOML written here: the host needs no mise) and the inline
// dotfile sources. The output is deterministic: keys are sorted.
package gen

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"la-boiste/experimentations/managedimage/internal/spec"
)

// Base image and pinned mise release (glibc, arm64). Wolfi has no mise apk.
const (
	BaseImage  = "cgr.dev/chainguard/wolfi-base:latest"
	MiseURL    = "https://github.com/jdx/mise/releases/download/v2026.12.6/mise-v2026.12.6-linux-arm64"
	MiseSHA256 = "1ce80ad2b79f13e322c33ae25ecb221b1951fc25c85d5c52a19d05d5d6772395"
)

const (
	home     = "/home/agent"
	miseDir  = home + "/.config/mise"
	dotsDir  = "lb-dots" // inline dotfile sources, in the context and in miseDir
	defShell = "zsh"
)

// Forms of the values that go into the Dockerfile. The schema has the same
// rules; the generator checks them again, because a line break or a space in
// one of them adds a Dockerfile instruction (injection).
var (
	versionRe = regexp.MustCompile(`^(latest|v?[0-9][0-9A-Za-z.+-]*)$`)
	urlRe     = regexp.MustCompile(`^(https?|git|ssh)://[^\s#'"]+$`)
	refRe     = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)
	envNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// checkValues refuses a value of the Dockerfile that has not its strict form.
func checkValues(m *spec.Managed) error {
	if r := m.Repo; r != nil {
		if !urlRe.MatchString(r.URL) {
			return fmt.Errorf("repo url %q: not a git URL with no space", r.URL)
		}
		if r.Ref != "" && !refRe.MatchString(r.Ref) {
			return fmt.Errorf("repo ref %q: bad form", r.Ref)
		}
	}
	for id := range m.Build.Secrets {
		if !envNameRe.MatchString(id) {
			return fmt.Errorf("build secret %q: not an env var name", id)
		}
	}
	for n, v := range m.Spec.Harness {
		if !versionRe.MatchString(v) {
			return fmt.Errorf("harness %s: version %q: bad form", n, v)
		}
	}
	if s := m.Spec.SSH; s != nil {
		for _, h := range s.KnownHosts {
			if strings.ContainsAny(h, "\r\n") {
				return fmt.Errorf("known host %q: line break", h)
			}
		}
	}
	return nil
}

// Context is the generated build context: file name -> content.
type Context map[string][]byte

// Write writes the files under dir.
func (c Context) Write(dir string) error {
	for name, b := range c {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Generate makes the context. srcDir resolves the inline dotfile sources
// (relative to the CUE file).
func Generate(m *spec.Managed, srcDir string) (Context, error) {
	s := m.Spec
	if s.Features != nil {
		return nil, errors.New("features (docker, podman, builder) are out of scope: experiment 07")
	}
	if err := checkValues(m); err != nil {
		return nil, err
	}
	ctx := Context{}
	dots, err := inlineDots(s, srcDir, ctx)
	if err != nil {
		return nil, err
	}
	ctx["lb.toml"] = []byte(toml(s, dots))
	df, err := dockerfile(m, len(dots) > 0)
	if err != nil {
		return nil, err
	}
	ctx["Dockerfile"] = []byte(df)
	return ctx, nil
}

// inlineDots copies the inline dotfile sources into ctx and returns the
// target -> source-in-context map.
func inlineDots(s spec.Spec, srcDir string, ctx Context) (map[string]string, error) {
	out := map[string]string{}
	for _, target := range keys(s.Dotfiles) {
		src := path.Clean(filepath.ToSlash(s.Dotfiles[target].Source))
		if path.IsAbs(src) || src == ".." || strings.HasPrefix(src, "../") {
			return nil, fmt.Errorf("dotfile %s: source %q must be relative to the CUE file, inside its directory", target, src)
		}
		b, err := os.ReadFile(filepath.Join(srcDir, filepath.FromSlash(src)))
		if err != nil {
			return nil, fmt.Errorf("dotfile %s: %w", target, err)
		}
		ctx[dotsDir+"/"+src] = b
		out[target] = dotsDir + "/" + src
	}
	return out, nil
}

func toml(s spec.Spec, dots map[string]string) string {
	var b strings.Builder
	b.WriteString("# Generated from the CUE template. Override layer: MISE_ENV=lb.\n[settings]\nexperimental = true\n")
	tools := map[string]string{}
	for k, v := range s.Runtimes {
		tools[k] = v
	}
	for k, v := range s.Tools {
		tools[k] = v
	}
	table(&b, "tools", tools)
	table(&b, "env", s.Env)
	table(&b, "shell_alias", s.Alias)
	if len(s.Packages) > 0 {
		pk := map[string]string{}
		for k, v := range s.Packages {
			pk["apk:"+k] = v
		}
		table(&b, "bootstrap.packages", pk)
	}
	if len(dots) > 0 {
		b.WriteString("\n[dotfiles]\n")
		for _, t := range keys(dots) {
			mode := s.Dotfiles[t].Mode
			if mode == "" {
				mode = "copy"
			}
			fmt.Fprintf(&b, "%s = { source = %s, mode = %s }\n", q(t), q(dots[t]), q(mode))
		}
	}
	for _, name := range keys(s.Tasks) {
		t := s.Tasks[name]
		fmt.Fprintf(&b, "\n[tasks.%s]\nrun = %s\n", q(name), q(t.Run))
		if t.Description != "" {
			fmt.Fprintf(&b, "description = %s\n", q(t.Description))
		}
	}
	return b.String()
}

func table(b *strings.Builder, name string, m map[string]string) {
	if len(m) == 0 {
		return
	}
	fmt.Fprintf(b, "\n[%s]\n", name)
	for _, k := range keys(m) {
		fmt.Fprintf(b, "%s = %s\n", q(k), q(m[k]))
	}
}

// q quotes a TOML basic string (Go quoting is a subset for printable text).
func q(s string) string { return strconv.Quote(s) }

func dockerfile(m *spec.Managed, hasDots bool) (string, error) {
	s := m.Spec
	shell := s.Shell
	if shell == "" {
		shell = defShell
	}
	var b strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	w("# Generated from the CUE template.")
	w("FROM %s", BaseImage)
	// libstdc++ and bash: the node prebuilt binary and npm need them.
	base := "git bash libstdc++"
	if shell != "bash" {
		base += " " + shell
	}
	w("RUN apk add --no-cache %s", base)
	w("ADD --checksum=sha256:%s --chmod=755 %s /usr/local/bin/mise", MiseSHA256, MiseURL)
	w("RUN adduser -D -s /bin/%s agent && mkdir -p %s && chown -R agent:agent %s/.config", shell, miseDir, home)
	w("RUN %s", activation(shell))
	w("ENV MISE_ENV=lb MISE_YES=1")
	if r := m.Repo; r != nil {
		ref := r.Ref
		if ref == "" {
			ref = "main"
		}
		w("ADD --chown=agent:agent %s#%s %s", r.URL, ref, miseDir)
		w("RUN cd %s && if [ ! -f config.toml ] && [ -f mise.toml ]; then mv mise.toml config.toml; fi", miseDir)
	}
	w("COPY --chown=agent:agent lb.toml %s/config.lb.toml", miseDir)
	if hasDots {
		w("COPY --chown=agent:agent %s %s/%s", dotsDir, miseDir, dotsDir)
	}
	w("RUN HOME=%s MISE_DATA_DIR=/tmp/lb-mise MISE_CACHE_DIR=/tmp/lb-mise/c MISE_STATE_DIR=/tmp/lb-mise/s mise bootstrap packages apply --yes && rm -rf /tmp/lb-mise", home)
	w("USER agent")
	w("WORKDIR %s", home)
	var mounts []string
	for _, id := range keys(m.Build.Secrets) {
		mounts = append(mounts, fmt.Sprintf("--mount=type=secret,id=%s,env=%s", id, id))
	}
	w("RUN %smise install", prefix(mounts))
	w("RUN mise dotfiles apply --yes")
	w("USER root")
	if s.SSH != nil && len(s.SSH.KnownHosts) > 0 {
		var lines []string
		for _, h := range s.SSH.KnownHosts {
			lines = append(lines, shq(h))
		}
		w("RUN mkdir -p /etc/ssh && printf '%%s\\n' %s > /etc/ssh/ssh_known_hosts", strings.Join(lines, " "))
	}
	// Harnesses last: they are the largest layers, and the native snapshotter
	// of BuildKit copies the full parent for each later step.
	if err := harnessSteps(w, s.Harness); err != nil {
		return "", err
	}
	return b.String(), nil
}

// activation writes a system-wide mise activation for the shell, so that a
// shell rc file from the dotfiles does not remove it.
func activation(shell string) string {
	switch shell {
	case "bash":
		return `mkdir -p /etc/profile.d /etc/bash && echo 'eval "$(mise activate bash)"' | tee /etc/profile.d/mise.sh >> /etc/bash/bashrc`
	case "fish":
		return `mkdir -p /etc/fish/conf.d && echo 'mise activate fish | source' > /etc/fish/conf.d/mise.fish`
	}
	return `mkdir -p /etc/zsh && echo 'eval "$(mise activate zsh)"' | tee -a /etc/zsh/zshrc >> /etc/zshrc`
}

func prefix(mounts []string) string {
	if len(mounts) == 0 {
		return ""
	}
	return strings.Join(mounts, " ") + " "
}

// shq quotes for sh.
func shq(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func keys[V any](m map[string]V) []string {
	k := make([]string, 0, len(m))
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}

// Plan lists what the image gets and what the build uses. It holds secret
// names and sources, never a value.
func Plan(m *spec.Managed, c Context) string {
	var b strings.Builder
	if m.Repo != nil {
		fmt.Fprintf(&b, "repo: %s (ref %s)\n", m.Repo.URL, m.Repo.Ref)
	}
	if n := m.Build.Network; n != nil {
		for _, d := range keys(n.Allow) {
			fmt.Fprintf(&b, "build network allow: %s\n", d)
		}
	}
	for _, id := range keys(m.Build.Secrets) {
		f := m.Build.Secrets[id].From
		src := "env " + f.Env
		switch {
		case f.Store != "":
			src = "store " + f.Store
		case len(f.Command) > 0:
			src = "command " + f.Command[0]
		}
		fmt.Fprintf(&b, "build secret: %s from %s\n", id, src)
	}
	for _, d := range HarnessDomains(m.Spec.Harness) {
		fmt.Fprintf(&b, "build network (harness): %s\n", d)
	}
	fmt.Fprintf(&b, "--- Dockerfile\n%s--- lb.toml\n%s", c["Dockerfile"], c["lb.toml"])
	return b.String()
}
