package exp

import (
	"la-boiste/experimentations/buildimage/internal/builder"
	experiment "la-boiste/experimentations/sdk"
)

// BuildMultistage is experimentation T4: COPY --from a RUN stage.
type BuildMultistage struct{ base }

var _ = experiment.Register(&BuildMultistage{base{Info: experiment.Info{
	ID: "T4", Name: "build-multistage", Domain: "build",
	Description: "A multi-stage build copies a file produced by a RUN in the first stage.",
}}})

var _ experiment.Setuper = (*BuildMultistage)(nil)
var _ experiment.Teardowner = (*BuildMultistage)(nil)

// Run builds testdata/multistage and checks /out.txt in the final image.
func (x *BuildMultistage) Run(e *experiment.E) {
	if c := builder.Current().Caps(); !c.Run || !c.MultiStage {
		e.Skip("multistage", "the approach needs Caps.Run and Caps.MultiStage (RUN in a stage, COPY --from)")
		return
	}
	var res builder.Result
	if e.Step("build", func() (err error) {
		res, err = x.build(e, builder.Request{ContextDir: fixture("multistage"), Tag: "lb-b-t4:latest", NoCache: true})
		e.Measure("build-multistage", float64(res.Duration.Milliseconds()), "ms")
		return err
	}) != nil {
		return
	}
	e.Step("out-from-first-stage", func() error { return expectFile(res.Tar, "/out.txt", []byte("built\n")) })
}
