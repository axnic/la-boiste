package sandbox

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/msb"
)

// Mounts maps the mounts of a machine (the sandbox or an MCP server) to msb, by
// path in the MicroVM. A dir or disk mount is the volume "<env>_<volume>";
// owner, when set, owns the dir volumes under the home of the agent. A file
// mount binds one Host file.
func Mounts(env string, w config.Workload, owner *msb.Owner) (map[string]msb.Mount, error) {
	out := map[string]msb.Mount{}

	for path, v := range w.Mounts {
		if v.Kind == "file" {
			p, err := config.HostPath(v.Path)
			if err != nil {
				return nil, fmt.Errorf("mount %s: %w", path, err)
			}
			// msb refuses a path through a symlink (/var on macOS).
			resolved, err := filepath.EvalSymlinks(p)
			if err != nil {
				return nil, fmt.Errorf("mount %s: %w", path, err)
			}

			out[path] = msb.Mount{Bind: resolved, Readonly: v.Mode != "rw"}

			continue
		}

		m := msb.Mount{Volume: env + "_" + v.Name, IsDisk: v.Kind == "disk", Readonly: v.Mode == "ro"}
		if m.IsDisk {
			size, err := config.MiB(v.Size)
			if err != nil {
				return nil, fmt.Errorf("mount %s: %w", path, err)
			}

			m.SizeMiB = size
		} else if config.InAgentHome(path) {
			m.Owner = owner
		}

		out[path] = m
	}

	return out, nil
}

// Secrets reads the values of the secrets on the Host. The real value goes to
// msb only: the MicroVM gets a placeholder (msb.Placeholder), and msb puts the
// value in the HTTP headers of the requests to the "sendTo" hosts.
//
// An error names the variable, never a value.
func Secrets(m map[string]config.Secret, run config.Runner) ([]msb.Secret, error) {
	var out []msb.Secret

	for _, name := range slices.Sorted(maps.Keys(m)) {
		s := m[name]

		v, err := s.From.Read(run)
		if err != nil {
			return nil, fmt.Errorf("secret %s: %w", name, err)
		}

		if v == "" {
			return nil, fmt.Errorf("secret %s: the source gives an empty value", name)
		}

		out = append(out, msb.Secret{Name: name, Value: v, SendTo: s.SendTo})
	}

	return out, nil
}
