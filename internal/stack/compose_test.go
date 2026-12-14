package stack

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// The argv builders are pure: they are checked here without a daemon.

const composeFile = "/repo/compose.yaml"

func newCompose() Compose {
	return Compose{Bin: "/usr/local/bin/docker", File: composeFile}
}

func checkArgv(t *testing.T, got, want []string) {
	t.Helper()

	if !reflect.DeepEqual(got, want) {
		t.Errorf("argv = %q\nwant    %q", got, want)
	}
}

func TestUpArgv(t *testing.T) {
	c := newCompose()
	checkArgv(t, c.UpArgv(UpOpts{}),
		[]string{"compose", "-f", composeFile, "up", "-d"})
	checkArgv(t, c.UpArgv(UpOpts{Build: true}, AgentSandbox),
		[]string{"compose", "-f", composeFile, "up", "-d", "--build", "agent-sandbox"})
	checkArgv(t, c.UpArgv(UpOpts{ForceRecreate: true}, AgentSandbox, "vmcp"),
		[]string{"compose", "-f", composeFile, "up", "-d", "--force-recreate", "agent-sandbox", "vmcp"})
	checkArgv(t, c.UpArgv(UpOpts{Build: true, ForceRecreate: true}, AgentSandbox),
		[]string{"compose", "-f", composeFile, "up", "-d", "--build", "--force-recreate", "agent-sandbox"})
}

func TestStopArgv(t *testing.T) {
	checkArgv(t, newCompose().StopArgv(AgentSandbox, "vmcp"),
		[]string{"compose", "-f", composeFile, "stop", "agent-sandbox", "vmcp"})
}

func TestExecArgvNoTTY(t *testing.T) {
	checkArgv(t, newCompose().ExecArgvNoTTY("la-boiste"),
		[]string{"compose", "-f", composeFile, "exec", "-T", "agent-sandbox", "la-boiste"})
}

func TestExecTimeout5s(t *testing.T) {
	c := newCompose()

	cmd := c.execCmd("la-boiste")
	if cmd.Timeout != 5*time.Second {
		t.Errorf("timeout = %s, want 5s (an expired probe counts as active)", cmd.Timeout)
	}

	if cmd.Name != c.Bin {
		t.Errorf("name = %q, want the absolute docker path %q", cmd.Name, c.Bin)
	}

	checkArgv(t, cmd.Args, c.ExecArgvNoTTY("la-boiste"))
}

func TestPSParsesJSONLines(t *testing.T) {
	out := `{"ID":"1a2b","Service":"vmcp","State":"running","StartedAt":"2026-12-05T08:00:00Z"}
{"ID":"3c4d","Service":"agent-sandbox","State":"running","StartedAt":"2026-12-05T09:30:15.123456789Z"}
`

	got, err := parsePS(out, AgentSandbox)
	if err != nil {
		t.Fatal(err)
	}

	if got == nil || got.ID != "3c4d" || got.State != "running" {
		t.Fatalf("container = %+v, want the agent-sandbox line", got)
	}

	want := time.Date(2026, 12, 5, 9, 30, 15, 123456789, time.UTC)
	if !got.StartedAt.Equal(want) {
		t.Errorf("StartedAt = %s, want %s", got.StartedAt, want)
	}

	if got, err := parsePS(out, "buildkit"); err != nil || got != nil {
		t.Errorf("unknown service = %+v, %v; want nil, nil", got, err)
	}

	if got, err := parsePS("", AgentSandbox); err != nil || got != nil {
		t.Errorf("empty output = %+v, %v; want nil, nil", got, err)
	}

	if _, err := parsePS("not json", AgentSandbox); err == nil {
		t.Error("a line that is not JSON must be an error")
	}

	checkArgv(t, newCompose().PSArgv(AgentSandbox),
		[]string{"compose", "-f", composeFile, "ps", "--format", "json", "agent-sandbox"})
}

func TestRunOnceNetworkAndReadOnlyMount(t *testing.T) {
	got := RunOnceArgv(RunOpts{
		Image:   "curl:8",
		Network: "boiste_default",
		Mounts:  []Mount{{Src: "/h/vmcp.yaml", Dst: "/etc/vmcp.yaml"}, {Src: "/h/ca.pem", Dst: "/etc/ca.pem"}},
	}, "curl", "-s", "http://vmcp:4483/health")
	checkArgv(t, got, []string{
		"run", "--rm", "--network", "boiste_default",
		"-v", "/h/vmcp.yaml:/etc/vmcp.yaml:ro",
		"-v", "/h/ca.pem:/etc/ca.pem:ro",
		"curl:8", "curl", "-s", "http://vmcp:4483/health",
	})
}

// A compose.override.yaml beside the project file is passed to compose after it, as compose reads it by default; without
// one the argv is the plain `compose -f file`.
func TestComposeArgvReadsTheOverrideBesideTheFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "compose.yaml")
	c := Compose{Bin: "/usr/bin/docker", File: file}

	if got, want := c.Argv("ps"), []string{"compose", "-f", file, "ps"}; !reflect.DeepEqual(got, want) {
		t.Errorf("without an override: %v, want %v", got, want)
	}

	override := filepath.Join(dir, "compose.override.yaml")
	if err := os.WriteFile(override, []byte("services: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if got, want := c.Argv("ps"), []string{"compose", "-f", file, "-f", override, "ps"}; !reflect.DeepEqual(got, want) {
		t.Errorf("with an override: %v, want %v", got, want)
	}
}
