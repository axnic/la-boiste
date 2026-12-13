package cli

import (
	"os"
	"strconv"

	"github.com/axnic/la-boiste/internal/i18n"
)

// Directories where the tools the CLI looks for are usually installed, and the messages shared by several commands.
const (
	homebrewBin = "/opt/homebrew/bin"
	usrBin      = "/usr/bin"
	usrLocalBin = "/usr/local/bin"
)

// sshPort is the host port of the agent-sandbox's sshd: BOISTE_SSH_PORT, else 2222 (the port compose.yaml publishes).
// A value that is not a port number is ignored.
func sshPort() int {
	if n, err := strconv.Atoi(os.Getenv("BOISTE_SSH_PORT")); err == nil && n > 0 && n < 65536 {
		return n
	}

	return 2222
}

// configReadFailed is the line shown when config.json cannot be read.
func configReadFailed() string { return i18n.Sprintf("reading config.json: invalid") }
