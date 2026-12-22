package lab

import (
	"errors"
	"os"
	"testing"
)

func TestOptionsValidate(t *testing.T) {
	ok := Options{Name: "lb-t1-a", Mounts: []Mount{{Source: "/tmp", Target: "/data"}, {Source: "lb-t1-v", Target: "/v", Named: true}}}
	cases := []struct {
		name string
		mod  func(*Options)
		bad  bool
	}{
		{"valid", func(*Options) {}, false},
		{"no prefix", func(o *Options) { o.Name = "t1-a" }, true},
		{"relative target", func(o *Options) { o.Mounts = []Mount{{Source: "/tmp", Target: "data"}} }, true},
		{"named without prefix", func(o *Options) { o.Mounts = []Mount{{Source: "v", Target: "/v", Named: true}} }, true},
		{"max memory", func(o *Options) { o.MaxMemoryMiB = 8192 }, true},
		{"vsock", func(o *Options) { o.Vsock = []Vsock{{HostSocket: "/tmp/a.sock", Port: 5000}} }, true},
		{"no network and allow", func(o *Options) { o.NoNetwork, o.AllowOnly = true, []string{"a.b"} }, true},
	}
	for _, c := range cases {
		o := ok
		c.mod(&o)
		if err := o.Validate(); (err != nil) != c.bad {
			t.Errorf("%s: err=%v, want bad=%v", c.name, err, c.bad)
		}
	}
}

func TestParseMeminfo(t *testing.T) {
	m, err := parseMeminfo("MemTotal:        3145728 kB\nMemFree: 1 kB\nMemAvailable:    1048576 kB\n")
	if err != nil || m.TotalMiB != 3072 || m.AvailableMiB != 1024 {
		t.Fatalf("got %+v, %v", m, err)
	}
	if _, err := parseMeminfo("garbage"); err == nil {
		t.Fatal("want error on missing fields")
	}
}

func TestCleanupPrefixRejectsForeignPrefix(t *testing.T) {
	if err := CleanupPrefix(nil, "other-"); err == nil {
		t.Fatal("want error")
	}
}

func TestToCIDR(t *testing.T) {
	for in, want := range map[string]string{"1.1.1.1": "1.1.1.1/32", "10.0.0.0/8": "10.0.0.0/8"} {
		if got, err := toCIDR(in); err != nil || got != want {
			t.Errorf("toCIDR(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := toCIDR("example.com"); err == nil {
		t.Error("domain must be rejected")
	}
}

func TestUnsupportedFields(t *testing.T) {
	for _, o := range []Options{{Name: "lb-a", MaxMemoryMiB: 1}, {Name: "lb-a", Vsock: []Vsock{{HostSocket: "/x", Port: 1}}}} {
		if err := o.Validate(); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%+v: err=%v, want ErrUnsupported", o, err)
		}
	}
}

func TestValidateCopyIn(t *testing.T) {
	cases := []struct {
		name        string
		host, guest string
		mode        os.FileMode
		bad         bool
	}{
		{"valid", "/tmp/memtouch", "/usr/local/bin/memtouch", 0o755, false},
		{"empty host", "", "/usr/local/bin/x", 0o755, true},
		{"relative guest", "/tmp/x", "bin/x", 0o755, true},
		{"guest is a directory", "/tmp/x", "/usr/bin/", 0o755, true},
		{"file type bits", "/tmp/x", "/usr/bin/x", os.ModeDir | 0o755, true},
	}
	for _, c := range cases {
		if err := validateCopyIn(c.host, c.guest, c.mode); (err != nil) != c.bad {
			t.Errorf("%s: err=%v, want bad=%v", c.name, err, c.bad)
		}
	}
}
