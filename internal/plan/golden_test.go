package plan

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// The text plan and the diagram of every example do not change by accident.
func TestGolden(t *testing.T) {
	files, _ := filepath.Glob("../../examples/*/Boistefile.cue")
	if len(files) == 0 {
		t.Fatal("no example")
	}
	for _, f := range files {
		name := filepath.Base(filepath.Dir(f))
		t.Run(name, func(t *testing.T) {
			v, err := config.Load(f)
			if err != nil {
				t.Fatal(err)
			}
			spec, _, err := config.Decode(v, filepath.Dir(f))
			if err != nil {
				t.Fatal(err)
			}
			lk := &lockfile.Lock{KnownHosts: map[string][]lockfile.Key{}}
			var text, graph bytes.Buffer
			Render(&text, spec, nil, lk, nil, Options{All: true})
			Render(&text, spec, spec, lk, nil, Options{All: true, Color: true})
			Visual(&graph, spec, nil, nil, false)
			for ext, b := range map[string][]byte{"plan": text.Bytes(), "mmd": graph.Bytes()} {
				g := filepath.Join("testdata", name+"."+ext+".golden")
				if *update {
					os.MkdirAll("testdata", 0o755)
					if err := os.WriteFile(g, b, 0o644); err != nil {
						t.Fatal(err)
					}
					continue
				}
				want, err := os.ReadFile(g)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(want, b) {
					t.Errorf("%s differs (go test -update):\n%s", g, b)
				}
			}
		})
	}
}
