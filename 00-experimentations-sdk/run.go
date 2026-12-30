package experiment

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"
	"time"
)

// options controls one run.
type options struct {
	results        string        // results directory
	domains        []string      // run only these domains (empty = all)
	ids            []string      // run only these experimentation IDs (empty = all)
	requires       []string      // Config.Requires
	ignoreRequires bool          // do not check requires
	logLevel       slog.Level    // level of the log files and of the verbose output
	verbose        bool          // also stream every log line to stderr, prefixed with the ID
	execTimeout    time.Duration // stop E.Exec commands after this time; 0 = no limit
	epoch          time.Time     // start of the run: the +S of every log line
	out            io.Writer     // progress lines and final counts
	stderr         io.Writer     // verbose log output
}

// Main is the entry point of an experiments program. It runs the registered
// experimentations, after parsing the flags --domain, --id, --list,
// --results, --ignore-requires, --log-level, --verbose and --exec-timeout.
// It exits with 0 if no experimentation is FAIL, 1 if one is, and 2 on a
// usage or configuration error.
func Main(cfg Config) {
	os.Exit(realMain(cfg, registry, os.Args[1:], os.Stdout, os.Stderr))
}

func realMain(cfg Config, xs []Experimentation, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(cfg.Name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	domain := fs.String("domain", "", "run only these domains (comma separated)")
	id := fs.String("id", "", "run only these experimentation IDs (comma separated)")
	list := fs.Bool("list", false, "list the experimentations and exit")
	results := fs.String("results", "results", "results directory")
	level := fs.String("log-level", "info", "log level: debug, info, warn or error")
	o := options{requires: cfg.Requires, out: stdout, stderr: stderr}
	fs.BoolVar(&o.ignoreRequires, "ignore-requires", false, "do not check required experiments")
	fs.BoolVar(&o.verbose, "verbose", false, "also stream every log line to the console (stderr)")
	fs.DurationVar(&o.execTimeout, "exec-timeout", 0, "stop commands run with Exec after this time (0 = no limit)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	o.results, o.domains, o.ids = *results, split(*domain), split(*id)
	if err := o.logLevel.UnmarshalText([]byte(*level)); err != nil {
		fmt.Fprintln(stderr, "error: invalid --log-level:", err)
		return 2
	}
	if *list {
		selected, err := filter(xs, o)
		if err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 2
		}
		w := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tDOMAIN\tDEPENDS ON\tDESCRIPTION")
		for _, x := range selected {
			i := x.identity()
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", i.ID, i.Name, i.Domain, strings.Join(i.DependsOn, ","), i.Description)
		}
		w.Flush()
		return 0
	}
	rs, err := execute(xs, o)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 2
	}
	return exitCode(rs)
}

