package main

import (
	"fmt"
	"strings"

	"la-boiste/experimentations/persistence/internal/spec"
	experiment "la-boiste/experimentations/sdk"
)

// CueSchema is T1: the field volumes and its rules. No VM.
type CueSchema struct{ base }

var _ = experiment.Register(&CueSchema{base{Info: experiment.Info{
	ID: "T1", Name: "cue-schema", Domain: "schema",
	Description: "Field volumes: named dir and disk, owned and an engine path are accepted (default kind dir); a relative path, a reserved path, a parent or a child of a reserved path, nested and duplicate paths, one name for two paths and a size without kind disk are refused; /etc/docker2 is accepted (check by component). No VM.",
}}})

func (x *CueSchema) Run(e *experiment.E) {
	accepted := map[string]string{
		"accept-named-dir":       `volumes: {"/home/agent/work": named: "work", "/home/agent/.claude": named: "claude"}`,
		"accept-named-disk":      `volumes: "/var/lib/docker": {named: "docker", kind: "disk", size: "40G"}`,
		"accept-owned":           `volumes: "/home/agent/cache": owned: true`,
		"accept-engine-path":     `volumes: "/var/lib/containers": {named: "containers", kind: "disk", size: "4G"}`,
		"near-reserved-accepted": `volumes: {"/etc/docker2": named: "d2", "/home/agent/work": named: "work"}`,
	}
	for name, src := range accepted {
		e.Step(name, func() error {
			v, err := spec.ParseVolumes(src)
			if err != nil {
				return fmt.Errorf("refused: %v", err)
			}
			if name == "accept-named-dir" && v["/home/agent/work"].Kind != "dir" {
				return fmt.Errorf("default kind %q, want dir", v["/home/agent/work"].Kind)
			}
			e.Log("%s: %v", name, v)
			return nil
		})
	}
	refused := map[string][]string{
		"relative-path-refused": {`volumes: "work": named: "work"`},
		"reserved-path-refused": {
			`volumes: "/etc/docker": named: "x"`, `volumes: "/etc/la-boiste": named: "x"`,
			`volumes: "/home/agent/.config/containers": named: "x"`,
			`volumes: "/usr/local/share/ca-certificates": named: "x"`, `volumes: "/etc/ssl/certs": named: "x"`,
		},
		"parent-of-reserved-refused": {
			`volumes: "/": named: "x"`, `volumes: "/etc": named: "x"`,
			`volumes: "/home/agent/.config": named: "x"`, `volumes: "/home/agent": named: "x"`,
		},
		"child-of-reserved-refused": {`volumes: "/etc/docker/certs.d": named: "x"`},
		"nested-refused":            {`volumes: {"/home/agent/work": named: "a", "/home/agent/work/sub": named: "b"}`},
		"duplicate-refused":         {`volumes: {"/data": named: "a", "/data/": named: "b"}`},
		"same-name-refused":         {`volumes: {"/home/agent/work": named: "work", "/home/agent/other": named: "work"}`},
		"size-without-disk-refused": {`volumes: "/home/agent/work": {named: "work", size: "1G"}`},
	}
	for name, srcs := range refused {
		e.Step(name, func() error {
			for _, src := range srcs {
				_, err := spec.ParseVolumes(src)
				if err == nil {
					return fmt.Errorf("accepted: %s", src)
				}
				e.Log("%s: %s", src, trunc(strings.ReplaceAll(err.Error(), "\n", " | "), 250))
			}
			return nil
		})
	}
}
