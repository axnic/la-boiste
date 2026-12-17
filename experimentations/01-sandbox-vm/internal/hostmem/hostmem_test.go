package hostmem

import "testing"

// Sortie ps réelle de macOS : colonnes alignées à droite, espaces multiples.
const sample = `    1 17344 /sbin/launchd
 1106  25904 /usr/libexec/logd
 2001    512 /opt/bin/_boot-vm-owned --name exp-t01 --mem 3072
 2002    256 /opt/bin/_boot-vm-owned --name exp-t02  --mem 3072
`

func TestParsePSMatchesNeedleAndKeepsCommand(t *testing.T) {
	got := parsePS(sample, "--name exp-t01 ")
	if len(got) != 1 {
		t.Fatalf("want 1 match, got %d", len(got))
	}
	if got[0].PID != 2001 || got[0].RSSKiB != 512 {
		t.Fatalf("bad parse: %+v", got[0])
	}
	if got[0].Command != "/opt/bin/_boot-vm-owned --name exp-t01 --mem 3072" {
		t.Fatalf("command altered: %q", got[0].Command)
	}
}

func TestParsePSNoMatchIsEmpty(t *testing.T) {
	if got := parsePS(sample, "absent"); len(got) != 0 {
		t.Fatalf("want no match, got %+v", got)
	}
}
