package diagnostic

import (
	"context"
	"os"
	"os/exec"
	"strings"

	"la-boiste/internal/config"
)

// Host is what the checks read on the machine that runs la-boiste. Tests give
// a fake one, so that a check does not depend on the machine.
type Host interface {
	// Exists reports whether a path exists. The path is absolute.
	Exists(path string) bool
	// LookupEnv reads an environment variable, as os.LookupEnv does.
	LookupEnv(name string) (string, bool)
	// Output runs a program and returns its standard output, as
	// exec.CommandContext(ctx, name, args...).Output does.
	Output(ctx context.Context, name string, args ...string) ([]byte, error)
	// LookPath finds a program in the PATH, as exec.LookPath does.
	LookPath(file string) (string, error)
}

// Local is the Host that runs this process.
type Local struct{}

// Exists reports whether path exists.
func (Local) Exists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

// LookupEnv calls os.LookupEnv.
func (Local) LookupEnv(name string) (string, bool) { return os.LookupEnv(name) }

// Output runs the program and returns its standard output.
func (Local) Output(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).Output()
}

// LookPath calls exec.LookPath.
func (Local) LookPath(file string) (string, error) { return exec.LookPath(file) }

// Tools checks the programs that la-boiste needs on the Host: msb runs the
// MicroVMs, so it must be there; ssh and git are only needed by some commands.
func Tools(ctx context.Context, host Host) Check {
	out, err := host.Output(ctx, "msb", "--version")
	if err != nil {
		return Check{Name: "Host", Status: Failed, Detail: "msb is not installed (la-boiste needs it to run MicroVMs)"}
	}

	msb := "msb"
	if fields := strings.Fields(string(out)); len(fields) > 0 {
		msb += " " + strings.TrimPrefix(fields[len(fields)-1], "v")
	}

	found := []string{msb}

	for _, tool := range []string{"ssh", "git"} {
		if _, err := host.LookPath(tool); err != nil {
			return Check{Name: "Host", Status: Warning, Detail: tool + " is not installed"}
		}

		found = append(found, tool)
	}

	return Check{Name: "Host", Status: Passed, Detail: strings.Join(found, ", ")}
}

// expand returns the path on the Host of a path of the configuration: "~/" is
// the home folder. When the home folder is unknown, the path stays as it is.
func expand(path string) string {
	if p, err := config.HostPath(path); err == nil {
		return p
	}

	return path
}
