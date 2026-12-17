package main

import experiment "la-boiste/experimentations/sdk"

// EchoOther is experimentation T3, in another domain.
type EchoOther struct{ experiment.Info }

var _ = experiment.Register(&EchoOther{experiment.Info{ID: "T3", Name: "echo-other", Domain: "other"}})

// Run is the body of T3.
func (x *EchoOther) Run(e *experiment.E) {
	e.Skip("not-applicable", "demo of a SKIP step")
}
