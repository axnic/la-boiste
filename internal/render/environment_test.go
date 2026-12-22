package render

import (
	"bytes"
	"testing"

	"la-boiste/internal/environment"
)

func TestStatus(t *testing.T) {
	var out bytes.Buffer

	s := environment.Status{
		Name:    "demo",
		Sandbox: "stopped",
		Images:  map[string]environment.ImageState{"sandbox": environment.ImageStale, "mcp-git": environment.ImageCurrent},
		Built:   map[string]string{"mcp-git": "0123456789abcdef"},
		Stale: []environment.StaleItem{
			{Item: environment.StaleSandbox},
			{Item: environment.StaleConfiguration},
		},
	}
	Status(New(&out, &out, "never"), s)

	expected := `demo  stopped

  – Daemon           not running
  ! Sandbox          stopped    its configuration changed: start recreates it
  ✓ Image    mcp-git up to date 0123456789ab
  ! Image    sandbox stale      its inputs changed
  ! Config           changed    the file changed since the start

  la-boiste plan demo   show the changes
  la-boiste start demo  apply them
`
	if got := out.String(); got != expected {
		t.Errorf("got:\n%s\nwant:\n%s", got, expected)
	}
}

func TestList(t *testing.T) {
	var out bytes.Buffer
	List(New(&out, &out, "never"), []environment.Summary{
		{Name: "a", Status: "running", Uptime: "2 hours", File: "/x/Boistefile"},
		{Name: "bb", Status: "stopped", Changes: 3},
		{Name: "c", Status: "stopped", Changes: -1},
		{Name: "d", Status: "never-started", Changes: -1},
	})

	expected := `NAME  STATUS         CHANGES     FILE
a     Up 2 hours     up to date  /x/Boistefile
bb    Stopped        3 to apply
c     Stopped        file gone
d     Never started  -
`
	if got := out.String(); got != expected {
		t.Errorf("got:\n%s\nwant:\n%s", got, expected)
	}
}
