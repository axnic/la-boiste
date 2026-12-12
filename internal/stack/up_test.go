package stack

import (
	"golang.org/x/text/message"

	"github.com/axnic/boiste/internal/i18n"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestStartBuildsAgent(t *testing.T) {
	r := &rec{}
	c := fixture(t, r)

	if err := c.Start(); err != nil {
		t.Fatal(err)
	}

	want := []string{dockerBin + " compose -f " + c.Compose.File + " up -d --build agent-sandbox registry"}
	if !slices.Equal(r.calls, want) {
		t.Errorf("calls = %q, want %q", r.calls, want)
	}

	if _, err := os.Stat(filepath.Join(c.State, "share")); err != nil {
		t.Errorf("share dir not created: %v", err)
	}
}

// vmcp is a compose service only when the config allows it (VMCP) and there are backends.
func TestStartStartsVMCPOnlyWithBackends(t *testing.T) {
	cases := []struct {
		name     string
		vmcp     bool // the compose project has a vmcp service
		backends bool // state/vmcp/vmcp.yaml exists
		want     string
	}{
		{"backends, vMCP not a service yet", false, true, "agent-sandbox registry"},
		{"no backends, no vMCP", true, false, "agent-sandbox registry"},
		{"backends and service", true, true, "agent-sandbox registry vmcp"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := &rec{}
			c := fixture(t, r)
			c.VMCP = tc.vmcp

			if tc.backends {
				writeVMCPYaml(t, c.State)
			}

			if err := c.Start(); err != nil {
				t.Fatal(err)
			}

			want := dockerBin + " compose -f " + c.Compose.File + " up -d --build " + tc.want
			if len(r.calls) != 1 || r.calls[0] != want {
				t.Errorf("calls = %q, want [%q]", r.calls, want)
			}
		})
	}
}

func TestCheckStateRefusesRelative(t *testing.T) {
	c := fixture(t, &rec{})

	c.State = "state"
	if err := c.CheckState(frP()); err == nil {
		t.Fatal("CheckState accepted a relative state dir")
	}

	c.State = t.TempDir()
	if err := c.CheckState(frP()); err != nil {
		t.Errorf("CheckState refused an absolute state dir: %v", err)
	}
}

// frP is the printer of the tests: the default language, French.
func frP() *message.Printer {
	return i18n.Printer(func(string) string { return "" })
}
