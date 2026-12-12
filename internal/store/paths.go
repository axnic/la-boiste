package store

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/text/message"

	"github.com/axnic/boiste/internal/i18n"
)

// Paths are the places the CLI reads and writes. ResolvePaths creates none of them.
type Paths struct {
	Root, ConfigDir, MCP, RegConfig, ZotDir, BuildKitDir, CredsDir string
	State, Share, VMCPDir, VMCPYaml                                string
	SupervisorLog, SSHBlock                                        string
	CACert, CAKey                                                  string
}

// ResolvePaths returns the paths for env, home and the binary exe. Without BOISTE_ROOT, the repository is the
// first directory above exe holding compose.yaml.
func ResolvePaths(env Env, home, exe string) (Paths, error) {
	root := env.Getenv("BOISTE_ROOT")
	if root == "" {
		var err error
		// In the agent-sandbox there is no repository above the binary, and the banner must still run: no root there.
		if root, err = findRoot(printer(env), filepath.Dir(exe)); err != nil && env.Getenv("BOISTE_INSIDE") != "1" {
			return Paths{}, err
		}
	}

	configDir := filepath.Join(or(env.Getenv("XDG_CONFIG_HOME"), filepath.Join(home, ".config")), "boiste")

	state := env.Getenv("BOISTE_STATE")
	if state == "" {
		state = filepath.Join(or(env.Getenv("XDG_STATE_HOME"), filepath.Join(home, ".local", "state")), "boiste")
	}

	p := Paths{
		Root:          root,
		ConfigDir:     configDir,
		MCP:           or(env.Getenv("BOISTE_MCP_CONFIG"), filepath.Join(configDir, "mcp.json")),
		RegConfig:     or(env.Getenv("BOISTE_CONFIG"), filepath.Join(configDir, "config.json")),
		ZotDir:        or(env.Getenv("BOISTE_ZOT_DIR"), filepath.Join(configDir, "zot")),
		BuildKitDir:   or(env.Getenv("BOISTE_BUILDKIT_DIR"), filepath.Join(configDir, "buildkit")),
		CredsDir:      or(env.Getenv("BOISTE_CREDS_DIR"), filepath.Join(configDir, "creds")),
		State:         state,
		Share:         filepath.Join(state, "share"),
		VMCPDir:       filepath.Join(state, "vmcp"),
		VMCPYaml:      VMCPYaml(state),
		SupervisorLog: filepath.Join(state, "supervisor.log"),
		SSHBlock:      filepath.Join(home, ".ssh", "config.d", "boiste"),
		CACert:        filepath.Join(PKIDir(state), "ca.crt"),
		CAKey:         filepath.Join(PKIDir(state), "ca.key"),
	}

	return p, nil
}

// VMCPYaml is the vMCP config: <state>/vmcp/vmcp.yaml.
func VMCPYaml(state string) string {
	return filepath.Join(state, "vmcp", "vmcp.yaml")
}

// PKIDir is the CA of the gRPC link: <state>/run/pki, on the host only. It is not in share/, which is mounted in the
// agent-sandbox, and it is not in the repository. `mise run grpc:ca` creates it in the same place.
func PKIDir(state string) string {
	return filepath.Join(state, "run", "pki")
}

// printer is the printer of env, French when the environment has none.
func printer(env Env) *message.Printer {
	if env.P == nil {
		return i18n.Default()
	}

	return env.P
}

// findRoot returns the first directory from dir upwards that holds compose.yaml.
func findRoot(p *message.Printer, dir string) (string, error) {
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "compose.yaml")); err == nil {
			return d, nil
		}

		if filepath.Dir(d) == d {
			return "", fmt.Errorf("%s", p.Sprintf("boiste repository not found (no compose.yaml above %s): set BOISTE_ROOT", dir))
		}
	}
}

// or returns v, or fallback when v is empty.
func or(v, fallback string) string {
	if v != "" {
		return v
	}

	return fallback
}
