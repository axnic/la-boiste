// Package secrets maps the secrets and the env of a machine (the sandbox or an
// MCP server) to msb options. The real value of a secret goes to msb only: the
// MicroVM gets a placeholder, and msb puts the value into the HTTP headers of
// the requests to the "sendTo" hosts (TLS interception reads the headers).
//
// Nothing here logs or returns a value: errors name the variable only.
package secrets

import (
	"fmt"
	"path/filepath"
	"sort"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	"la-boiste/internal/config"
)

// Entries reads the values on the Host and returns the msb secrets.
//
// The placeholder is "LB_PH_<NAME>": the default one holds a "$", and a client
// that encodes it as %24 breaks the substitution (experiment 05).
func Entries(m map[string]config.Secret, run config.Runner) ([]ms.SecretEntry, error) {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []ms.SecretEntry
	for _, n := range names {
		s := m[n]
		v, err := s.From.Read(run)
		if err != nil {
			return nil, fmt.Errorf("secret %s: %w", n, err)
		}
		if v == "" {
			return nil, fmt.Errorf("secret %s: the source gives an empty value", n)
		}
		out = append(out, ms.Secret.Env(n, v, ms.SecretEnvOptions{Allow: s.SendTo, Placeholder: "LB_PH_" + n}))
	}
	return out, nil
}

// Env reads the values of "env" on the Host. They enter the MicroVM in clear,
// by design.
func Env(m map[string]config.Value, run config.Runner) (map[string]string, error) {
	out := make(map[string]string, len(m))
	for k, val := range m {
		v, err := val.Read(run)
		if err != nil {
			return nil, fmt.Errorf("env %s: %w", k, err)
		}
		out[k] = v
	}
	return out, nil
}

// Mounts maps the mounts of a machine, by path in the MicroVM. A dir or disk
// mount is the volume "<env>_<volume>". A file mount binds one Host file.
func Mounts(env string, m map[string]config.Volume) (map[string]ms.MountConfig, error) {
	out := map[string]ms.MountConfig{}
	for path, v := range m {
		ro := ms.MountOptions{Readonly: v.Mode != "rw"}
		switch v.Kind {
		case "file":
			p, err := config.HostPath(v.Path)
			if err != nil {
				return nil, fmt.Errorf("mount %s: %w", path, err)
			}
			// msb refuses a path through a symlink (/var on macOS).
			real, err := filepath.EvalSymlinks(p)
			if err != nil {
				return nil, fmt.Errorf("mount %s: %w", path, err)
			}
			out[path] = ms.Mount.Bind(real, ro)
		default:
			kind, size := ms.VolumeKindDir, uint32(0)
			if v.Kind == "disk" {
				kind = ms.VolumeKindDisk
				var err error
				if size, err = config.MiB(v.Size); err != nil {
					return nil, fmt.Errorf("mount %s: %w", path, err)
				}
			}
			out[path] = ms.Mount.NamedWith(env+"_"+v.Name, ms.MountOptions{Readonly: v.Mode == "ro"},
				ms.NamedVolumeOptions{Mode: ms.NamedVolumeEnsureExists, Kind: kind, SizeMiB: size})
		}
	}
	return out, nil
}
