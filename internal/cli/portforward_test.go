package cli

import (
	"slices"
	"strings"
	"testing"
)

func TestForwards(t *testing.T) {
	got, _, err := forwards([]string{"5173", "8080:80"})
	want := []string{
		"-N", "-o", "ExitOnForwardFailure=yes",
		"-L", "localhost:5173:localhost:5173", "-L", "localhost:8080:localhost:80",
	}

	if err != nil || !slices.Equal(got, want) {
		t.Errorf("forwards = %q, %v; want %q", got, err, want)
	}

	for _, bad := range [][]string{nil, {"0"}, {"70000"}, {"80:"}, {":80"}, {"1:2:3"}, {"web"}} {
		if _, _, err := forwards(bad); err == nil {
			t.Errorf("forwards(%q): no error", bad)
		}
	}
}

func TestParseNetstat(t *testing.T) {
	got := parseNetstat(`Active Internet connections (only servers)
Proto Recv-Q Send-Q Local Address           Foreign Address         State       PID/Program name
tcp        0      0 127.0.0.1:6800          0.0.0.0:*               LISTEN      1072/node
tcp        0      0 127.0.0.1:5000          0.0.0.0:*               LISTEN      -
tcp        0      0 10.0.0.2:9000           0.0.0.0:*               LISTEN      7/x
tcp        0      0 :::3000                 :::*                    LISTEN      -
tcp        0      0 0.0.0.0:3000            0.0.0.0:*               LISTEN      42/next server
` + "tcp 0 0 127.0.0.1:7000 0.0.0.0:* LISTEN 8/\x1b$(x)\n")
	want := []listener{{3000, "next server (pid 42)"}, {5000, "-"}, {6800, "node (pid 1072)"}, {7000, "???x? (pid 8)"}}

	if !slices.Equal(got, want) {
		t.Errorf("parseNetstat = %v; want %v", got, want)
	}
}

func TestOpenForwards(t *testing.T) {
	ps := `  10 ssh -F /s/a/ssh_config a -N -o ExitOnForwardFailure=yes -L localhost:8080:localhost:80 -L localhost:5432:localhost:5432
  11 /usr/bin/ssh -F /s/b/ssh_config b -NL 3000:localhost:3000
  12 ssh -F /s/a/ssh_config a -- ls -L x:y:z
  13 ssh -L 1:localhost:1 elsewhere
`
	got := openForwards(ps, map[string]string{"a": "/s/a/ssh_config", "b": "/s/b/ssh_config"})
	want := []string{"a\tlocalhost:8080\t80\t10", "a\tlocalhost:5432\t5432\t10", "b\tlocalhost:3000\t3000\t11"}

	if !slices.Equal(got, want) {
		t.Errorf("openForwards = %q; want %q", got, want)
	}
}

// A sandbox can have the name of a subcommand: a port after it says so.
func TestPortForwardSubcommandName(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	for _, name := range []string{"list", "ls", "find"} {
		var stdout, stderr strings.Builder

		Main([]string{"port-forward", name, "80", "443"}, strings.NewReader(""), &stdout, &stderr)

		if want := "no sandbox named '" + name + "'"; !strings.Contains(stderr.String(), want) {
			t.Errorf("port-forward %s 80 443: %q; want %q", name, stderr.String(), want)
		}
	}
}

func TestPortCandidates(t *testing.T) {
	found := []listener{{5173, "node (pid 1)"}, {6800, "-"}}

	for _, tt := range []struct {
		given      []string
		toComplete string
		want       []string
	}{
		{nil, "", []string{"5173:5173\tnode (pid 1)", "6800:6800\t-"}},
		{[]string{"8080:5173"}, "", []string{"6800:6800\t-"}},
		{[]string{"6800"}, "80:", []string{"80:5173\tnode (pid 1)"}},
	} {
		if got := portCandidates(found, tt.given, tt.toComplete); !slices.Equal(got, tt.want) {
			t.Errorf("portCandidates(%q, %q) = %q; want %q", tt.given, tt.toComplete, got, tt.want)
		}
	}
}
