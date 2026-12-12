package exec

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// External commands run as argv, never through a shell; timeout is mandatory; a non-zero exit is a
// result, not an error. thv and docker are resolved to absolute paths.

func TestRunArgvNoShell(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "pwned")
	payload := "a; touch " + marker + " $(touch " + marker + ") `touch " + marker + "` *"

	res, err := Run(Cmd{Name: "printf", Args: []string{"%s", payload}, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}

	if res.Stdout != payload {
		t.Errorf("stdout = %q, want the argument verbatim %q", res.Stdout, payload)
	}

	if _, err := os.Stat(marker); err == nil {
		t.Error("a shell interpreted the argument: marker file was created")
	}
}

func TestRunTimeoutKills(t *testing.T) {
	if _, err := Run(Cmd{Name: "sleep", Args: []string{"30"}}); err == nil {
		t.Fatal("Timeout 0 must be refused: the timeout is mandatory")
	}

	start := time.Now()

	_, err := Run(Cmd{Name: "sleep", Args: []string{"30"}, Timeout: 200 * time.Millisecond})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want a deadline error", err)
	}

	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("sleep 30 ran for %v: the process was not killed", elapsed)
	}
}

func TestRunStdinPassed(t *testing.T) {
	res, err := Run(Cmd{Name: "cat", Stdin: strings.NewReader("hello\n"), Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}

	if res.Stdout != "hello\n" {
		t.Errorf("stdout = %q, want stdin echoed back", res.Stdout)
	}
}

func TestRunNonZeroIsResultNotPanic(t *testing.T) {
	res, err := Run(Cmd{Name: "false", Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("err = %v, want nil: a non-zero exit is a result", err)
	}

	if res.Code != 1 {
		t.Errorf("code = %d, want 1", res.Code)
	}
}

func TestResolveAbsolute(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	thv := filepath.Join(home, ".toolhive", "bin", "thv")

	docker := filepath.Join(home, ".orbstack", "bin", "docker")
	for _, p := range []string{thv, docker} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.WriteFile(filepath.Join(home, ".toolhive", "bin", "plain"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	if got, err := Resolve("thv", []string{"~/.toolhive/bin"}); err != nil || got != thv {
		t.Errorf("Resolve(thv) = %q, %v; want %q", got, err, thv)
	}

	if got, err := Resolve("docker", []string{"~/.toolhive/bin", "~/.orbstack/bin"}); err != nil || got != docker {
		t.Errorf("Resolve(docker) = %q, %v; want %q", got, err, docker)
	}

	if _, err := Resolve("plain", []string{"~/.toolhive/bin"}); err == nil {
		t.Error("a non-executable file must not resolve")
	}

	if _, err := Resolve("thv", []string{"relative/bin"}); err == nil {
		t.Error("a relative directory must be refused")
	}

	if _, err := Resolve("missing", []string{"~/.toolhive/bin"}); err == nil {
		t.Error("a missing binary must be an error")
	}
}

// A timeout kills the whole process group: a grandchild that holds the pipes must not make Run wait for WaitDelay.
func TestRunTimeoutKillsGrandchild(t *testing.T) {
	start := time.Now()

	_, err := Run(Cmd{Name: "sh", Args: []string{"-c", "sleep 30 & sleep 30"}, Timeout: 300 * time.Millisecond})
	if err == nil {
		t.Fatal("a timeout must be an error")
	}

	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("Run took %s after a 300ms timeout: the grandchild was not killed", elapsed)
	}
}
