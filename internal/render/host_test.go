package render

import (
	"bytes"
	"testing"
	"time"

	"la-boiste/internal/environment"
)

// The tables of the volumes and of the images show one row per item, under
// a header.
func TestHostTables(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		print func(*Terminal)
		want  string
	}{
		{
			name: "volumes",
			print: func(u *Terminal) {
				Volumes(u, []environment.Volume{
					{Name: "demo_work", Environment: "demo", ConfigName: "work", Kind: "dir", Created: time.Now().Add(-150 * time.Minute), Status: environment.VolumeInUse},
					{Name: "old_data", Environment: "old", ConfigName: "data", Kind: "disk", Capacity: 27 << 20, Status: environment.VolumeOrphan},
				})
			},
			want: "SANDBOX  VOLUME  KIND  SIZE      CREATED      STATUS\n" +
				"demo     work    dir   -         2 hours ago  " + string(environment.VolumeInUse) + "\n" +
				"old      data    disk  27.0 MiB  -            " + string(environment.VolumeOrphan) + "\n",
		},
		{
			name: "images",
			print: func(u *Terminal) {
				Images(u, []environment.HostImage{
					{Ref: "lb-demo-sandbox:abc", Environment: "demo", Kind: "sandbox", Bytes: 2048, Status: environment.HostImageCurrent},
				})
			},
			want: "SANDBOX  IMAGE                KIND     SIZE     CREATED  STATUS\n" +
				"demo     lb-demo-sandbox:abc  sandbox  2.0 KiB  -        " + string(environment.HostImageCurrent) + "\n",
		},
		{
			name:  "reclaimed",
			print: func(u *Terminal) { Reclaimed(u, 3<<20) },
			want:  "\nTotal reclaimed space: 3.0 MiB\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer

			tt.print(New(&out, &out, "never"))

			if got := out.String(); got != tt.want {
				t.Errorf("got:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

// The JSON of image ls gives the size in words, and a list even when empty.
func TestImagesJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		images []environment.HostImage
		want   string
	}{
		{"no image", nil, "[]\n"},
		{
			"one image",
			[]environment.HostImage{{Ref: "lb-demo-sandbox:abc", Environment: "demo", Kind: "sandbox", Hash: "abc", Bytes: 1024, Created: time.Unix(1700000000, 0), Status: environment.HostImageReplaced}},
			`[
  {
    "image": "lb-demo-sandbox:abc",
    "sandbox": "demo",
    "kind": "sandbox",
    "hash": "abc",
    "size": "1.0 KiB",
    "createdAt": "2023-11-14T22:13:20Z",
    "status": "` + string(environment.HostImageReplaced) + `"
  }
]
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer
			if err := ImagesJSON(New(&out, &out, "never"), tt.images); err != nil || out.String() != tt.want {
				t.Errorf("ImagesJSON = %v, output:\n%s\nwant:\n%s", err, out.String(), tt.want)
			}
		})
	}
}

// The JSON of volume ls gives the size in words, and a list even when empty.
func TestVolumesJSON(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	u := New(&out, &out, "never")
	if err := VolumesJSON(u, nil); err != nil || out.String() != "[]\n" {
		t.Fatalf("no volume: %v, %q", err, out.String())
	}

	out.Reset()

	v := environment.Volume{Name: "demo_work", Environment: "demo", ConfigName: "work", Kind: "disk", Capacity: 2048, Status: environment.VolumeInUse}
	want := `[
  {
    "name": "demo_work",
    "sandbox": "demo",
    "volume": "work",
    "kind": "disk",
    "size": "2.0 KiB",
    "createdAt": "",
    "status": "in use"
  }
]
`

	if err := VolumesJSON(u, []environment.Volume{v}); err != nil || out.String() != want {
		t.Errorf("VolumesJSON = %v, output:\n%s\nwant:\n%s", err, out.String(), want)
	}
}
