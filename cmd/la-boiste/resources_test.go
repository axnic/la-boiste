package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"la-boiste/internal/render"
)

type fakeItem struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// The skeleton of volume and image: ls, rm of a known and an unknown name, prune.
func TestResourceRun(t *testing.T) {
	var removed []string

	r := resource[fakeItem]{
		kind:    "thing",
		items:   func(context.Context) ([]fakeItem, error) { return []fakeItem{{"a", "in use"}, {"b", "orphan"}}, nil },
		name:    func(it fakeItem) string { return it.Name },
		head:    [][2]string{{"NAME", "1"}},
		row:     func(it fakeItem) [][2]string { return [][2]string{{it.Name, ""}} },
		prune:   func(it fakeItem) bool { return it.Status != "in use" },
		nothing: "nothing",
		match:   func(it fakeItem, n string) bool { return it.Name == n },
		noName:  usageErr("la-boiste thing rm <NAME>...", "a name is required", "", ""),
		unknown: "no thing named '%s'",
		remove: func(_ context.Context, it fakeItem) (int64, string, error) {
			removed = append(removed, it.Name)

			return 10, "10 B", nil
		},
	}

	run := func(args ...string) (string, error) {
		var out bytes.Buffer

		c := resourceCmd("thing", "", "la-boiste thing rm <NAME>...", r, func() *render.Terminal { return render.New(&out, &out, "never") }, nil)
		c.SetArgs(args)
		c.SilenceErrors, c.SilenceUsage = true, true
		err := c.ExecuteContext(context.Background())

		return out.String(), err
	}
	if out, err := run("ls", "-q"); err != nil || out != "a\nb\n" {
		t.Errorf("ls -q = %q, %v", out, err)
	}

	if out, err := run("ls", "--format", "json"); err != nil || !strings.Contains(out, `"name": "b"`) {
		t.Errorf("ls json = %q, %v", out, err)
	}

	if _, err := run("rm", "zz"); err == nil || !strings.Contains(err.Error(), "no thing named 'zz'") {
		t.Errorf("rm zz = %v", err)
	}

	if _, err := run("rm"); err == nil || err.Error() != "a name is required" {
		t.Errorf("rm = %v", err)
	}

	if out, err := run("prune"); err != nil || !strings.Contains(out, "Total reclaimed space:") || len(removed) != 1 || removed[0] != "b" {
		t.Errorf("prune = %q, %v, removed %v", out, err, removed)
	}
}
