package image

import "fmt"

// installGoose installs the release binary of goose from GitHub (glibc,
// arm64) in ~/.local/bin of the agent.
func installGoose(r *install) {
	r.cmds = append(r.cmds, fmt.Sprintf("mkdir -p %[1]s/.local/bin && curl -fsSL https://github.com/block/goose/releases/latest/download/goose-aarch64-unknown-linux-gnu.tar.bz2 | tar -xj -C %[1]s/.local/bin && chown -R agent:agent %[1]s/.local", home))
}
