package sandbox

import (
	"strings"
	"testing"

	"la-boiste/internal/runtime/guestproto"
)

// A unix relay removes the socket of the last boot before it starts: the
// caller that waits for the socket must not see the old one, or it gives it to
// the agent user and the new socket stays root:0600.
func TestRelayStartRemovesTheOldSocket(t *testing.T) {
	unix := relayStart(guestproto.RelayUnix, "/run/lb/ssh-agent.sock", "lbguest relay-unix /run/lb/ssh-agent.sock 6000", "true", "/run/lb/relay-6000.pid", 6000)
	if !strings.Contains(unix, "rm -f '/run/lb/ssh-agent.sock'; lbguest relay-unix") {
		t.Errorf("unix relay command = %q; want rm -f of the socket just before the relay", unix)
	}

	tcp := relayStart(guestproto.RelayTCP, "127.0.0.1:5000", "lbguest relay-tcp 127.0.0.1:5000 5000", "true", "/run/lb/relay-5000.pid", 5000)
	if strings.Contains(tcp, "rm -f") {
		t.Errorf("tcp relay command = %q; want no rm", tcp)
	}
}
