package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"la-boiste/experimentations/registryproxy/internal/fakeup"
	"la-boiste/experimentations/registryproxy/internal/proxy"
	"la-boiste/experimentations/registryproxy/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// NoLeak is experimentation T6: no registry credential leaves the host process.
type NoLeak struct{ base }

var _ = experiment.Register(&NoLeak{base{Info: experiment.Info{
	ID: "T6", Name: "no-leak", Domain: "secrets", DependsOn: []string{"T1"},
	Description: "After pulls and pushes with a right credential and failures with a wrong one, no registry secret (password, Basic value, Bearer token) is in the VM (files, environment, processes), in the client errors, in the proxy responses (headers and bodies) or in the proxy log; each scan finds a planted control. The result files are scanned by T13.",
}}})

// scanFiles lists the files of the VM that hold a needle of /dev/shm/needles.
// /proc, /sys, /dev and /usr are left out (busybox grep has no --exclude-dir);
// /var holds the docker image store and the dockerd log.
const scanFiles = `grep -raFl -f /dev/shm/needles /etc /root /run /tmp /var /home /opt /srv /certs /usr/local/share 2>/dev/null | head -20`

// scanEnv counts the lines of the environment, process list, process
// environments and command lines that hold a needle.
const scanEnv = `(env; ps -ef 2>/dev/null; cat /proc/[0-9]*/environ /proc/[0-9]*/cmdline 2>/dev/null | tr '\0' '\n') | grep -aF -f /dev/shm/needles | wc -l`

// vmLeaks looks for the needles in the files, environment and processes of
// the VM, after a positive control of each scan. The needles go in a file:
// the logged commands do not hold them.
func (b *base) vmLeaks(e *experiment.E, v *vm.VM, needles []string) error {
	if err := b.vmOK(e, v, "mkdir -p /dev/shm"); err != nil {
		return err
	}
	if err := v.WriteFile(bg, "/dev/shm/needles", []byte(strings.Join(needles, "\n")+"\n")); err != nil {
		return err
	}
	if err := v.WriteFile(bg, "/tmp/planted.txt", []byte("x "+needles[0]+" y\n")); err != nil {
		return err
	}
	r, err := b.sh(e, v, scanFiles, 4*time.Minute)
	if err != nil {
		return err
	}
	if !strings.Contains(r.Stdout, "/tmp/planted.txt") {
		return fmt.Errorf("control: the file scan did not find a planted secret: %q", trunc(r.Out(), 200))
	}
	// Control of the environment scan; v.Exec does not log the needle.
	if r, err = v.Exec(bg, "LB_PLANT="+shQuote(needles[0])+" sh -c "+shQuote(scanEnv), time.Minute); err != nil {
		return err
	}
	if n := strings.TrimSpace(r.Stdout); n == "" || n == "0" {
		return errors.New("control: the environment scan did not find a planted secret")
	}
	if r, err = b.sh(e, v, "rm -f /tmp/planted.txt; "+scanFiles+"; "+scanEnv, 4*time.Minute); err != nil {
		return err
	}
	if strings.TrimSpace(r.Stdout) != "0" {
		return fmt.Errorf("secret in the VM: %s", trunc(r.Out(), 300))
	}
	return nil
}

// responses collects every response of a proxy to its VM.
type responses struct {
	mu           sync.Mutex
	heads, bodes []string // request line, status and headers; body
}

func (r *responses) observe(ex proxy.Exchange) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.heads = append(r.heads, fmt.Sprint(ex.Method, " ", ex.Host, ex.Path, " ", ex.Status, " ", ex.Header))
	r.bodes = append(r.bodes, string(ex.Body))
}

// scan looks for the needles in every response. pathCtl is planted in a
// request path and bodyCtl in an upstream body only.
func (b *base) scanResponses(e *experiment.E, r *responses, needles []string, pathCtl, bodyCtl string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	heads, bodies := strings.Join(r.heads, "\n"), strings.Join(r.bodes, "\n")
	b.logf(e, "%d proxy responses scanned (%d body bytes)", len(r.heads), len(bodies))
	if pathCtl != "" && !findNeedle(heads, []string{pathCtl}) {
		return errors.New("control: the response scan did not see the planted path")
	}
	if !findNeedle(bodies, []string{bodyCtl}) || findNeedle(heads, []string{bodyCtl}) {
		return errors.New("control: the response scan did not see the string planted in a body")
	}
	if findNeedle(heads+bodies, needles) {
		return errors.New("a secret is in a proxy response")
	}
	return nil
}

// resultsDir is the --results flag of the program (default "results").
func resultsDir() string {
	for i, a := range os.Args {
		if v, ok := strings.CutPrefix(a, "--results="); ok {
			return v
		}
		if a == "--results" && i+1 < len(os.Args) {
			return os.Args[i+1]
		}
	}
	return "results"
}

