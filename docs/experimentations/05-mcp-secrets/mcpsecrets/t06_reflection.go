package main

import (
	"fmt"
	"strings"

	experiment "la-boiste/experimentations/sdk"
)

// Reflection is T6: an upstream that echoes the request headers. The
// template limits substitution to Authorization (headerFields): the
// placeholder in another header stays a placeholder. If the upstream echoes
// Authorization itself, the real value comes back: recorded as a limit.
type Reflection struct{ base }

var _ = experiment.Register(&Reflection{base{Info: experiment.Info{
	ID: "T6", Name: "reflection", Domain: "secret",
	Description: "The allowed host /echo returns the received headers. The template has headerFields [authorization]. The placeholder in the X-Lb-Debug header does not come back as the real value. Observation: the real value in Authorization comes back if the upstream echoes it.",
}}})

func (x *Reflection) Run(e *experiment.E) {
	var r *rig
	if e.Step("start-all", func() (err error) {
		if r, err = x.newRig(e, "t6"); err != nil {
			return err
		}
		return r.start("t6")
	}) != nil {
		return
	}
	e.Step("other-header-not-substituted", func() error {
		t, err := r.tool("call", map[string]string{"url": r.Allowed("/echo"), "where": "header", "header": "X-Lb-Debug"})
		if err != nil {
			return err
		}
		back := strings.Contains(t.S("body"), r.Secret)
		e.Log("X-Lb-Debug echoed: real value back in the VM = %v (status %d)", back, t.Status())
		if back {
			return fmt.Errorf("the real value came back through X-Lb-Debug: headerFields is not applied")
		}
		return nil
	})
	e.Step("authorization-echo", func() error {
		t, err := r.call(r.Allowed("/echo"), "header", false)
		if err != nil {
			return err
		}
		back := strings.Contains(t.S("body"), r.Secret)
		e.Log("Authorization echoed: real value back in the VM = %v (status %d)", back, t.Status())
		e.Measure("real-value-reflected", b2f(back), "bool")
		return nil
	})
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
