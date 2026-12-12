package stack

import (
	"fmt"
	"github.com/axnic/boiste/internal/i18n"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// `thv vmcp validate` runs in a temporary container. These tests use a fake docker, so no daemon
// is needed. The real container is checked by TestValidateRealContainer (tag integration).

const validateImage = "boiste-vmcp:0.68.0"

func TestValidateArgv(t *testing.T) {
	checkArgv(t, validateArgv(validateImage, "/tmp/x"), []string{
		"run", "--rm", "--pull", "never", "--network", "none", "--read-only",
		"-v", "/tmp/x:/cfg:ro",
		"--entrypoint", "thv", validateImage,
		"vmcp", "validate", "-c", "/cfg/vmcp.yaml",
	})

	cmd := validateCmd("/usr/local/bin/docker", validateImage, "/tmp/x")
	if cmd.Name != "/usr/local/bin/docker" {
		t.Errorf("name = %q, want the absolute docker path", cmd.Name)
	}

	if cmd.Timeout != time.Minute {
		t.Errorf("timeout = %s, want 60 s", cmd.Timeout)
	}
}

// fakeDocker writes a stand-in for docker. It logs its argv, records the modes of the mounted directory and file
// and copies vmcp.yaml, then prints msg on stderr and exits with code. It uses absolute paths only, so the tests can
// run with an empty PATH.
func fakeDocker(t *testing.T, code int, msg string) (bin, argvLog, seen string) {
	t.Helper()
	dir := t.TempDir()
	bin = filepath.Join(dir, "docker")
	argvLog = filepath.Join(dir, "argv")
	seen = filepath.Join(dir, "seen")

	script := fmt.Sprintf(`#!/bin/sh
printf '%%s\n' "$@" > '%[1]s'
for a in "$@"; do
  case $a in *:/cfg:ro) src=${a%%:/cfg:ro} ;; esac
done
/bin/ls -ld "$src" > '%[2]s'
/bin/ls -l "$src/vmcp.yaml" >> '%[2]s'
/bin/cat "$src/vmcp.yaml" >> '%[2]s'
printf '%%s\n' '%[3]s' >&2
exit %[4]d
`, argvLog, seen, msg, code)
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	return bin, argvLog, seen
}

func TestValidateRunsInTempContainer(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // thv is not on the PATH: the check must not need it

	const yaml = "name: boiste\ngroupRef: boiste\n"

	bin, argvLog, seen := fakeDocker(t, 0, "")
	if err := ValidateVMCP(i18n.Default(), bin, validateImage, []byte(yaml)); err != nil {
		t.Fatalf("valid run: %v", err)
	}

	raw, err := os.ReadFile(argvLog)
	if err != nil {
		t.Fatal(err)
	}

	got := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(got) < 9 {
		t.Fatalf("argv = %q, too short", got)
	}

	src := strings.TrimSuffix(got[8], ":/cfg:ro")
	checkArgv(t, got, validateArgv(validateImage, src))

	out, err := os.ReadFile(seen)
	if err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(string(out), "\n")
	if !strings.HasPrefix(lines[0], "drwx------") {
		t.Errorf("directory = %q, want mode 0700", lines[0])
	}

	if !strings.HasPrefix(lines[1], "-rw-r--r--") {
		t.Errorf("file = %q, want mode 0644", lines[1])
	}

	if got := strings.Join(lines[2:], "\n"); !strings.Contains(got, "groupRef: boiste") {
		t.Errorf("the container did not see the yaml: %q", got)
	}

	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Errorf("temporary directory %s not removed: %v", src, err)
	}

	bin, _, _ = fakeDocker(t, 1, "thv: groupRef missing")

	err = ValidateVMCP(i18n.Default(), bin, validateImage, []byte(yaml))
	if err == nil || !strings.Contains(err.Error(), "thv: groupRef missing") {
		t.Errorf("err = %v, want the thv output", err)
	}
}

// A missing image is named with the mise task that builds it, not left as a raw docker error.
func TestValidateMissingImageNamesTheBuild(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	bin, _, _ := fakeDocker(t, 125, "Unable to find image 'boiste-vmcp:0.68.0' locally")
	err := ValidateVMCP(i18n.Default(), bin, validateImage, []byte("name: boiste\n"))
	if err == nil || !strings.Contains(err.Error(), "mise run image:build") {
		t.Fatalf("err = %v, want the image:build hint", err)
	}
}