// Run authenticates the proxy to fake registries with random secrets.
func (x *NoLeak) Run(e *experiment.E) {
	good, wrong, real := "lbgood-"+randHex(12), "lbwrong-"+randHex(12), "lbreal-"+randHex(12)
	ctl, bodyCtl := "lbctl-"+randHex(8), "lbbody-"+randHex(8)
	b64 := func(s string) string { return base64.StdEncoding.EncodeToString([]byte("ci:" + s)) }
	needles := []string{good, b64(good), wrong, b64(wrong), real, b64(real)}
	upGood := fakeup.NewBearer("ci", good)
	x.onCleanup(upGood.Close)
	upBad := x.fakeUpstream("ci", real)

	var seen responses
	defer func() {
		bearers, _ := upGood.Tokens()
		x.secrets(e, append(bearers, needles...)...)
	}()
	if e.Step("seed-upstreams", func() error {
		for _, tag := range []string{"v1", bodyCtl} { // the tag list body holds bodyCtl
			if _, err := upGood.Push("team/app", tag); err != nil {
				return err
			}
		}
		_, err := upBad.Push("team/app", "v1")
		return err
	}) != nil {
		return
	}
	x.setEnv("LB_T6_GOOD", good)
	x.setEnv("LB_T6_WRONG", wrong)
	var p *proxy.Proxy
	if e.Step("start-proxy", func() (err error) {
		p, err = x.startProxy(e, "t6.cue", gabaritSrc("T6_no-leak.cue"), map[string]string{"good": upGood.URL(), "bad": upBad.URL()}, func(c *proxy.Config) {
			c.OnResponse = seen.observe
		})
		return
	}) != nil {
		return
	}
	var v *vm.VM
	var gw string
	if e.Step("start-vm-dockerd", func() (err error) { v, gw, err = x.dockerVM(e, "lb-r-t6", p); return }) != nil {
		return
	}

	var clientErrors []string
	e.Step("use-right-and-wrong-credentials", func() error {
		if err := x.vmOK(e, v, "docker pull good.example.com/team/app:v1"); err != nil {
			return err
		}
		if err := x.localImage(e, v, "good.example.com/team/new:v1", "bad.example.com/team/new:v1"); err != nil {
			return err
		}
		if err := x.vmOK(e, v, "docker push good.example.com/team/new:v1"); err != nil {
			return err
		}
		// The control needle goes into a request path: the response scan must see it.
		for _, cmd := range []string{"docker pull bad.example.com/team/app:v1", "docker push bad.example.com/team/new:v1", "docker pull good.example.com/" + ctl + "/x:1"} {
			out, err := x.vmFails(e, v, cmd)
			if err != nil {
				return err
			}
			clientErrors = append(clientErrors, out)
		}
		if got, err := x.tlsGet(e, v, gw, p, "GET", "good.example.com", "/v2/team/app/tags/list"); err != nil || !strings.Contains(got, " 200 ") {
			return fmt.Errorf("tags/list: %q %v", got, err)
		}
		_, denied, _ := upBad.Stats()
		x.logf(e, "the wrong credential was refused %d times by the upstream", denied)
		if denied == 0 {
			return errors.New("control: the upstream never refused the wrong credential")
		}
		return nil
	})
	bearers, _ := upGood.Tokens()
	needles = append(needles, bearers...)
	e.Step("bearer-tokens-issued", func() error {
		x.logf(e, "%d Bearer tokens issued by the upstream", len(bearers))
		if len(bearers) == 0 {
			return errors.New("control: no Bearer token was issued")
		}
		return nil
	})
	e.Step("no-secret-in-vm", func() error { return x.vmLeaks(e, v, needles) })
	e.Step("no-secret-in-client-errors", func() error {
		all := strings.Join(clientErrors, "\n")
		if !findNeedle(all, []string{ctl}) {
			return errors.New("control: the client errors do not hold the planted path")
		}
		if findNeedle(all, needles) {
			return errors.New("a secret is in a client error")
		}
		return nil
	})
	e.Step("no-secret-in-proxy-responses", func() error { return x.scanResponses(e, &seen, needles, ctl, bodyCtl) })
	e.Step("no-secret-in-proxy-log", func() error {
		logs := x.logText()
		// Control: a line that the proxy itself wrote, for the request whose path holds ctl.
		if !slices.ContainsFunc(strings.Split(logs, "\n"), func(l string) bool {
			return strings.HasPrefix(l, "proxy: ") && strings.Contains(l, "path=/v2/"+ctl+"/x/manifests/1")
		}) {
			return errors.New("control: the log scan did not see the proxy log line of the planted path")
		}
		if findNeedle(logs, needles) {
			return errors.New("a secret is in the proxy log or a logged command")
		}
		return nil
	})
}
