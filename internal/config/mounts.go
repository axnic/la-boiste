package config

import (
	"fmt"
	"path/filepath"
	"strings"

	ms "github.com/superradcompany/microsandbox/sdk/go"
)

// InAgentHome tells if a mount path is a directory of the agent user.
func InAgentHome(path string) bool { return strings.HasPrefix(path, "/home/agent/") }

// MsbMounts maps the mounts of a machine to msb, by path in the MicroVM. A dir
// or disk mount is the volume "<env>_<volume>"; owner, when set, owns the dir
// volumes under the home of the agent. A file mount binds one Host file.
func (w Workload) MsbMounts(env string, owner *ms.MountOwner) (map[string]ms.MountConfig, error) {
	out := map[string]ms.MountConfig{}
	for path, v := range w.Mounts {
		switch v.Kind {
		case "file":
			p, err := HostPath(v.Path)
			if err != nil {
				return nil, fmt.Errorf("mount %s: %w", path, err)
			}
			// msb refuses a path through a symlink (/var on macOS).
			real, err := filepath.EvalSymlinks(p)
			if err != nil {
				return nil, fmt.Errorf("mount %s: %w", path, err)
			}
			out[path] = ms.Mount.Bind(real, ms.MountOptions{Readonly: v.Mode != "rw"})
		default:
			kind, size := ms.VolumeKindDir, uint32(0)
			if v.Kind == "disk" {
				kind = ms.VolumeKindDisk
				var err error
				if size, err = MiB(v.Size); err != nil {
					return nil, fmt.Errorf("mount %s: %w", path, err)
				}
			}
			mo := ms.MountOptions{Readonly: v.Mode == "ro"}
			if kind == ms.VolumeKindDir && InAgentHome(path) {
				mo.Owner = owner
			}
			out[path] = ms.Mount.NamedWith(env+"_"+v.Name, mo,
				ms.NamedVolumeOptions{Mode: ms.NamedVolumeEnsureExists, Kind: kind, SizeMiB: size})
		}
	}
	return out, nil
}
