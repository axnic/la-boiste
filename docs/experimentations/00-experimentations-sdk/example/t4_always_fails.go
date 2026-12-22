package main

import (
	"errors"

	experiment "la-boiste/experimentations/sdk"
)

// AlwaysFails is experimentation T4. It shows the exit code 1.
type AlwaysFails struct{ experiment.Info }

var _ = experiment.Register(&AlwaysFails{experiment.Info{ID: "T4", Name: "always-fails", Domain: "failing"}})

// Run is the body of T4.
func (x *AlwaysFails) Run(e *experiment.E) {
	e.Step("fails", func() error { return errors.New("this step fails on purpose") })
}
