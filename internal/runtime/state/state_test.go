package state

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

func TestLockAlive(t *testing.T) {
	d := Dir(t.TempDir())
	if ok, _ := d.Alive(); ok {
		t.Fatal("alive without a lock")
	}

	if err := d.Lock(); err != nil {
		t.Fatal(err)
	}
	if ok, pid := d.Alive(); !ok || pid != os.Getpid() {
		t.Fatalf("alive = %v pid = %d", ok, pid)
	}
}

func TestWaitReady(t *testing.T) {
	d := Dir(t.TempDir())

	err := d.WaitReady(t.Context(), time.Second)
	if want := "daemon not ready after 1s (see " + d.Path(DaemonLog) + ")"; err == nil || err.Error() != want {
		t.Fatalf("no daemon: got %v, want %q", err, want)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := d.WaitReady(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled: got %v", err)
	}

	if err := d.Lock(); err != nil {
		t.Fatal(err)
	}

	if err := d.WriteFile(Ready, nil); err != nil {
		t.Fatal(err)
	}

	if err := d.WaitReady(t.Context(), time.Second); err != nil {
		t.Fatalf("ready: %v", err)
	}
}

// A daemon that gets the same error again and again ends the wait at once.
func TestWaitReadyError(t *testing.T) {
	d := Dir(t.TempDir())
	if err := d.Lock(); err != nil {
		t.Fatal(err)
	}

	if err := d.WriteFile(StartError, []byte("secret X: exit status 127")); err != nil {
		t.Fatal(err)
	}

	err := d.WaitReady(t.Context(), time.Hour)
	if want := "sandbox not ready: secret X: exit status 127 (see " + d.Path(DaemonLog) + ")"; !errors.Is(err, ErrNotReady) || err.Error() != want {
		t.Fatalf("got %v, want %q", err, want)
	}
}
