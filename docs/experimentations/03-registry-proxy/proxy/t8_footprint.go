package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// Footprint is experimentation T8: size and dependencies of the proxy.
type Footprint struct{ base }

var _ = experiment.Register(&Footprint{base{Info: experiment.Info{
	ID: "T8", Name: "footprint", Domain: "footprint",
	Description: "Size of a standalone proxy binary (template parser + proxy), its packages and modules, and its idle memory.",
}}})

// standalone is the smallest program around the proxy: it reads a template,
// resolves the credentials, starts the proxy and prints its port.
const standalone = `package main

import (
	"fmt"
	"os"

	"la-boiste/experimentations/registryproxy/internal/gabarit"
	"la-boiste/experimentations/registryproxy/internal/proxy"
)

func main() {
	src, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	regs, err := gabarit.Parse(src, os.Args[1])
	if err != nil {
		panic(err)
	}
	var rs []proxy.Registry
	for _, r := range regs {
		user, read, _ := r.Auth.Credential()
		pw, err := read()
		if err != nil {
			panic(err)
		}
		rs = append(rs, proxy.Registry{Host: r.Host, URL: r.URL, Username: user, Password: gabarit.Secret(pw), Push: r.Push})
	}
	p, err := proxy.Start(proxy.Config{Registries: rs})
	if err != nil {
		panic(err)
	}
	fmt.Println(p.Port())
	select {}
}
`

// Run builds the standalone program in a temporary directory of the module.
func (x *Footprint) Run(e *experiment.E) {
	var dir, bin string
	if e.Step("write-standalone", func() (err error) {
		if dir, err = os.MkdirTemp(".", ".t8-"); err != nil {
			return err
		}
		x.onCleanup(func() { os.RemoveAll(dir) })
		bin = filepath.Join(dir, "lb-registry-proxy")
		return os.WriteFile(filepath.Join(dir, "main.go"), []byte(standalone), 0o600)
	}) != nil {
		return
	}
	pkg := "./" + filepath.ToSlash(dir)
	for _, b := range []struct{ step, ldflags, out string }{{"build", "", bin}, {"build-stripped", "-s -w", bin + "-stripped"}} {
		e.Step(b.step, func() error {
			if _, err := e.Exec(b.step, "go", "build", "-trimpath", "-ldflags="+b.ldflags, "-o", b.out, pkg); err != nil {
				return err
			}
			st, err := os.Stat(b.out)
			if err != nil {
				return err
			}
			e.Measure(b.step+"-size", float64(st.Size())/(1<<20), "MiB")
			return nil
		})
	}
	for _, c := range []struct{ step, pkg string }{{"deps-standalone", pkg}, {"deps-proxy-only", "./internal/proxy"}} {
		e.Step(c.step, func() error {
			out, err := e.Exec(c.step, "go", "list", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}} {{if .Module}}{{.Module.Path}}{{end}}{{end}}", c.pkg)
			if err != nil {
				return err
			}
			all, err := e.Exec(c.step+"-all", "go", "list", "-deps", c.pkg)
			if err != nil {
				return err
			}
			var mods []string
			pkgs := 0
			for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
				f := strings.Fields(l)
				if len(f) == 0 {
					continue
				}
				pkgs++
				if len(f) == 2 && !slices.Contains(mods, f[1]) {
					mods = append(mods, f[1])
				}
			}
			slices.Sort(mods)
			e.Measure(c.step+"-packages", float64(len(strings.Fields(all))), "count")
			e.Measure(c.step+"-non-std-packages", float64(pkgs), "count")
			e.Measure(c.step+"-modules", float64(len(mods)), "count")
			x.logf(e, "%s modules: %s", c.step, strings.Join(mods, " "))
			return nil
		})
	}
	e.Step("idle-rss", func() error {
		tpl := filepath.Join(dir, "empty.cue")
		if err := os.WriteFile(tpl, []byte("x: 1\n"), 0o600); err != nil {
			return err
		}
		cmd := exec.Command(bin, tpl)
		out, err := cmd.StdoutPipe()
		if err != nil {
			return err
		}
		if err := cmd.Start(); err != nil {
			return err
		}
		defer func() { cmd.Process.Kill(); cmd.Wait() }() //nolint:errcheck // the program started here
		line, err := bufio.NewReader(out).ReadString('\n')
		if err != nil {
			return fmt.Errorf("no port printed: %w", err)
		}
		x.logf(e, "standalone proxy listening on port %s", strings.TrimSpace(line))
		time.Sleep(time.Second)
		ps, err := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(cmd.Process.Pid)).Output()
		if err != nil {
			return err
		}
		kb, err := strconv.Atoi(strings.TrimSpace(string(ps)))
		if err != nil {
			return err
		}
		e.Measure("idle-rss", float64(kb)/1024, "MiB")
		return nil
	})
}