func split(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

// exitCode is 1 if any experimentation is FAIL, else 0.
func exitCode(rs []result) int {
	for _, r := range rs {
		if r.Status == statusFail {
			return 1
		}
	}
	return 0
}

// filter returns the experimentations in run order, restricted to the
// selected domains and IDs. A dependency that is not selected is not run.
func filter(xs []Experimentation, o options) ([]Experimentation, error) {
	all, err := sorted(xs)
	if err != nil {
		return nil, err
	}
	for _, id := range o.ids {
		if !slices.ContainsFunc(all, func(x Experimentation) bool { return x.identity().ID == id }) {
			return nil, fmt.Errorf("unknown experimentation ID %s", id)
		}
	}
	for _, d := range o.domains {
		if !slices.ContainsFunc(all, func(x Experimentation) bool { return x.identity().Domain == d }) {
			return nil, fmt.Errorf("unknown domain %s", d)
		}
	}
	return slices.DeleteFunc(all, func(x Experimentation) bool {
		i := x.identity()
		return (len(o.ids) > 0 && !slices.Contains(o.ids, i.ID)) ||
			(len(o.domains) > 0 && !slices.Contains(o.domains, i.Domain))
	}), nil
}

// execute runs the selected experimentations one after the other, writes the
// per-experimentation files, run.txt and the summary, and returns the results
// in execution order. It returns an error only for an invalid configuration,
// a failed requirement or an I/O problem; FAIL results are not errors.
func execute(xs []Experimentation, o options) ([]result, error) {
	o.epoch = time.Now()
	if err := os.MkdirAll(o.results, 0o755); err != nil {
		return nil, err
	}
	rf, err := os.Create(filepath.Join(o.results, "run.txt"))
	if err != nil {
		return nil, err
	}
	defer rf.Close()
	h := newLineHandler(o.logWriter(rf), o.logLevel, o.epoch, "", "")
	rn := &runner{o: o, h: h, log: slog.New(h)}
	selected, err := filter(xs, o)
	if err != nil {
		rn.fatal("select", err)
		return nil, err
	}
	var order []string
	for _, x := range selected {
		order = append(order, x.identity().ID)
	}
	rn.info("select", "selection", "domains", o.domains, "ids", o.ids, "count", len(selected))
	rn.info("order", "order", "ids", order)
	if !o.ignoreRequires {
		for _, req := range o.requires {
			if err := checkRequired(req); err != nil {
				rn.fatal("requires", err)
				return nil, err
			}
			rn.info("requires", "requires check passed", "path", req)
		}
	}
	done := map[string]status{} // statuses of this run
	counts := map[status]int{}
	var out []result
	for _, x := range selected {
		skip := ""
		for _, d := range x.identity().DependsOn {
			st, ok := done[d]
			if !ok {
				st = previousStatus(o.results, d)
			}
			if st != statusPass {
				skip = "dependency " + d + " not PASS"
				break
			}
		}
		r, err := rn.runOne(x, skip)
		if err != nil {
			return out, err
		}
		done[r.ID] = r.Status
		counts[r.Status]++
		out = append(out, r)
		fmt.Fprintf(o.out, "%-7s %s %s %dms\n", r.Status, r.ID, r.Name, r.DurationMS)
	}
	if err := writeSummary(o.results, out); err != nil {
		return out, err
	}
	rn.info("summary", "summary written", "dir", o.results)
	fmt.Fprintln(o.out, countsLine(counts))
	return out, nil
}

// runner holds what every experimentation of a run shares.
type runner struct {
	o   options
	h   *lineHandler
	log *slog.Logger // run.txt
}

// info writes a run-level line under the given step.
func (rn *runner) info(step, msg string, args ...any) {
	rn.h.setStep(step)
	rn.log.Info(msg, args...)
}

// fatal writes the error that stops the run, at level F. The caller returns
// the same error to the console: run.txt keeps the record of the run.
func (rn *runner) fatal(step string, err error) {
	rn.h.setStep(step)
	rn.log.Log(context.Background(), LevelFatal, err.Error())
}

// logWriter returns w and, when verbose, the console too.
func (o options) logWriter(w io.Writer) io.Writer {
	if o.verbose {
		return io.MultiWriter(w, o.stderr)
	}
	return w
}

// runOne runs Setup, Run and Teardown of x (or only a SKIP step when skip is
// set) and writes <ID>_<name>.txt and .json.
func (rn *runner) runOne(x Experimentation, skip string) (result, error) {
	i := x.identity()
	base := filepath.Join(rn.o.results, i.ID+"_"+i.Name)
	f, err := os.Create(base + ".txt")
	if err != nil {
		return result{}, err
	}
	defer f.Close()
	e := newE(rn.o.logWriter(f), rn.o, i.Domain, i.ID)
	start := time.Now()
	e.logger.Info("experimentation start", "name", i.Name, "description", i.Description)
	if skip != "" {
		e.Skip("dependencies", skip)
	} else {
		ok := true
		if h, has := x.(Setuper); has {
			ok = e.protect("setup", func() error { return h.Setup(e) }) == nil
		}
		if ok {
			e.protect("run", func() error { x.Run(e); return nil })
		}
		if h, has := x.(Teardowner); has {
			e.protect("teardown", func() error { h.Teardown(e); return nil })
		}
	}
	r := result{
		ID: i.ID, Name: i.Name, Domain: i.Domain, Description: i.Description, Status: aggregate(e.steps),
		Start: start, DurationMS: time.Since(start).Milliseconds(),
		Steps: slices.Clone(e.steps), Measures: slices.Clone(e.measures),
	}
	if r.Steps == nil { // JSON: [] and not null
		r.Steps = []step{}
	}
	if r.Measures == nil {
		r.Measures = []measure{}
	}
	e.logger.Log(context.Background(), levelOf(r.Status), "experimentation end", "status", r.Status, "duration_ms", r.DurationMS)
	return r, writeJSON(base+".json", r)
}
