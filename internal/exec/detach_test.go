package exec

import (
	"testing"
	"time"
)

// A detached call returns when its command exits, even though the process it started outlives it and holds no pipe.
func TestRunDetachReturnsWhenCommandExits(t *testing.T) {
	start := time.Now()

	res, err := Run(Cmd{Name: "sh", Args: []string{"-c", "sleep 20 & exit 0"}, Timeout: 10 * time.Second, Detach: true})
	if err != nil || res.Code != 0 {
		t.Fatalf("Run: code %d, err %v", res.Code, err)
	}

	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("Run waited %s for the outliving process", d)
	}
}
