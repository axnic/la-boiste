package msb

import (
	"context"
	"encoding/json"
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

	dir, err := home()
	if err != nil {
		return err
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

// home is the folder of msb: MSB_HOME, or ~/.microsandbox.
func home() (string, error) {
	if dir := os.Getenv("MSB_HOME"); dir != "" {
		return dir, nil
	}

	h, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find the home directory: %w", err)
	}

	return filepath.Join(h, ".microsandbox"), nil
}

// SandboxesDir is the folder where msb keeps one folder for each sandbox:
// paths.sandboxes of its config.json, or "sandboxes" in its home.
func SandboxesDir() (string, error) {
	dir, err := home()
	if err != nil {
		return "", err
	}

	b, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("read the configuration of msb: %w", err)
	}

	var config struct {
		Paths struct{ Sandboxes string }
	}

	if len(b) > 0 {
		if err := json.Unmarshal(b, &config); err != nil {
			return "", fmt.Errorf("read the configuration of msb: %w", err)
		}
	}

	if config.Paths.Sandboxes != "" {
		return config.Paths.Sandboxes, nil
	}

	return filepath.Join(dir, "sandboxes"), nil
}

// InstallHostKey copies the private key file src to the place where the msb
// SSH server of the sandbox name reads its host key, so that a rebuilt sandbox
// keeps the key of the first one. Call it after msb.Create and before the first
// connection: msb makes its own key when the file is missing, and `msb remove`
// deletes it with the sandbox folder. A missing src or an existing key changes
// nothing.
func InstallHostKey(name, src string) error {
	key, err := os.ReadFile(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}

		return fmt.Errorf("read the host key: %w", err)
	}

	dir, err := SandboxesDir()
	if err != nil {
		return err
	}

	sshDir := filepath.Join(dir, name, "ssh")
	if err := os.MkdirAll(sshDir, 0o700); err != nil {
		return fmt.Errorf("make the msb SSH folder: %w", err)
	}

	f, err := os.OpenFile(filepath.Join(sshDir, "host_ed25519"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if os.IsExist(err) {
			return nil // msb has a key already: keep it
		}

		return fmt.Errorf("write the host key: %w", err)
	}

	if _, err := f.Write(key); err != nil {
		f.Close() //nolint:errcheck // the write error comes first

		return fmt.Errorf("write the host key: %w", err)
	}

	return f.Close()
}
