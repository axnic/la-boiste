package render

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/config/lockfile"
	"la-boiste/internal/plan"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// The text plan of every example does not change by accident.
func TestPlanTextGolden(t *testing.T) {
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
			var got bytes.Buffer
			PlanText(&got, plan.Diff(spec, nil, lk, nil, ""), Pen(false), PlanOptions{All: true})
			PlanText(&got, plan.Diff(spec, spec, lk, nil, ""), Pen(true), PlanOptions{All: true})
			golden := filepath.Join("testdata", name+".plan.golden")
			if *update {
				if err := os.WriteFile(golden, got.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(want, got.Bytes()) {
				t.Errorf("%s differs (go test -update):\n%s", golden, got.Bytes())
			}
		})
	}
}
