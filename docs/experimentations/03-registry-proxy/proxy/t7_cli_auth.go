package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"la-boiste/experimentations/registryproxy/internal/fakeup"
	"la-boiste/experimentations/registryproxy/internal/proxy"
	"la-boiste/experimentations/registryproxy/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// CLIAuth is experimentation T7: the credential comes from a command.
type CLIAuth struct{ base }

var _ = experiment.Register(&CLIAuth{base{Info: experiment.Info{
	ID: "T7", Name: "cli-auth", Domain: "auth", DependsOn: []string{"T1"},
	Description: "The password comes from fnox, gh or gcloud (fakes) against fake Bearer registries. The VM pulls and pushes; after the token expires (upstream 401) the command runs again once, for pull, for push, and in the middle of a layer upload (body request refused); a failing command gives an error without its output; the tokens stay on the host and are in no proxy response.",
}}})

// cliRegistry is one registry of the template and the command that gives its token.
type cliRegistry struct {
	name, cli, user, host string // host: what the VM calls the registry
	push                  bool
	up                    *fakeup.Upstream
	want                  map[string]string // tag -> digest
}

// Run uses Bearer registries that accept only the current token of their command.
func (x *CLIAuth) Run(e *experiment.E) {
	var dir string
	if e.Step("write-fake-clis", func() (err error) { dir, err = x.fakeCLIs(); return }) != nil {
		return
	}
	file := func(c, n string) string { return filepath.Join(dir, "state-"+c, n) }
	read := func(c, n string) string { b, _ := os.ReadFile(file(c, n)); return string(b) }
	calls := func(c string) int { return strings.Count(read(c, "calls"), "run") }
	// expire revokes the tokens: the registries refuse them from now on.
	expire := func() {
		for _, c := range cliNames {
			os.Remove(file(c, "token"))
		}
		time.Sleep(1100 * time.Millisecond) // the proxy runs a command at most once a second
	}
	regs := []*cliRegistry{
		{name: "cli", cli: "fnox", user: "ci", host: "cli.example.com", push: true},
		{name: "gcp", cli: "gcloud", user: "oauth2accesstoken", host: "europe-docker.pkg.dev"},
		{name: "ghcr", cli: "gh", user: "x-access-token", host: "ghcr.io", push: true},
	}
	bodyCtl := "lbbody-" + randHex(8)
	urls := map[string]string{}
	if e.Step("upstream-images", func() error {
		for _, r := range regs {
			r.up = fakeup.NewRotating(r.user, func() string { return read(r.cli, "token") })
			x.onCleanup(r.up.Close)
			if err := exec.Command(filepath.Join(dir, r.cli)).Run(); err != nil { // mint a token to seed the registry
				return err
			}
			r.want = map[string]string{}
			for _, tag := range []string{"v1", "v2", "v3"} {
				d, err := r.up.Push("team/app", tag)
				if err != nil {
					return err
				}
				r.want[tag] = d.String()
			}
			if r.name == "cli" { // its tag list body holds bodyCtl
				if _, err := r.up.Push("team/app", bodyCtl); err != nil {
					return err
				}
			}
			os.Remove(file(r.cli, "calls"))
			urls[r.name] = r.up.URL()
		}
		return nil
	}) != nil {
		return
	}
	var seen responses
	// tokens are the command tokens, their Basic values and the Bearer tokens.
	tokens := func() (needles []string) {
		for _, r := range regs {
			for _, tok := range strings.Fields(read(r.cli, "minted")) {
				needles = append(needles, tok, basic(r.user, tok))
			}
			if r.up != nil {
				bearers, _ := r.up.Tokens()
				needles = append(needles, bearers...)
			}
		}
		return needles
	}
	defer func() { x.secrets(e, tokens()...) }()
	ran := func(n int, list ...*cliRegistry) error {
		for _, r := range list {
			x.logf(e, "%s ran %d times so far", r.cli, calls(r.cli))
			if calls(r.cli) != n {
				return fmt.Errorf("%s ran %d times, want %d", r.cli, calls(r.cli), n)
			}
		}
		return nil
	}
	var p *proxy.Proxy
	if e.Step("start-proxy-runs-each-cli-once", func() (err error) {
		// The fnox config is a relative path: it is relative to the template file.
		if p, err = x.startProxy(e, filepath.Join(dir, "template.cue"), gabaritSrc("T7_cli-auth.cue"), urls, func(c *proxy.Config) { c.OnResponse = seen.observe }); err != nil {
			return err
		}
		return ran(1, regs...)
	}) != nil {
		return
	}
	var v *vm.VM
	var gw string
	if e.Step("start-vm-dockerd", func() (err error) { v, gw, err = x.dockerVM(e, "lb-r-t7", p); return }) != nil {
		return
	}
	pull := func(r *cliRegistry, tag string) error {
		ref := r.host + "/team/app:" + tag
		if err := x.vmOK(e, v, "docker pull "+ref); err != nil {
			return err
		}
		got, err := x.repoDigest(e, v, ref)
		if err == nil && got != r.want[tag] {
			err = fmt.Errorf("%s: digest %s, registry %s", ref, got, r.want[tag])
		}
		return err
	}
	push := func(r *cliRegistry, tag string) error {
		ref := r.host + "/team/pushed:" + tag
		if err := x.vmOK(e, v, "head -c 4096 /dev/urandom > /tmp/root/data && tar -C /tmp/root -c . | docker import - "+ref+" && docker push "+ref); err != nil {
			return err
		}
		got, err := x.repoDigest(e, v, ref)
		if err != nil {
			return err
		}
		upd, err := remoteDigest(r.up.Host()+"/team/pushed:"+tag, r.user, read(r.cli, "token"))
		if err == nil && got != upd {
			err = fmt.Errorf("%s: registry digest %s, pushed %s", r.name, upd, got)
		}
		return err
	}
	var pushers []*cliRegistry
	for _, r := range regs {
		if r.push {
			pushers = append(pushers, r)
		}
	}

	if e.Step("vm-pull-with-each-cli-token", func() error {
		for _, r := range regs {
			if err := pull(r, "v1"); err != nil {
				return err
			}
		}
		return ran(1, regs...)
	}) != nil {
		return
	}
	e.Step("vm-push-with-fnox-and-gh-tokens", func() error {
		if err := x.vmOK(e, v, "mkdir -p /tmp/root"); err != nil {
			return err
		}
		for _, r := range pushers {
			if err := push(r, "p1"); err != nil {
				return err
			}
		}
		return ran(1, regs...)
	})
	e.Step("expired-tokens-refused-by-registries", func() error {
		old := map[string]string{}
		for _, r := range regs {
			old[r.name] = read(r.cli, "token")
		}
		expire()
		for _, r := range regs {
			_, err := remoteDigest(r.up.Host()+"/team/app:v1", r.user, old[r.name])
			x.logf(e, "old token straight on %s: %v", r.name, err)
			if err == nil || !strings.Contains(err.Error(), "401") {
				return fmt.Errorf("control: %s still accepts the expired token (%v)", r.name, err)
			}
		}
		return nil
	})
	e.Step("pull-after-expiry-renews-once", func() error {
		for _, r := range regs {
			if err := pull(r, "v2"); err != nil {
				return err
			}
		}
		return ran(2, regs...)
	})
	e.Step("push-after-expiry-renews-once", func() error {
		expire()
		for _, r := range pushers {
			if err := push(r, "p2"); err != nil {
				return err
			}
		}
		return ran(3, pushers...)
	})
	e.Step("push-expiry-mid-layer-upload", func() error {
		// The token expires after the upload starts: at the first request
		// with a layer body (PATCH or PUT), before the registry checks it.
		time.Sleep(1100 * time.Millisecond) // the proxy runs a command at most once a second
		for _, r := range pushers {
			var mu sync.Mutex
			var hit string
			r.up.SetHook(func(req *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				if hit == "" && (req.Method == http.MethodPatch || req.Method == http.MethodPut) && strings.Contains(req.URL.Path, "/blobs/uploads/") {
					hit = req.Method + " " + req.URL.Path
					os.Remove(file(r.cli, "token"))
				}
			})
			_, denied0, _ := r.up.Stats()
			err := push(r, "p3")
			r.up.SetHook(nil)
			_, denied, _ := r.up.Stats()
			x.logf(e, "%s: token expired at %q; upstream refusals %d", r.name, hit, denied-denied0)
			if err != nil {
				return err
			}
			if hit == "" || denied == denied0 {
				return fmt.Errorf("control: %s: no body request was refused (hit %q)", r.name, hit)
			}
		}
		return ran(4, pushers...)
	})

	var clientErrors []string
	e.Step("failing-cli-no-output-echo", func() error {
		for _, r := range regs {
			if err := os.WriteFile(file(r.cli, "fail"), nil, 0o600); err != nil {
				return err
			}
			expire()
			out, err := x.vmFails(e, v, "docker pull "+r.host+"/team/app:v3")
			if err != nil {
				return err
			}
			clientErrors = append(clientErrors, out)
			want := fmt.Sprintf("command %q exited with code 1", r.cli)
			if logs := x.logText(); !strings.Contains(logs, "cannot be renewed") || !strings.Contains(logs, want) {
				return fmt.Errorf("the proxy log does not say %q", want)
			}
			// Control: the same pull works when the command works again.
			os.Remove(file(r.cli, "fail"))
			time.Sleep(1100 * time.Millisecond)
			if err := pull(r, "v3"); err != nil {
				return err
			}
		}
		for _, c := range cliNames {
			if findNeedle(strings.Join(clientErrors, "\n")+x.logText(), strings.Fields(read(c, "minted"))) {
				return errors.New("an error or the log echoes the output of a command")
			}
		}
		return nil
	})

	e.Step("no-token-in-proxy-responses", func() error {
		if got, err := x.tlsGet(e, v, gw, p, "GET", "cli.example.com", "/v2/team/app/tags/list"); err != nil || !strings.Contains(got, " 200 ") {
			return fmt.Errorf("tags/list: %q %v", got, err)
		}
		return x.scanResponses(e, &seen, tokens(), "/v2/team/app/manifests/v3", bodyCtl)
	})

	needles := tokens()
	e.Step("no-token-in-vm", func() error {
		x.logf(e, "%d needles (command tokens, Basic values, Bearer tokens)", len(needles))
		return x.vmLeaks(e, v, needles)
	})
	e.Step("no-token-in-host-argv", func() error {
		out, err := exec.Command("ps", "-axww", "-o", "command=").Output()
		if err != nil {
			return err
		}
		// The snapshots are not logged: they hold the processes of the user.
		ps := string(out)
		for _, c := range cliNames {
			snap := read(c, "ps")
			if !strings.Contains(snap, filepath.Join(dir, c)) {
				return fmt.Errorf("control: the snapshots of %s do not show it running", c)
			}
			ps += snap
		}
		if findNeedle(ps, needles) {
			return errors.New("a token is in the argument list of a process")
		}
		return nil
	})
}
