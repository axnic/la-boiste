package main

import (
	"fmt"
	"strings"

	"la-boiste/experimentations/managedimage/internal/spec"
	experiment "la-boiste/experimentations/sdk"
)

// CueSchema is T1: the schema loads the valid cases and refuses the bad ones.
type CueSchema struct{ base }

var _ = experiment.Register(&CueSchema{base{Info: experiment.Info{
	ID: "T1", Name: "cue-schema", Domain: "cue",
	Description: "Valid and invalid CUE cases of the image block. No VM.",
}}})

func (x *CueSchema) Run(e *experiment.E) {
	e.Step("valid-cases-load", func() error {
		for _, c := range []string{
			`image: managed: "https://example.com/dots.git"`,
			`image: managed: {url: "https://example.com/dots.git", ref: "v1"}`,
			`image: managed: {tools: jq: "1.7.1", alias: ll: "ls -la", shell: "fish"}`,
			`image: managed: {repo: "https://example.com/dots.git", override: {tools: kubectl: "1.33", env: A: "b", tasks: t: run: "x"}}`,
			`image: managed: {runtimes: node: "24", build: {network: allow: "example.com": true, secrets: T: from: env: "T"}}`,
			`image: dockerfile: path: "ctx"`,
		} {
			if _, err := spec.Parse(c); err != nil {
				return fmt.Errorf("valid case refused: %s: %v", c, err)
			}
		}
		return nil
	})
	for _, c := range []struct{ step, src string }{
		{"override-without-repo-refused", `image: managed: override: tools: jq: "1"`},
		{"spec-next-to-repo-refused", `image: managed: {repo: "https://example.com/dots.git", tools: jq: "1"}`},
		{"injection-refused", `image: managed: harness: claude: "1.0\nRUN id"`},
		{"typo-refused", `image: managed: tool: jq: "1"`},
		{"clear-secret-refused", `image: managed: build: secrets: T: "lbsec-in-clear"`},
		{"network-outside-build-refused", `image: managed: network: allow: "a.com": true`},
		{"bad-shell-refused", `image: managed: shell: "tcsh"`},
		{"task-without-run-refused", `image: managed: tasks: t: description: "x"`},
		{"empty-refused", `image: managed: {}`},
	} {
		e.Step(c.step, func() error {
			_, err := spec.Parse(c.src)
			if err == nil {
				return fmt.Errorf("accepted: %s", c.src)
			}
			first, _, _ := strings.Cut(err.Error(), "\n")
			e.Log("refused: %s", trunc(first, 160))
			return nil
		})
	}
}
