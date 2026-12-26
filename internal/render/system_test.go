package render

import (
	"bytes"
	"strings"
	"testing"

	"la-boiste/internal/environment"
)

// system df sums what is used and what prune can free, then lists the volumes.
func TestSystemDF(t *testing.T) {
	t.Parallel()

	images := []environment.HostImage{
		{Ref: "a", Bytes: 1 << 20, Status: environment.HostImageCurrent},
		{Ref: "b", Bytes: 2 << 20, Status: environment.HostImageReplaced},
	}
	volumes := []environment.Volume{
		{Name: "demo_work", Environment: "demo", ConfigName: "work", Kind: "dir", Used: 4 << 20, Status: environment.VolumeInUse},
		{Name: "old_data", Environment: "old", ConfigName: "data", Kind: "disk", Capacity: 1 << 30, Used: 8 << 20, Status: environment.VolumeOrphan},
	}

	var out bytes.Buffer

	SystemDF(New(&out, &out, "never"), images, volumes)

	want := `TYPE     TOTAL  IN USE  SIZE      RECLAIMABLE
Images   2      1       3.0 MiB   2.0 MiB
Volumes  2      1       12.0 MiB  8.0 MiB

VOLUME  ENVIRONMENT  KIND  USED     CAPACITY  STATUS
work    demo         dir   4.0 MiB  -         in use
data    old          disk  8.0 MiB  1.0 GiB   orphan
`
	if out.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", out.String(), want)
	}

	out.Reset()

	if err := SystemDFJSON(New(&out, &out, "never"), nil, volumes); err != nil {
		t.Fatal(err)
	}

	for _, w := range []string{`"reclaimable": "8.0 MiB"`, `"used": "4.0 MiB"`, `"name": "old_data"`, `"total": 0`} {
		if !strings.Contains(out.String(), w) {
			t.Errorf("no %s in\n%s", w, out.String())
		}
	}
}
