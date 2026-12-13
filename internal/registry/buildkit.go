package registry

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/axnic/la-boiste/internal/store"
)

// BuildKitListen is the zot address BuildKit reaches, on the compose network. It is plain HTTP.
const BuildKitListen = "registry:5000"

// BuildKitConfig returns the buildkitd.toml for cfg. Each host that declares a prefix is a mirror: BuildKit asks
// registry:5000/<host>/<path> first, and zot serves what its sync rules cover (see ZotConfig). A request zot does not
// answer falls back to the origin host, so a prefix left out costs the cache, not the build.
func BuildKitConfig(cfg Config) []byte {
	var hosts []string
	for _, r := range cfg.Registries {
		if len(r.Prefixes) > 0 && !slices.Contains(hosts, r.Host) {
			hosts = append(hosts, r.Host)
		}
	}
	slices.Sort(hosts)

	var b strings.Builder
	for _, h := range hosts {
		fmt.Fprintf(&b, "[registry.%q]\n  mirrors = [%q]\n\n", h, BuildKitListen+"/"+h)
	}

	fmt.Fprintf(&b, "[registry.%q]\n  http = true\n", BuildKitListen)

	return []byte(b.String())
}

// WriteBuildKitFile writes dir/buildkitd.toml for cfg. The directory is mounted in the BuildKit container, not the file:
// an atomic rewrite replaces the inode, and a mounted file would keep the old one.
func WriteBuildKitFile(dir string, cfg Config) error {
	if err := store.EnsureDir(dir, 0o755); err != nil {
		return err
	}

	return store.WriteAtomicNoBak(filepath.Join(dir, "buildkitd.toml"), BuildKitConfig(cfg), 0o644)
}
