package main

import (
	"fmt"

	experiment "la-boiste/experimentations/sdk"
)

// EchoHello is experimentation T1.
type EchoHello struct{ experiment.Info }

var _ = experiment.Register(&EchoHello{experiment.Info{
	ID: "T1", Name: "echo-hello", Domain: "demo", Description: "echo prints its argument",
}})

// Run is the body of T1.
func (x *EchoHello) Run(e *experiment.E) {
	out, err := e.Exec("echo", "echo", "hello")
	e.Step("echo-prints-hello", func() error {
		if err != nil || out != "hello\n" {
			return fmt.Errorf("unexpected output %q", out)
		}
		return nil
	})
	e.Logger().Info("echo done", "bytes", len(out))
	e.Measure("output-size", float64(len(out)), "bytes")
}
