package config

import (
	"fmt"
	"os"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
)

// MiseImage evaluates the managed image of the library
// (la-boiste.dev/boiste/mise) for the guest architecture arch (a GOARCH
// value) and the fields in, written as CUE or JSON. It returns the "out" value:
// the Dockerfile and the hosts of the build.
func MiseImage(arch, in string) (cue.Value, error) {
	dir, err := os.MkdirTemp("", "lb-lib-")
	if err != nil {
		return cue.Value{}, err
	}

	defer func() { _ = os.RemoveAll(dir) }()

	cfg := &load.Config{Dir: dir, ModuleRoot: dir, Overlay: libraryOverlay(dir), TagVars: hostVars(arch)}

	inst := load.Instances([]string{"la-boiste.dev/boiste/mise"}, cfg)[0]
	if inst.Err != nil {
		return cue.Value{}, inst.Err
	}

	ctx := cuecontext.New()
	lib := ctx.BuildInstance(inst)

	if err := lib.Err(); err != nil {
		return cue.Value{}, err
	}

	v := lib.LookupPath(cue.MakePath(cue.Def("Image"))).Unify(ctx.CompileString(in))
	if err := v.Validate(); err != nil {
		return cue.Value{}, fmt.Errorf("managed image: %w", err)
	}

	out := v.LookupPath(cue.ParsePath("out"))

	if err := out.Validate(cue.Concrete(true)); err != nil {
		return cue.Value{}, fmt.Errorf("managed image: %w", err)
	}

	return out, nil
}
