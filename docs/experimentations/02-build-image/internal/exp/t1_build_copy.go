package exp

import (
	"os"
	"path/filepath"

	"la-boiste/experimentations/buildimage/internal/builder"
	experiment "la-boiste/experimentations/sdk"
)

// BuildCopy is experimentation T1: FROM + COPY + CMD, cold build.
type BuildCopy struct{ base }

var _ = experiment.Register(&BuildCopy{base{Info: experiment.Info{
	ID: "T1", Name: "build-copy", Domain: "build",
	Description: "Cold build of FROM alpine + COPY + CMD gives a valid archive holding the file.",
}}})

var _ experiment.Setuper = (*BuildCopy)(nil)
var _ experiment.Teardowner = (*BuildCopy)(nil)

// Run builds testdata/simple without cache and inspects the archive.
func (x *BuildCopy) Run(e *experiment.E) {
	var res builder.Result
	if e.Step("build", func() (err error) {
		res, err = x.build(e, builder.Request{ContextDir: fixture("simple"), Tag: "lb-b-t1:latest", NoCache: true})
		if err == nil {
			e.Measure("build-cold", float64(res.Duration.Milliseconds()), "ms")
			artifacts.t1 = &res
			x.keep(res)
		}
		return err
	}) != nil {
		return
	}
	e.Step("archive-has-file", func() error {
		want, err := os.ReadFile(filepath.Join(fixture("simple"), "hello.txt"))
		if err != nil {
			return err
		}
		return expectFile(res.Tar, "/hello.txt", want)
	})
}
