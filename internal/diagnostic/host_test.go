package diagnostic

import (
	"context"
	"os"
	"strings"
	"testing"
)

// fakeHost is a Host with a fixed set of files and variables.
type fakeHost struct {
	files map[string]bool
	env   map[string]string
	tools map[string]string // the programs in the PATH, and their output
	free  uint64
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

	return "/usr/bin/" + file, nil
}

func (h fakeHost) FreeDisk(string) (uint64, error) { return h.free, nil }

func TestDoctor(t *testing.T) {
	t.Setenv("HOME", "/home/me")

	for _, tt := range []struct {
		name         string
		goos, goarch string
		change       func(*fakeHost)
		check        string // the check that is not Passed; "" for none
		status       Status
		detail, fix  string // parts of the check
	}{
		{"ready", "darwin", "arm64", func(*fakeHost) {}, "", Passed, "", ""},
		{"Intel Mac", "darwin", "amd64", func(*fakeHost) {}, "Platform", Failed, "not supported", "Apple Silicon"},
		{"Linux", "linux", "amd64", func(h *fakeHost) { h.files["/dev/kvm"] = true }, "Platform", Warning, "not known", ""},
		{"Linux without KVM", "linux", "amd64", func(*fakeHost) {}, "Platform", Failed, "/dev/kvm is missing", "virtualization"},
		{"no msb", "darwin", "arm64", func(h *fakeHost) { delete(h.tools, "msb") }, "msb", Failed, "not installed", "--version " + testedMsb},
		{"msb not in the PATH", "darwin", "arm64", func(h *fakeHost) {
			delete(h.tools, "msb")
			h.files["/home/me/.local/bin/msb"] = true
		}, "msb", Failed, "not in the PATH", "other-installs.md#path"},
		{"msb without its runtime", "darwin", "arm64", func(h *fakeHost) {
			delete(h.files, "/home/me/.microsandbox/bin/msb")
		}, "msb", Warning, "the runtime that creates the sandboxes", "MSB_LIBKRUNFW_PATH"},
		{"msb of the same series", "darwin", "arm64", func(h *fakeHost) { h.tools["msb"] = "msb 0.8.5" }, "msb", Warning, "0.8.5: targeted", testedMsb},
		{"newer msb", "darwin", "arm64", func(h *fakeHost) { h.tools["msb"] = "msb 0.9.0" }, "msb", Warning, "not known to work", testedMsb},
		{"msb is broken", "darwin", "arm64", func(h *fakeHost) { h.tools["msb"] = "" }, "msb", Failed, "does not work", testedMsb},
		{"no ssh", "darwin", "arm64", func(h *fakeHost) { delete(h.tools, "ssh") }, "ssh", Warning, "not installed", "OpenSSH"},
		{"no git", "darwin", "arm64", func(h *fakeHost) { delete(h.tools, "git") }, "git", Warning, "not installed", "git"},
		{"git is the stub of macOS", "darwin", "arm64", func(h *fakeHost) { delete(h.tools, "xcode-select") }, "git", Warning, "developer tools", "xcode-select --install"},
		{"8 GB", "darwin", "arm64", func(h *fakeHost) { h.tools["sysctl"] = "8589934592\n" }, "Memory", Warning, "8 GB", "close"},
		{"full disk", "darwin", "arm64", func(h *fakeHost) { h.free = 3 * gib }, "Disk", Warning, "3 GB free", "system prune"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := &fakeHost{
				files: map[string]bool{"/": true, "/home/me/.microsandbox/bin/msb": true},
				tools: map[string]string{"msb": "msb v" + testedMsb + "\n", "ssh": "", "git": "", "xcode-select": "", "sysctl": "17179869184\n"},
				free:  100 * gib,
			}
			tt.change(h)

			for _, c := range Doctor(t.Context(), h, tt.goos, tt.goarch).Checks {
				if c.Name != tt.check {
					if c.Result() != Passed {
						t.Errorf("%s: %+v", c.Name, c)
					}

					continue
				}

				if c.Result() != tt.status || !strings.Contains(c.Detail, tt.detail) || !strings.Contains(c.Fix, tt.fix) {
					t.Errorf("%+v", c)
				}
			}
		})
	}
}

// The version that doctor accepts is the one of the SDK.
func TestTestedMsb(t *testing.T) {
	mod, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(mod), "microsandbox/sdk/go v"+testedMsb+"\n") {
		t.Errorf("testedMsb is %s, but go.mod has another version of the SDK", testedMsb)
	}

	page, err := os.ReadFile("../../docs/compatibility.md")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(page), "tested msb version is "+testedMsb+".") {
		t.Errorf("docs/compatibility.md does not give %s as the latest known tested msb version", testedMsb)
	}
}
