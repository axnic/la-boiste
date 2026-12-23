package image

import (
	"context"
	"errors"
	"testing"
	"time"
)

func quiet(string, ...any) {}

func TestWaitMemoryGrows(t *testing.T) {
	n := 0
	probe := func() (uint64, error) {
		n++

		return uint64(n), nil
	}

	if _, err := waitMemory(context.Background(), 3, probe, quiet, time.Millisecond, time.Minute); err != nil || n != 3 {
		t.Fatalf("err=%v probes=%d, want nil and 3", err, n)
	}
}

func TestWaitMemoryTimeout(t *testing.T) {
	var logged []string

	logf := func(f string, a ...any) { logged = append(logged, f) }

	_, err := waitMemory(context.Background(), 9, func() (uint64, error) { return 1, nil }, logf, time.Millisecond, 20*time.Millisecond)
	if err != nil || logged[len(logged)-1] != "builder: still short of memory, starting anyway" {
		t.Fatalf("err=%v log=%v", err, logged)
	}
}

func TestWaitMemoryProbeError(t *testing.T) {
	if d, err := waitMemory(context.Background(), 9, func() (uint64, error) { return 0, errors.New("x") }, quiet, time.Hour, time.Hour); err != nil || d > time.Second {
		t.Fatalf("err=%v waited=%v", err, d)
	}
}

func TestWaitMemoryCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := waitMemory(ctx, 9, func() (uint64, error) { return 1, nil }, quiet, time.Hour, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v, want context.Canceled", err)
	}
}

func TestParseVMStat(t *testing.T) {
	out := "Mach Virtual Memory Statistics: (page size of 16384 bytes)\nPages free: 10.\nPages active: 99.\nPages inactive: 20.\nPages speculative: 3.\nPages purgeable: 7.\n"

	if got, err := parseVMStat([]byte(out)); err != nil || got != 40*16384 {
		t.Fatalf("got %d, %v", got, err)
	}

	if got, err := parseMemInfo([]byte("MemTotal: 9 kB\nMemAvailable:    2048 kB\n")); err != nil || got != 2<<20 {
		t.Fatalf("got %d, %v", got, err)
	}
}

// A second holder of the lock waits, and the wait ends with the context.
func TestLockBuilderWaits(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	unlock, _, err := lockBuilder(context.Background(), quiet)
	if err != nil {
		t.Skipf("state dir not usable: %v", err)
	}

	var logged []string

	ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
	defer cancel()

	_, _, err = lockBuilder(ctx, func(f string, a ...any) { logged = append(logged, f) })
	if !errors.Is(err, context.DeadlineExceeded) || len(logged) != 1 {
		t.Fatalf("err=%v log=%v", err, logged)
	}

	unlock()

	u, _, err := lockBuilder(context.Background(), quiet)
	if err != nil {
		t.Fatal(err)
	}

	u()
}
