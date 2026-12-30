package spec

import "testing"

func TestParseVolumesCleanKeys(t *testing.T) {
	v, err := ParseVolumes(`volumes: {"/data/": {named: "d", kind: "disk", size: "1G"}, "/home/agent/../../srv": named: "s"}`)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := v["/data"]; !ok {
		t.Errorf("no key /data: %v", v)
	}
	if _, ok := v["/srv"]; !ok {
		t.Errorf("no key /srv: %v", v)
	}
	if len(v) != 2 {
		t.Errorf("got %d volumes, want 2: %v", len(v), v)
	}
}
