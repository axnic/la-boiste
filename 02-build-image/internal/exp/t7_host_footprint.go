package exp

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"la-boiste/experimentations/buildimage/internal/builder"
	experiment "la-boiste/experimentations/sdk"
)

// HostFootprint is experimentation T7: what the host needs.
type HostFootprint struct{ base }

var _ = experiment.Register(&HostFootprint{base{Info: experiment.Info{
	ID: "T7", Name: "host-footprint", Domain: "host",
	Description: "Daemon, extra binaries, micro-VM, dependency count, and binary size of the builder.",
}}})

var _ experiment.Setuper = (*HostFootprint)(nil)
var _ experiment.Teardowner = (*HostFootprint)(nil)

// vmApproaches run their build engine in a micro-VM (Caps has no field for it).
var vmApproaches = []string{"buildkit", "buildah"}

// probeGo is replaced by the unit tests: it needs the Go toolchain and the
// approach package on disk. It returns the number of packages in
// `go list -deps ./<name>` and the size of the binary `go build ./<name>`, both on the main package of the approach (shared packages included).
var probeGo = func(e *experiment.E, name, tmp string) (deps int, binBytes int64, err error) {
	out, err := e.Exec("go-list-deps", "go", "list", "-deps", "./"+name)
	if err != nil {
		return 0, 0, err
	}
	deps = len(strings.Fields(out))
	bin := filepath.Join(tmp, name)
	if _, err = e.Exec("go-build", "go", "build", "-o", bin, "./"+name); err != nil {
		return deps, 0, err
	}
	st, err := os.Stat(bin)
	if err != nil {
		return deps, 0, err
	}
	return deps, st.Size(), nil
}

func (x *HostFootprint) Teardown(e *experiment.E) {
	cleanArtifacts()
	x.base.Teardown(e)
}

// Run records requirements and measures. It is information: PASS with the
// measures, Partial when a daemon or a micro-VM is required.
func (x *HostFootprint) Run(e *experiment.E) {
	b := builder.Current()
	c := b.Caps()
	usesVM := slices.Contains(vmApproaches, b.Name())
	e.Log("approach=%s daemon=%t micro-vm=%t", b.Name(), c.NeedsDaemon, usesVM)
	switch {
	case c.NeedsDaemon && usesVM:
		e.Partial("requirements", "needs a daemon (inside a micro-VM): a micro-VM tool and its image must be available")
	case c.NeedsDaemon:
		e.Partial("requirements", "needs a daemon on the host (for example Docker/OrbStack)")
	case usesVM:
		e.Partial("requirements", "needs a micro-VM")
	default:
		e.Step("requirements", func() error { return nil })
	}

	var found []string
	for _, bin := range []string{"docker", "msb", "buildctl", "buildkitd", "buildah"} {
		if _, err := exec.LookPath(bin); err == nil {
			found = append(found, bin)
		}
	}
	e.Log("binaries in PATH: %v", found)

	e.Step("go-footprint", func() error {
		dir, err := x.mkdir()
		if err != nil {
			return err
		}
		deps, size, err := probeGo(e, b.Name(), dir)
		if err != nil {
			return err
		}
		e.Measure("go-deps", float64(deps), "packages")
		e.Measure("binary-size", float64(size)/(1<<20), "MiB")
		return nil
	})
}
