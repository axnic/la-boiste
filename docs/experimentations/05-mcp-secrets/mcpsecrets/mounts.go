package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// writeInPlace writes v into p with the same inode.
func writeInPlace(p, v string) error {
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_TRUNC, 0)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(v); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// writeByRename writes v into a temp file of the same dir, then renames it
// over p (as tsh and kubectl do): p gets a new inode.
func writeByRename(p, v string) error {
	tmp := filepath.Join(filepath.Dir(p), "."+filepath.Base(p)+".tmp")
	if err := os.WriteFile(tmp, []byte(v), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// poll reads path in the VM every 100 ms until it holds want, up to 10 s. It
// returns the delay (-1 on timeout) and the distinct other answers seen on
// the way (test values masked).
func (r *rig) poll(path, want string) (time.Duration, []string) {
	start := time.Now()
	var seen []string
	for time.Since(start) < 10*time.Second {
		t, err := r.readfile(path, "read")
		if err == nil {
			if t.S("content") == want {
				return time.Since(start), seen
			}
			a := mask(t.S("content") + t.S("error"))
			if len(seen) == 0 || seen[len(seen)-1] != a {
				seen = append(seen, a)
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return -1, seen
}

// uptime is the uptime of the VM in seconds: it must grow, no restart.
func (r *rig) uptime() (float64, error) {
	res, err := r.VM.Exec(bg, "cut -d' ' -f1 /proc/uptime", time.Minute)
	if err != nil {
		return 0, err
	}
	return strconv.ParseFloat(strings.TrimSpace(res.Stdout), 64)
}
