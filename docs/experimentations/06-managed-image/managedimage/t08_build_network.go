package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"la-boiste/experimentations/managedimage/internal/spec"
	experiment "la-boiste/experimentations/sdk"
)

// BuildNetwork is T8: the build network allows the declared domains only.
type BuildNetwork struct{ base }

var _ = experiment.Register(&BuildNetwork{base{Info: experiment.Info{
	ID: "T8", Name: "build-network", Domain: "network",
	Description: "RUN steps in the builder VM, on the build network of t08_build_network.cue: the domain of its build.network.allow (example.com) works (curl exit 0); an undeclared domain fails with no DNS answer (curl exit 6); a public IP fails. Records the base list of domains.",
}}})

// probe is a RUN that prints the curl exit code of each probe: 0 = reached,
// 6 = name not resolved (no DNS answer). NONCE defeats the cache.
const probeDockerfile = `FROM cgr.dev/chainguard/wolfi-base:latest
RUN apk add --no-cache curl
ARG NONCE
RUN echo "nonce $NONCE"; \
  probe() { curl -sS -m 8 -o /dev/null "$2" 2>/tmp/err; rc=$?; echo "PROBE $1 $rc"; echo "DETAIL $1 $(head -c 160 /tmp/err)"; }; \
  probe declared https://example.com/; \
  probe undeclared https://example.org/; \
  probe direct-ip https://1.1.1.1/
`

func (x *BuildNetwork) Run(e *experiment.E) {
	var log string
	var m *spec.Managed
	if e.Step("start-builder", func() error {
		src, err := readCUE("t08_build_network.cue")
		if err != nil {
			return err
		}
		img, err := spec.Parse(src)
		if err != nil {
			return err
		}
		m = img.Managed
		// example.com is not in the base list: only the spec makes it work.
		if slices.Contains(baseDomains, "example.com") {
			return errors.New("example.com is in the base list: the declared probe cannot prove the spec allow")
		}
		dir, err := x.tmpDir("t8")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte(probeDockerfile), 0o644); err != nil {
			return err
		}
		res, err := x.build(e, dir, "lb-mi-t8:latest", m, map[string]string{"NONCE": randHex(6)})
		log = res.Log
		return err
	}) != nil {
		return
	}
	probe := func(name string) string {
		for _, l := range strings.Split(log, "\n") {
			if i := strings.Index(l, "PROBE "+name+" "); i >= 0 {
				return strings.TrimSpace(l[i+len("PROBE "+name+" "):])
			}
		}
		return "missing"
	}
	for _, c := range []struct{ step, name, want string }{
		{"declared-domain-works", "declared", "0"},
		{"undeclared-domain-fails", "undeclared", "!0"},
		{"dns-undeclared-no-answer", "undeclared", "6"},
		{"direct-ip-fails", "direct-ip", "!0"},
	} {
		e.Step(c.step, func() error {
			got := probe(c.name)
			e.Log("%s: curl exit %s %s", c.name, got, detail(log, c.name))
			if got == "missing" || (c.want == "!0" && got == "0") || (c.want != "!0" && got != c.want) {
				return fmt.Errorf("%s: curl exit %q, want %s", c.name, got, c.want)
			}
			return nil
		})
	}
	e.Step("base-list-record", func() error {
		e.Log("base list of the build network (%d): %s", len(baseDomains), strings.Join(baseDomains, " "))
		e.Log("spec allow: %v (a spec with a repository adds a host rule for its port)", m.Build.Network.Allow)
		e.Measure("base-domains", float64(len(baseDomains)), "domains")
		return nil
	})
}

// detail is the DETAIL line of a probe (the error of curl), if any.
func detail(log, name string) string {
	for _, l := range strings.Split(log, "\n") {
		if i := strings.Index(l, "DETAIL "+name+" "); i >= 0 {
			return "(" + strings.TrimSpace(l[i+len("DETAIL "+name+" "):]) + ")"
		}
	}
	return ""
}
