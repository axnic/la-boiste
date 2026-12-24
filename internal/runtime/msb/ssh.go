package msb

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// The SDK has no SSH API: these functions drive the msb command and its key
// file. They keep the format of that file inside this package.

// AuthorizeKey adds the public key in the file pubFile to the keys that the
// msb SSH server accepts.
func AuthorizeKey(ctx context.Context, pubFile string) error {
	out, err := exec.CommandContext(ctx, "msb", "ssh", "authorize", "--file", pubFile).CombinedOutput()
	if err != nil {
		return fmt.Errorf("msb ssh authorize: %w: %s", err, out)
	}

	return nil
}

// ForgetKey removes the public key pub (one authorized_keys line) from the
// keys that the msb SSH server accepts. A malformed key changes nothing.
func ForgetKey(pub []byte) error {
	fields := strings.Fields(string(pub))
	if len(fields) < 2 {
		return nil
	}

	dir := os.Getenv("MSB_HOME") // msb writes the key there too
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("find the home directory: %w", err)
		}

		dir = filepath.Join(home, ".microsandbox")
	}

	path := filepath.Join(dir, "ssh", "authorized_keys")

	authorized, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read the msb authorized keys: %w", err)
	}

	var keep []string

	for line := range strings.SplitSeq(string(authorized), "\n") {
		if !strings.Contains(line, fields[1]) { // fields[1] is the key itself
			keep = append(keep, line)
		}
	}

	if err := os.WriteFile(path, []byte(strings.Join(keep, "\n")), 0o600); err != nil {
		return fmt.Errorf("write the msb authorized keys: %w", err)
	}

	return nil
}

// SSHServeArgv is the command line that connects stdin and stdout to the SSH
// server of the MicroVM name. An SSH ProxyCommand runs it.
func SSHServeArgv(name string) []string {
	return []string{"msb", "ssh", "serve", "--stdio", name}
}
