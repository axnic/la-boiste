package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	experiment "la-boiste/experimentations/sdk"
)

// ResultLeaks is experimentation T14. It has the last ID, so it runs after
// every experimentation that writes a result file.
type ResultLeaks struct{ base }

var _ = experiment.Register(&ResultLeaks{base{Info: experiment.Info{
	ID: "T14", Name: "result-leaks", Domain: "secrets",
	Description: "Runs last: no registry secret and no proxy token (nor its Proxy-Authorization value) of any experimentation of this run is in a file of the results directory; the control string that each experimentation with secrets wrote is found in its file. run.txt is read while still open, and the summaries are written after this test from the step results scanned here.",
}}})

// Run reads the files that the previous experimentations closed.
func (x *ResultLeaks) Run(e *experiment.E) {
	dir := resultsDir()
	if len(leak.controls) == 0 {
		e.Skip("no-secret-in-result-files", "no experimentation with secrets ran before this one")
		return
	}
	e.Step("no-secret-in-result-files", func() error {
		files, err := filepath.Glob(filepath.Join(dir, "*"))
		if err != nil {
			return err
		}
		text := map[string]string{}
		var all strings.Builder
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				return err
			}
			text[filepath.Base(f)] = string(b)
			all.Write(b)
		}
		for name, ctl := range leak.controls {
			if !findNeedle(text[name+".txt"], []string{ctl}) {
				return fmt.Errorf("control: %s.txt does not hold its control string", name)
			}
			if text[name+".json"] == "" {
				return fmt.Errorf("control: %s.json was not read", name)
			}
		}
		x.logf(e, "%d result files scanned in %s (%d bytes) for %d secrets of %d experimentations", len(files), dir, all.Len(), len(leak.needles), len(leak.controls))
		if len(leak.needles) == 0 || findNeedle(all.String(), leak.needles) {
			return errors.New("a secret is in a result file (or there is nothing to look for)")
		}
		return nil
	})
}
