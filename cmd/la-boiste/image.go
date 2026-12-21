package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"la-boiste/internal/approve"
	"la-boiste/internal/config"
	"la-boiste/internal/image"

	"golang.org/x/term"
)

func (e *environment) imageOptions() image.Options { return image.Options{ConfigFile: e.file} }

// buildImages builds the images that are not built yet, and warns about a
// stale one. It never rebuilds a stale image: la-boiste rebuild does.
func (e *environment) buildImages(ctx context.Context) error {
	for _, t := range e.imageTargets() {
		if st, err := image.State(e.dir, t.name, t.img, e.imageOptions()); err != nil {
			return err
		} else if st == "missing" {
			if err := e.buildOne(ctx, t, "not built yet"); err != nil {
				return err
			}
		}
	}
	return nil
}

// buildOne builds one image and shows it the same way for build, start and
// rebuild: a line with a spinner, the step and the time in a terminal, the log in a
// file of the state directory, and the end of the log when the build fails.
func (e *environment) buildOne(ctx context.Context, t imageTarget, reason string) error {
	logPath := e.dir.F("build-" + t.name + ".log")
	f, err := os.Create(logPath)
	if err != nil {
		return err
	}
	defer f.Close()
	e.head()
	o := e.imageOptions()
	sp := &spinner{w: f}
	o.Log = sp
	start := time.Now()
	stop := sp.run(t.name, reason, start)
	_, err = image.Rebuild(ctx, e.dir, t.name, t.img, o)
	stop()
	if err != nil {
		e.say(step{'x', "Image", t.name, "Failed", took(start)})
		fmt.Printf("%s\n        %s\n", out.s("2", strings.ReplaceAll(tail(logPath, 10), "\n    ", "\n        ")), out.s("2", "full log: "+home(logPath)))
		first, _, _ := strings.Cut(err.Error(), "\n")
		return fmt.Errorf("the image '%s' did not build (%s). Nothing was started.", t.name, first)
	}
	detail := took(start)
	if h := image.Built(e.dir, t.name); len(h) >= 12 {
		detail += "   " + h[:12]
		if sz := image.Size(image.Ref(e.dir, t.name)); sz != "" {
			detail += " · " + sz
		}
	}
	e.say(step{'o', "Image", t.name, "Built", detail})
	return nil
}

// build builds the missing and the stale images and starts nothing: the next
// start uses them. The log of each build is a file of the state directory; the
// end of it is shown when a build fails.
func (e *environment) build(args []string) error {
	var all bool
	if _, err := parseFlags("build", takeAllows(args), 0, func(fs *flag.FlagSet) { fs.BoolVar(&all, "all", false, "") }); err != nil {
		return err
	}
	if err := e.checkOwner(); err != nil {
		return err
	}
	ctx := context.Background()
	e.imagesOnly = true // a build shows its images only, not the rest of the plan
	e.verb = "Building"
	if err := e.validate("build", func() map[string]string { return e.pendingBuilds(all) }, false); err != nil {
		return err
	}
	if err := e.resolveHostKeys(ctx, false); err != nil {
		return err
	}
	approve.Install(e.dir)

	var built, skipped int
	for _, t := range e.imageTargets() {
		st, err := image.State(e.dir, t.name, t.img, e.imageOptions())
		if err != nil {
			return err
		}
		reason := map[string]string{"missing": "not built yet", "stale": "its inputs changed"}[st]
		switch {
		case st == "reference":
			e.say(step{'-', "Image", t.name, "Existing", "nothing to build: " + t.img.Ref})
			skipped++
			continue
		case st == "current" && !all:
			h := image.Built(e.dir, t.name)
			e.say(step{'-', "Image", t.name, "Up to date", h[:min(12, len(h))]})
			skipped++
			continue
		case st == "current":
			reason = "--all"
		}
		if err := e.buildOne(ctx, t, reason); err != nil {
			return err
		}
		built++
	}
	fmt.Printf("\n%s built, %d up to date. la-boiste start uses %s.\n", out.s("1;32", fmt.Sprintf("%d", built)+" image(s)"), skipped, map[bool]string{true: "it", false: "them"}[built+skipped == 1])
	return nil
}

