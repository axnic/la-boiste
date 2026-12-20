package main

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"la-boiste/experimentations/managedimage/internal/gen"
	"la-boiste/experimentations/managedimage/internal/spec"
	experiment "la-boiste/experimentations/sdk"
)

// GenerateStable is T2: the generated context is deterministic.
type GenerateStable struct{ base }

var _ = experiment.Register(&GenerateStable{base{Info: experiment.Info{
	ID: "T2", Name: "generate-stable", Domain: "generator",
	Description: "Same CUE twice and with the keys in another order: byte-identical Dockerfile and lb.toml. The plan names the secret source. features is refused (experiment 07). No VM.",
}}})

func genOf(src string) (*spec.Managed, gen.Context, error) {
	img, err := spec.Parse(src)
	if err != nil {
		return nil, nil, err
	}
	c, err := gen.Generate(img.Managed, "testdata")
	return img.Managed, c, err
}

func same(a, b gen.Context) bool {
	return bytes.Equal(a["Dockerfile"], b["Dockerfile"]) && bytes.Equal(a["lb.toml"], b["lb.toml"])
}

func (x *GenerateStable) Run(e *experiment.E) {
	var t2A, t2B string
	if e.Step("read-specs", func() (err error) {
		if t2A, err = readCUE("t02_generate_stable_a.cue"); err != nil {
			return err
		}
		t2B, err = readCUE("t02_generate_stable_b.cue")
		return err
	}) != nil {
		return
	}
	var first gen.Context
	e.Step("generate-twice", func() error {
		_, a, err := genOf(t2A)
		if err != nil {
			return err
		}
		_, b, err := genOf(t2A)
		if err != nil {
			return err
		}
		if !same(a, b) {
			return errors.New("two generations differ")
		}
		first = a
		e.Log("Dockerfile %d bytes, lb.toml %d bytes", len(a["Dockerfile"]), len(a["lb.toml"]))
		return nil
	})
	e.Step("generate-reordered", func() error {
		_, b, err := genOf(t2B)
		if err != nil {
			return err
		}
		if first == nil || !same(first, b) {
			return errors.New("the reordered CUE gives other bytes")
		}
		return nil
	})
	e.Step("control-change-differs", func() error {
		_, b, err := genOf(strings.Replace(t2A, `jq: "1.7.1"`, `jq: "1.7"`, 1))
		if err != nil {
			return err
		}
		if first == nil || same(first, b) {
			return errors.New("a changed tool version gives the same bytes: the comparison cannot fail")
		}
		return nil
	})
	// The plan never reads a secret value (the generator reads no host
	// variable): the step checks that the plan names each secret source.
	e.Step("plan-names-secret", func() error {
		m, c, err := genOf(t2A)
		if err != nil {
			return err
		}
		p := gen.Plan(m, c)
		if !strings.Contains(p, "build secret: LB_TOKEN from env LB_MI_T2") {
			return fmt.Errorf("the plan does not name the secret:\n%s", p)
		}
		e.Log("plan: %d lines, names the secret and its source", strings.Count(p, "\n"))
		return nil
	})
	e.Step("features-refused", func() error {
		_, _, err := genOf(`image: managed: features: docker: {}`)
		if err == nil || !strings.Contains(err.Error(), "experiment 07") {
			return fmt.Errorf("features not refused with 'experiment 07': %v", err)
		}
		return nil
	})
}
