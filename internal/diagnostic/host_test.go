package diagnostic

import (
	"context"
	"os"
	"testing"
)

// fakeHost is a Host with a fixed set of files and variables.
type fakeHost struct {
	files map[string]bool
	env   map[string]string
	tools map[string]string // the programs in the PATH, and the output of their --version
}

func (h fakeHost) Exists(path string) bool { return h.files[path] }

func (h fakeHost) LookupEnv(name string) (string, bool) {
	v, ok := h.env[name]

	return v, ok
}

func (h fakeHost) Output(_ context.Context, name string, _ ...string) ([]byte, error) {
	out, ok := h.tools[name]
	if !ok {
		return nil, os.ErrNotExist
	}

	return []byte(out), nil
}

func (h fakeHost) LookPath(file string) (string, error) {
	if _, ok := h.tools[file]; !ok {
		return "", os.ErrNotExist
	}

	return "/bin/" + file, nil
}

func TestTools(t *testing.T) {
	all := map[string]string{"msb": "msb v0.8.5\n", "ssh": "", "git": ""}
	for _, tt := range []struct {
		name   string
		tools  map[string]string
		status Status
		detail string
	}{
		{"all installed", all, Passed, "msb 0.8.5, ssh, git"},
		{"no msb", map[string]string{"ssh": "", "git": ""}, Failed, "msb is not installed (la-boiste needs it to run MicroVMs)"},
		{"no git", map[string]string{"msb": "msb 1.0", "ssh": ""}, Warning, "git is not installed"},
		{"empty version", map[string]string{"msb": "", "ssh": "", "git": ""}, Passed, "msb, ssh, git"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := Tools(t.Context(), fakeHost{tools: tt.tools})
			if c.Result() != tt.status || c.Detail != tt.detail {
				t.Errorf("Tools = %v %q; want %v %q", c.Result(), c.Detail, tt.status, tt.detail)
			}
		})
	}
}
