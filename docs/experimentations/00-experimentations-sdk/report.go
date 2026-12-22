package experiment

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// status is the outcome of a step or of a whole experimentation.
type status string

// SKIP means "not applicable".
const (
	statusPass    status = "PASS"
	statusFail    status = "FAIL"
	statusPartial status = "PARTIAL"
	statusSkip    status = "SKIP"
)

// step is one recorded step of an experimentation.
type step struct {
	Name       string `json:"name"`
	Status     status `json:"status"`
	Error      string `json:"error,omitempty"`  // set when FAIL
	Reason     string `json:"reason,omitempty"` // set when PARTIAL or SKIP
	DurationMS int64  `json:"duration_ms"`
}

// measure is a named numeric value recorded by an experimentation.
type measure struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

// result is the content of <ID>_<name>.json.
type result struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Domain      string    `json:"domain"`
	Description string    `json:"description,omitempty"`
	Status      status    `json:"status"`
	Start       time.Time `json:"start"`
	DurationMS  int64     `json:"duration_ms"`
	Steps       []step    `json:"steps"`
	Measures    []measure `json:"measures"`
}

// aggregate: FAIL > PARTIAL > PASS; SKIP when there is no step or all SKIP.
func aggregate(steps []step) status {
	n := map[status]int{}
	for _, s := range steps {
		n[s.Status]++
	}
	switch {
	case n[statusFail] > 0:
		return statusFail
	case n[statusPartial] > 0:
		return statusPartial
	case n[statusPass] > 0:
		return statusPass
	}
	return statusSkip
}

// readResult reads one <ID>_<name>.json file.
func readResult(path string) (result, error) {
	var r result
	b, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(b, &r)
	}
	if err != nil {
		return r, fmt.Errorf("read result %s: %w", path, err)
	}
	return r, nil
}

// resultFiles lists the <ID>_<name>.json files of a results directory. IDs
// have no "_", so the prefix "<ID>_" is unambiguous; an empty id lists all.
func resultFiles(dir, id string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		n := e.Name()
		if strings.HasSuffix(n, ".json") && n != "summary.json" && strings.HasPrefix(n, id) {
			out = append(out, filepath.Join(dir, n))
		}
	}
	return out, nil
}

// previousStatus returns the status of experimentation id in an earlier run.
// Any problem (no file, unreadable file) gives SKIP, which is not PASS.
func previousStatus(dir, id string) status {
	files, _ := resultFiles(dir, id+"_")
	if len(files) == 0 {
		return statusSkip
	}
	if r, err := readResult(files[0]); err == nil {
		return r.Status
	}
	return statusSkip
}

// checkRequired fails if the results of another experiment are missing or
// contain a FAIL.
func checkRequired(path string) error {
	files, err := resultFiles(filepath.Join(path, "results"), "")
	if err != nil || len(files) == 0 {
		return fmt.Errorf("required experiment %s has no results (use --ignore-requires to continue)", path)
	}
	for _, f := range files {
		r, err := readResult(f)
		if err != nil {
			return fmt.Errorf("required experiment %s: %w", path, err)
		}
		if r.Status == statusFail {
			return fmt.Errorf("required experiment %s has a FAIL: %s (use --ignore-requires to continue)", path, filepath.Base(f))
		}
	}
	return nil
}

// writeSummary writes summary.json and summary.md.
func writeSummary(dir string, rs []result) error {
	type row struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Domain     string `json:"domain"`
		Status     status `json:"status"`
		DurationMS int64  `json:"duration_ms"`
	}
	sum := struct {
		Counts map[status]int `json:"counts"`
		Items  []row          `json:"experimentations"`
	}{map[status]int{statusPass: 0, statusFail: 0, statusPartial: 0, statusSkip: 0}, []row{}}
	var md strings.Builder
	md.WriteString("# Summary\n\n| ID | Name | Domain | Status | Duration (ms) |\n|---|---|---|---|---|\n")
	for _, r := range rs {
		sum.Counts[r.Status]++
		sum.Items = append(sum.Items, row{r.ID, r.Name, r.Domain, r.Status, r.DurationMS})
		fmt.Fprintf(&md, "| %s | %s | %s | %s | %d |\n", r.ID, r.Name, r.Domain, r.Status, r.DurationMS)
	}
	fmt.Fprintf(&md, "\n%s\n", countsLine(sum.Counts))
	if err := writeJSON(filepath.Join(dir, "summary.json"), sum); err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, "summary.md"), []byte(md.String()))
}

// countsLine formats the number of experimentations per status.
func countsLine(c map[status]int) string {
	return fmt.Sprintf("PASS: %d, FAIL: %d, PARTIAL: %d, SKIP: %d",
		c[statusPass], c[statusFail], c[statusPartial], c[statusSkip])
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	return writeAtomic(path, append(b, '\n'))
}

// writeAtomic writes to a temporary file, then renames it.
func writeAtomic(path string, b []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	_, werr := tmp.Write(b)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(tmp.Name(), path)
	}
	if werr != nil {
		os.Remove(tmp.Name())
		return fmt.Errorf("write %s: %w", path, werr)
	}
	return nil
}
