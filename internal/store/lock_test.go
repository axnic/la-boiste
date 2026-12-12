package store

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// The flock on supervisor.lock is exclusive across processes and is released when its holder dies.

// TestMain turns the test binary into a lock holder when FSX_HOLD_LOCK is set: it takes the lock, says so on
// stdout, then waits to be killed.
func TestMain(m *testing.M) {
	if path := os.Getenv("FSX_HOLD_LOCK"); path != "" {
		if _, err := Acquire(context.Background(), path); err != nil {
			os.Exit(3)
		}

		os.Stdout.WriteString("locked\n")
		time.Sleep(time.Hour)
		os.Exit(0)
	}

	os.Exit(m.Run())
}

// startHolder runs a child process (this test binary) that holds the lock at path, and returns once it has it.
func startHolder(t *testing.T, path string) *exec.Cmd {
	t.Helper()

	cmd := exec.Command(os.Args[0])

	cmd.Env = append(os.Environ(), "FSX_HOLD_LOCK="+path)

	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}

	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })

	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil || line != "locked\n" {
		t.Fatalf("holder did not take the lock: %q, %v", line, err)
	}

	return cmd
}

func TestFlockAcquireTimeout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "supervisor.lock")

	held, err := Acquire(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	if _, err := Acquire(ctx, path); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("second Acquire: err = %v, want deadline exceeded", err)
	}

	held.Release()

	again, err := Acquire(context.Background(), path)
	if err != nil {
		t.Fatalf("Acquire after Release: %v", err)
	}

	again.Release()
}

func TestFlockExclusiveAcrossProcesses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "supervisor.lock")
	startHolder(t, path)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	if _, err := Acquire(ctx, path); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Acquire while another process holds the lock: err = %v, want deadline exceeded", err)
	}
}

func TestFlockFreedWhenHolderKilled(t *testing.T) {
	path := filepath.Join(t.TempDir(), "supervisor.lock")

	holder := startHolder(t, path)
	if err := holder.Process.Kill(); err != nil { // SIGKILL on unix: kill -9
		t.Fatal(err)
	}

	holder.Wait()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	l, err := Acquire(ctx, path)
	if err != nil {
		t.Fatalf("lock still held after the holder was killed: %v", err)
	}

	l.Release()
}
