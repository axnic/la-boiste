package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	experiment "la-boiste/experimentations/sdk"
)

// NoLeakInResults is T12: the results hold no test value. It runs last.
type NoLeakInResults struct{ base }

var _ = experiment.Register(&NoLeakInResults{base{Info: experiment.Info{
	ID: "T12", Name: "no-leak-in-results", Domain: "leak",
	Description: "Scan of the results dir for every test value of this run, and for its base64 form. A planted control file must be found first. Stops the shared builder, the engine sandboxes, their proxies and the images.",
}}})

// resultsDir is the value of --results.
func resultsDir() string {
	for i, a := range os.Args {
		if (a == "--results" || a == "-results") && i+1 < len(os.Args) {
			return os.Args[i+1]
		}
		if v, ok := strings.CutPrefix(a, "--results="); ok {
			return v
		}
	}
	return "results"
}

func scanDir(dir string, needles []string) ([]string, error) {
	var hits []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, n := range needles {
			if strings.Contains(string(b), n) {
				hits = append(hits, p)
				break
			}
		}
		return nil
	})
	return hits, err
}

func (x *NoLeakInResults) Run(e *experiment.E) {
	dir := resultsDir()
	e.Step("scan-finds-control", func() error {
		ctl := "lbsec-control-" + randHex(8)
		p := filepath.Join(dir, ".lb-control")
		if err := os.WriteFile(p, []byte(ctl), 0o600); err != nil {
			return err
		}
		defer os.Remove(p)
		hits, err := scanDir(dir, []string{ctl})
		if err != nil {
			return err
		}
		if len(hits) == 0 {
			return errors.New("the planted control was not found: the scan is broken")
		}
		return nil
	})
	e.Step("scan-results", func() error {
		var needles []string
		for _, v := range allValues() {
			needles = append(needles, v, base64.StdEncoding.EncodeToString([]byte(v)))
		}
		e.Log("values of this run: %d (with base64: %d needles)", len(allValues()), len(needles))
		if len(allValues()) == 0 {
			return errors.New("no value recorded: run the series, not T12 alone")
		}
		hits, err := scanDir(dir, needles)
		if err != nil {
			return err
		}
		if len(hits) > 0 {
			return fmt.Errorf("test values found in: %s", strings.Join(hits, ", "))
		}
		return nil
	})
}

// Teardown stops the shared fixtures: T12 runs last.
func (x *NoLeakInResults) Teardown(e *experiment.E) {
	x.base.Teardown(e)
	stopShared(e)
}