// tail gives the last n lines of a file, indented.
func tail(path string, n int) string {
	b, _ := os.ReadFile(path)
	l := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(l) > n {
		l = l[len(l)-n:]
	}
	return "    " + strings.Join(l, "\n    ")
}

// spinner is the log of a build: it writes to the log file and keeps the last
// step the builder reported ("[dev 4/5] RUN ..."). On a terminal, run draws that
// step with a spinner and the time elapsed on one line.
type spinner struct {
	w    io.Writer
	mu   sync.Mutex
	step string
	part string // the end of the last write, with no new line yet
}

func (s *spinner) Write(b []byte) (int, error) {
	s.mu.Lock()
	s.part += string(b)
	for {
		i := strings.IndexByte(s.part, '\n')
		if i < 0 {
			break
		}
		if _, rest, ok := strings.Cut(s.part[:i], "build: ["); ok {
			s.step = "[" + rest
		}
		s.part = s.part[i+1:]
	}
	s.mu.Unlock()
	return s.w.Write(b)
}

// run draws the spinner until the returned function is called. Off a terminal,
// it draws nothing.
func (s *spinner) run(name, reason string, start time.Time) (stop func()) {
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		return func() {}
	}
	done, ended := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(ended)
		frames := []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")
		width, _, _ := term.GetSize(int(os.Stdout.Fd()))
		t := time.NewTicker(100 * time.Millisecond)
		defer t.Stop()
		for i := 0; ; i++ {
			s.mu.Lock()
			step := s.step
			s.mu.Unlock()
			head := fmt.Sprintf("  %c %-8s %-14s Building   %s  ", frames[i%len(frames)], "Image", name, time.Since(start).Round(time.Second))
			if r := []rune(step); width > 4 && len([]rune(head))+len(r) > width-1 {
				step = string(r[:max(0, width-2-len([]rune(head)))]) + "…"
			}
			l := fmt.Sprintf("  %s %s %-14s %s   %s  %s", out.s("36", string(frames[i%len(frames)])), out.s("1", fmt.Sprintf("%-8s", "Image")), name,
				out.s("1;33", "Building"), time.Since(start).Round(time.Second), out.s("2", step))
			fmt.Printf("\r\x1b[2K%s", l)
			select {
			case <-done:
				fmt.Print("\r\x1b[2K")
				return
			case <-t.C:
			}
		}
	}()
	return func() { close(done); <-ended }
}

// pendingBuilds names the images that start or build must build, with why: the
// missing ones, the stale ones, and all with all.
func (e *environment) pendingBuilds(all bool) map[string]string {
	out := map[string]string{}
	for _, t := range e.imageTargets() {
		st, _ := image.State(e.dir, t.name, t.img, e.imageOptions())
		switch {
		case st == "missing":
			out[t.name] = "not built yet"
		case st == "stale":
			out[t.name] = "its inputs changed"
		case st == "current" && all:
			out[t.name] = "--all"
		}
	}
	return out
}

// toBuild names the images that rebuild will build (only: those; nil: all that
// are built from a file), with why.
func (e *environment) toBuild(only map[string]bool) map[string]string {
	out := map[string]string{}
	for _, t := range e.imageTargets() {
		if t.img.Ref == "" && (only == nil || only[t.name]) {
			out[t.name] = "rebuild"
			if st, _ := image.State(e.dir, t.name, t.img, e.imageOptions()); st == "stale" {
				out[t.name] = "its inputs changed"
			}
		}
	}
	return out
}

type imageTarget struct {
	name string
	img  config.Image
}

func (e *environment) imageTargets() []imageTarget {
	out := []imageTarget{{image.Sandbox, e.spec.Sandbox.Image}}
	for _, n := range keys(e.spec.Toolset.MCP.Servers) {
		out = append(out, imageTarget{"mcp-" + n, e.spec.Toolset.MCP.Servers[n].Image})
	}
	return out
}
