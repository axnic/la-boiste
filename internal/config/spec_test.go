package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHostPath(t *testing.T) {
	t.Setenv("HOME", "/h")

	for in, want := range map[string]string{"~/a/b": "/h/a/b", "/abs": "/abs", "./rel": "./rel"} {
		if got, err := HostPath(in); err != nil || got != want {
			t.Errorf("%s: %q %v", in, got, err)
		}
	}

	t.Setenv("HOME", "")

	if _, err := HostPath("~/a"); err == nil {
		t.Error("no home folder: error expected")
	}
}

// A file mount binds a file of the Host, or a symlink to it; never a folder.
func TestHostFile(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv("HOME", dir)

	if err := os.WriteFile(filepath.Join(dir, "f"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.Mkdir(filepath.Join(dir, "d"), 0o700); err != nil {
		t.Fatal(err)
	}

	for _, l := range []string{"f", "d"} {
		if err := os.Symlink(filepath.Join(dir, l), filepath.Join(dir, "to-"+l)); err != nil {
			t.Fatal(err)
		}
	}

	for _, tt := range []struct {
		name, path, want string
		dir, fails       bool
	}{
		{name: "file", path: "~/f", want: filepath.Join(dir, "f")},
		{name: "symlink to a file", path: "~/to-f", want: filepath.Join(dir, "f")},
		{name: "folder", path: "~/d", dir: true, fails: true},
		{name: "symlink to a folder", path: "~/to-d", dir: true, fails: true},
		{name: "missing", path: "~/nope", fails: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := HostFile(tt.path)
			if (err != nil) != tt.fails || errors.Is(err, ErrHostDir) != tt.dir || got != tt.want {
				t.Fatalf("HostFile(%q) = %q, %v", tt.path, got, err)
			}

			if tt.dir && err.Error() != tt.path+" is a directory; only a file of the Host can be mounted" {
				t.Errorf("message: %v", err)
			}
		})
	}
}

func TestNoRunnerRefuses(t *testing.T) {
	if _, err := (Source{Command: "echo hi"}).Read(nil); err == nil {
		t.Error("a command ran with no runner")
	}
}

func TestReadEnv(t *testing.T) {
	t.Setenv("LB_T_ENV", "e")

	w := Workload{Env: map[string]Value{"A": {Literal: "l"}, "B": {From: &Source{Env: "LB_T_ENV"}}}}
	if m, err := w.ReadEnv(nil); err != nil || m["A"] != "l" || m["B"] != "e" {
		t.Errorf("%v %v", m, err)
	}

	w.Env["C"] = Value{From: &Source{Command: "echo x"}}
	if _, err := w.ReadEnv(nil); err == nil || !strings.Contains(err.Error(), "env C") {
		t.Errorf("err = %v", err)
	}
}

func TestMCPServerSignature(t *testing.T) {
	a := MCPServer{Port: 80, Command: "x", Workload: Workload{AllowOutbound: []string{"a.example.com"}}}

	same := MCPServer{Port: 80, Command: "x", Workload: Workload{AllowOutbound: []string{"a.example.com"}}}
	if a.Signature() != same.Signature() {
		t.Error("equal servers, different signatures")
	}

	for name, mod := range map[string]func(*MCPServer){
		"port":    func(m *MCPServer) { m.Port = 81 },
		"command": func(m *MCPServer) { m.Command = "y" },
		"allow":   func(m *MCPServer) { m.AllowOutbound = []string{"b.example.com"} },
		"image":   func(m *MCPServer) { m.Image.Ref = "img" },
	} {
		b := same
		mod(&b)

		if a.Signature() == b.Signature() {
			t.Errorf("%s changed, signature did not", name)
		}
	}
}

// Read gives the value of each kind of source, and an error that names a
// variable that is not set.
func TestSourceRead(t *testing.T) {
	file := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(file, []byte("from-file\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("LB_T_SET", "from-env")
	os.Unsetenv("LB_T_UNSET") //nolint:errcheck // not set before

	echo := func(cmd string) (string, error) { return "ran " + cmd, nil }

	tests := []struct {
		name    string
		source  Source
		want    string
		wantErr string
	}{
		{name: "env", source: Source{Env: "LB_T_SET"}, want: "from-env"},
		{name: "env not set", source: Source{Env: "LB_T_UNSET"}, wantErr: "environment variable LB_T_UNSET is not set"},
		{name: "file, end of line trimmed", source: Source{File: file}, want: "from-file"},
		{name: "missing file", source: Source{File: file + ".gone"}, wantErr: "no such file"},
		{name: "command through the runner", source: Source{Command: "x"}, want: "ran x"},
		{name: "empty", source: Source{}, wantErr: "empty source"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.source.Read(echo)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("Read = %q, %v; want an error with %q", got, err, tt.wantErr)
				}

				return
			}

			if err != nil || got != tt.want {
				t.Errorf("Read = %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

// The hash of the sandbox changes with what msb applies at creation, and only
// with it: an MCP server does not recreate the sandbox.
func TestSandboxHash(t *testing.T) {
	t.Parallel()

	base := func() *Spec {
		s := &Spec{Name: "demo", AllowOutbound: []string{"a.example.com"}}
		s.Sandbox.Image.Ref = "alpine"

		return s
	}
	hash := base().SandboxHash()

	tests := []struct {
		name    string
		change  func(*Spec)
		changed bool
	}{
		{"image", func(s *Spec) { s.Sandbox.Image.Ref = "debian" }, true},
		{"network", func(s *Spec) { s.Sandbox.AllowOutbound = []string{"b.example.com"} }, true},
		{"memory", func(s *Spec) { s.Sandbox.Resources.Memory = "2G" }, true},
		{"volume", func(s *Spec) { s.Volumes = map[string]Volume{"data": {Kind: "dir"}} }, true},
		{"env source", func(s *Spec) { s.Sandbox.Env = map[string]Value{"A": {Literal: "x"}} }, true},
		{"MCP server", func(s *Spec) { s.Toolset.MCP.Servers = map[string]MCPServer{"git": {Port: 80}} }, false},
		{"registry", func(s *Spec) { s.Toolset.Registries = map[string]Registry{"ghcr.io": {Username: "me"}} }, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := base()
			tt.change(s)

			if got := s.SandboxHash() != hash; got != tt.changed {
				t.Errorf("hash changed %v, want %v", got, tt.changed)
			}
		})
	}
}

func TestMiB(t *testing.T) {
	t.Parallel()

	tests := []struct {
		size    string
		want    uint32
		wantErr bool
	}{
		{"512M", 512, false},
		{"3G", 3072, false},
		{"64", 64, false},
		{"", 0, true},
		{"G", 0, true},
		{"1.5G", 0, true},
		{"-1M", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.size, func(t *testing.T) {
			t.Parallel()

			got, err := MiB(tt.size)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("MiB(%q) = %d, %v; want %d, error %v", tt.size, got, err, tt.want, tt.wantErr)
			}
		})
	}
}
