package main

import experiment "la-boiste/experimentations/sdk"

// EchoTwice is experimentation T2. It depends on T1 and has its own hooks.
type EchoTwice struct{ experiment.Info }

var _ = experiment.Register(&EchoTwice{experiment.Info{
	ID: "T2", Name: "echo-twice", Domain: "demo",
	Description: "two echo calls", DependsOn: []string{"T1"},
}})

// Compile-time checks: a typo in Setup or Teardown would otherwise be ignored.
var (
	_ experiment.Setuper    = (*EchoTwice)(nil)
	_ experiment.Teardowner = (*EchoTwice)(nil)
)

// Setup runs before Run. An error skips Run.
func (x *EchoTwice) Setup(e *experiment.E) error {
	e.Log("preparing")
	return nil
}

// Run is the body of T2.
func (x *EchoTwice) Run(e *experiment.E) {
	e.Step("first", func() error { _, err := e.Exec("echo", "echo", "one"); return err })
	e.Warn("only one echo is checked")
	e.Partial("second", "only one echo checked")
}

// Teardown always runs after Run.
func (x *EchoTwice) Teardown(e *experiment.E) { e.Log("cleaning up") }
