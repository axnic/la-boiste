package state

import (
	"os"
	"testing"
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
