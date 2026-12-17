package exp

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"la-boiste/experimentations/buildimage/internal/exp/helpers"
	experiment "la-boiste/experimentations/sdk"
)

// LoadInVM is experimentation T5: load the T1 and T2 archives into the
// micro-VM tools and run them.
type LoadInVM struct{ base }

var _ = experiment.Register(&LoadInVM{base{Info: experiment.Info{
	ID: "T5", Name: "load-in-vm", Domain: "load", DependsOn: []string{"T1"},
	Description: "The built archives load into microsandbox (msb load) and run.",
}}})

var _ experiment.Setuper = (*LoadInVM)(nil)
var _ experiment.Teardowner = (*LoadInVM)(nil)

// Hooks replaced by the unit tests: the real ones need a micro-VM.
var (
	msbLoadAndRun = helpers.MicrosandboxLoadAndRun
	msbRemove     = helpers.MicrosandboxRemoveImage
)

func (x *LoadInVM) Teardown(e *experiment.E) {
	msbRemove(e, "lb-b-t5-simple:latest")
	msbRemove(e, "lb-b-t5-run:latest")
	msbRemove(e, "lb-b-t1:latest") // msb load also registers the tag stored in the archive
	msbRemove(e, "lb-b-t2:latest")
	cleanArtifacts()
	x.base.Teardown(e)
}

// Run loads the T1 archive (cat /hello.txt) and the T2 archive (curl) in
// each tool.
func (x *LoadInVM) Run(e *experiment.E) {
	t1, t2 := artifacts.t1, artifacts.t2
	if t1 == nil {
		e.Skip("archives", "no T1 archive in this process: run T1 and T5 together (--id T1,T5)")
		return
	}
	want, _ := os.ReadFile(filepath.Join(fixture("simple"), "hello.txt"))
	wantHello := strings.TrimSpace(string(want))

	e.Step("microsandbox-hello", func() error {
		out, err := msbLoadAndRun(e, t1.Tar, "lb-b-t5-simple:latest", "lb-b-t5-msb-simple", "cat /hello.txt")
		return expectOut(out, err, wantHello)
	})
	if t2 == nil {
		e.Partial("microsandbox-curl", "no T2 archive (RUN unsupported by the approach, or T2 not run): curl not checked")
	} else {
		e.Step("microsandbox-curl", func() error {
			out, err := msbLoadAndRun(e, t2.Tar, "lb-b-t5-run:latest", "lb-b-t5-msb-run", "curl --version | head -n 1")
			return expectOut(out, err, "curl ")
		})
	}
}

// expectOut checks that the last output contains want.
func expectOut(outs []string, err error, want string) error {
	if err != nil {
		return err
	}
	if len(outs) == 0 || !strings.Contains(outs[len(outs)-1], want) {
		return fmt.Errorf("output %q does not contain %q", outs, want)
	}
	return nil
}
