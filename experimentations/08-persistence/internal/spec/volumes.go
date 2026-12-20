package spec

import (
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/errors"
)

// Volume is one entry of the field volumes. Named is empty for an owned
// volume.
type Volume struct {
	Named string `json:"named"`
	Owned bool   `json:"owned"`
	Kind  string `json:"kind"`
	Size  string `json:"size"`
}

// SizeMiB is the size in MiB (0: not set).
func (v Volume) SizeMiB() uint32 {
	if v.Size == "" {
		return 0
	}
	n, _ := strconv.Atoi(v.Size[:len(v.Size)-1])
	if strings.HasSuffix(v.Size, "G") {
		n *= 1024
	}
	return uint32(n)
}

// Reserved are the paths where the runtime writes a per-instance secret
// (proxy token, CA): no volume may be equal to, a parent of or a child of
// one of them (DESIGN section 4).
var Reserved = []string{
	"/etc/docker",
	"/etc/la-boiste",
	"/home/agent/.config/containers",
	"/usr/local/share/ca-certificates",
	"/etc/ssl/certs",
}

// ParseVolumes compiles the schema with the sources, validates the field
// volumes and checks the rules. It returns the volumes by clean path. No
// field: no volume.
func ParseVolumes(srcs ...string) (map[string]Volume, error) {
	ctx := cuecontext.New()
	v := ctx.CompileString(schema, cue.Filename("schema.cue"))
	for i, s := range srcs {
		v = v.Unify(ctx.CompileString(s, cue.Filename(fmt.Sprintf("src%d.cue", i))))
	}
	if err := v.Err(); err != nil {
		return nil, fmt.Errorf("cue: %s", errors.Details(err, nil))
	}
	vs := v.LookupPath(cue.ParsePath("volumes"))
	if !vs.Exists() {
		return nil, nil
	}
	if err := vs.Validate(cue.Concrete(true)); err != nil {
		return nil, fmt.Errorf("cue: %s", errors.Details(err, nil))
	}
	var raw map[string]Volume
	if err := vs.Decode(&raw); err != nil {
		return nil, err
	}
	if err := CheckVolumes(raw); err != nil {
		return nil, err
	}
	// The keys are clean paths (no trailing /, no . or ..): the runtime
	// mounts and compares these. CheckVolumes refuses two keys with one
	// clean path, so no entry is lost.
	out := make(map[string]Volume, len(raw))
	for p, v := range raw {
		out[path.Clean(p)] = v
	}
	return out, nil
}

// CheckVolumes applies the rules that CUE does not: clean paths compared by
// component, no conflict with a reserved path or another volume, one path
// per name, size only for a disk.
func CheckVolumes(vols map[string]Volume) error {
	var paths []string
	names := map[string]string{}
	for p, v := range vols {
		c := path.Clean(p)
		if !path.IsAbs(c) {
			return fmt.Errorf("volume %q: not an absolute path", p)
		}
		if v.Size != "" && v.Kind != "disk" {
			return fmt.Errorf("volume %q: size needs kind \"disk\"", p)
		}
		for _, r := range Reserved {
			if conflict(c, r) {
				return fmt.Errorf("volume %q: conflicts with the reserved path %s (per-instance secret)", p, r)
			}
		}
		for _, o := range paths {
			if conflict(c, o) {
				return fmt.Errorf("volume %q: nested in or equal to the volume %q", p, o)
			}
		}
		paths = append(paths, c)
		if v.Named != "" {
			if o, ok := names[v.Named]; ok {
				return fmt.Errorf("volume name %q: used by %q and %q", v.Named, o, p)
			}
			names[v.Named] = p
		}
	}
	return nil
}

// conflict: a and b are equal, or one is a parent of the other, by
// component (/etc/docker2 is not a child of /etc/docker).
func conflict(a, b string) bool {
	pa, pb := parts(a), parts(b)
	n := min(len(pa), len(pb))
	return slices.Equal(pa[:n], pb[:n])
}

func parts(p string) []string {
	if p == "/" {
		return nil
	}
	return strings.Split(strings.TrimPrefix(p, "/"), "/")
}
