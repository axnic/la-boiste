package exp

import (
	"la-boiste/experimentations/buildimage/internal/builder"
	experiment "la-boiste/experimentations/sdk"
)

// BuildRun is experimentation T2: a RUN step installs curl.
type BuildRun struct{ base }

var _ = experiment.Register(&BuildRun{base{Info: experiment.Info{
	ID: "T2", Name: "build-run", Domain: "build",
	Description: "A RUN apk add curl step builds and curl is in a layer of the archive.",
}}})

var _ experiment.Setuper = (*BuildRun)(nil)
var _ experiment.Teardowner = (*BuildRun)(nil)

// Run builds testdata/run without cache and looks for /usr/bin/curl.
func (x *BuildRun) Run(e *experiment.E) {
	if !builder.Current().Caps().Run {
		e.Skip("run-step", "the approach cannot execute RUN steps (Caps.Run is false)")
		return
	}
	var res builder.Result
	if e.Step("build", func() (err error) {
		res, err = x.build(e, builder.Request{ContextDir: fixture("run"), Tag: "lb-b-t2:latest", NoCache: true})
		if err == nil {
			e.Measure("build-run-cold", float64(res.Duration.Milliseconds()), "ms")
			artifacts.t2 = &res
			x.keep(res)
		}
		return err
	}) != nil {
		return
	}
	e.Step("curl-in-layers", func() error { return expectFile(res.Tar, "/usr/bin/curl", nil) })
}
