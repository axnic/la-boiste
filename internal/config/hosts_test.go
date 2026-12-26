package config

import (
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
)

// The package hosts lists every product: a new product with no line there is
// an error.
func TestHostsList(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	pkg := func(name string) cue.Value {
		inst := load.Instances([]string{"la-boiste.dev/boiste/mise/" + name}, &load.Config{Dir: dir, ModuleRoot: dir, Overlay: libraryOverlay(dir)})[0]
		if inst.Err != nil {
			t.Fatal(inst.Err)
		}

		return cuecontext.New().BuildInstance(inst)
	}

	all := pkg("hosts")
	if _, err := all.MarshalJSON(); err != nil {
		t.Fatal(err)
	}

	for _, group := range []string{"agentic", "lang", "scm"} {
		found := 0

		var walk func(v cue.Value)

		walk = func(v cue.Value) {
			for it, _ := v.Fields(); it.Next(); { // a value with no field ends the walk
				p := it.Value()
				if p.LookupPath(cue.ParsePath("outbounds")).Exists() || p.LookupPath(cue.ParsePath("buildOutbounds")).Exists() {
					found++

					if name := it.Selector().Unquoted(); !all.LookupPath(cue.MakePath(cue.Str(group), cue.Str(name))).Exists() {
						t.Errorf("hosts.cue: %s.%s is missing", group, name)
					}

					walk(p) // node.pnpm
				}
			}
		}

		walk(pkg(group))

		if found == 0 {
			t.Errorf("no product in %s", group)
		}
	}
}
