package image

import "fmt"

// installGoose installs the release binary of goose from GitHub (glibc,
// the architecture of the guest: uname -m gives aarch64 or x86_64, the words
// of the release names) in ~/.local/bin of the agent.
func installGoose(r *install) {
	r.cmds = append(r.cmds, fmt.Sprintf("mkdir -p %[1]s/.local/bin && curl -fsSL https://github.com/block/goose/releases/latest/download/goose-$(uname -m)-unknown-linux-gnu.tar.bz2 | tar -xj -C %[1]s/.local/bin && chown -R agent:agent %[1]s/.local", home))
}
