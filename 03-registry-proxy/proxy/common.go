package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"

	"la-boiste/experimentations/registryproxy/internal/fakeup"
	"la-boiste/experimentations/registryproxy/internal/gabarit"
	"la-boiste/experimentations/registryproxy/internal/proxy"
	"la-boiste/experimentations/registryproxy/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// bg is the context of the VM calls.
var bg = context.Background()

// hubRef is the only image pulled from Docker Hub (anonymous limit: 100
// pulls per 6 hours and per IP).
const hubRef = "alpine:3.21"

// gabarits holds the CUE templates of the experimentations, one file each.
//
//go:embed T*.cue
var gabarits embed.FS

// gabaritSrc returns a template file. vals are name, value pairs: each one sets
// a hidden field that the file declares.
func gabaritSrc(file string, vals ...string) string {
	b, err := gabarits.ReadFile(file)
	if err != nil {
		panic(err) // embedded: a missing file is a programming error
	}
	s := string(b)
	for i := 0; i < len(vals); i += 2 {
		s += fmt.Sprintf("%s: %q\n", vals[i], vals[i+1])
	}
	return s
}

// base is embedded by every experimentation. Teardown runs the cleanups in
// reverse order, also after a failure.
type base struct {
	experiment.Info
	cleanups []func()

	mu   sync.Mutex
	logs []string // every line this experimentation wrote through logf
}

var _ experiment.Teardowner = (*base)(nil)

func (b *base) Teardown(*experiment.E) {
	for _, f := range slices.Backward(b.cleanups) {
		f()
	}
	b.cleanups = nil
}

func (b *base) onCleanup(f func()) { b.cleanups = append(b.cleanups, f) }

// logf logs a line to the result file and keeps it for the leak scans.
func (b *base) logf(e *experiment.E, format string, args ...any) {
	s := fmt.Sprintf(format, args...)
	b.mu.Lock()
	b.logs = append(b.logs, s)
	b.mu.Unlock()
	e.Log("%s", s)
}

func (b *base) logText() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.Join(b.logs, "\n")
}

// fakeUpstream starts a fake registry (basic auth, or anonymous with user ""),
// closed at Teardown.
func (b *base) fakeUpstream(user, pass string) *fakeup.Upstream {
	u := fakeup.New(user, pass)
	b.onCleanup(u.Close)
	return u
}

// parseTemplate reads a template with the real parser.
func parseTemplate(file, src string) ([]gabarit.Registry, error) {
	return gabarit.Parse([]byte(src), file)
}

// resolve reads the credential of each registry, as `la-boiste up` would. urls
// is the test seam: registry name -> upstream URL (a local registry). The
// template keeps its real url; only the dial target changes.
func resolve(regs []gabarit.Registry, urls map[string]string) ([]proxy.Registry, error) {
	var out []proxy.Registry
	for _, r := range regs {
		user, read, renewable := r.Auth.Credential()
		pw, err := read()
		if err != nil {
			return nil, fmt.Errorf("registry %q: %w", r.Name, err)
		}
		p := proxy.Registry{Host: r.Host, URL: r.URL, Username: user, Password: gabarit.Secret(pw), Push: r.Push}
		if u, ok := urls[r.Name]; ok {
			p.URL = u
		}
		if renewable {
			p.Renew = func() (gabarit.Secret, error) { v, err := read(); return gabarit.Secret(v), err }
		}
		out = append(out, p)
	}
	for n := range urls {
		if !slices.ContainsFunc(regs, func(r gabarit.Registry) bool { return r.Name == n }) {
			return nil, fmt.Errorf("no registry %q in the template", n)
		}
	}
	return out, nil
}

// startProxy parses the template, resolves the credentials and starts the
// proxy of one VM, stopped at Teardown. Its log goes to the result file.
func (b *base) startProxy(e *experiment.E, file, src string, urls map[string]string, tune func(*proxy.Config)) (*proxy.Proxy, error) {
	regs, err := parseTemplate(file, src)
	if err != nil {
		return nil, err
	}
	rs, err := resolve(regs, urls)
	if err != nil {
		return nil, err
	}
	c := proxy.Config{Registries: rs, Logf: func(f string, a ...any) { b.logf(e, "proxy: "+f, a...) }}
	if tune != nil {
		tune(&c)
	}
	p, err := proxy.Start(c)
	if err != nil {
		return nil, err
	}
	b.onCleanup(p.Close)
	trackToken(p)
	var hosts []string
	for _, r := range rs {
		hosts = append(hosts, fmt.Sprintf("%s(push=%v)", r.Host, r.Push))
	}
	b.logf(e, "proxy port=%d configured=%v", p.Port(), hosts)
	return p, nil
}

// dockerVM is a VM with dockerd, whose only egress is the proxy port. dockerd
// uses the proxy (daemon.json) and trusts its CA. No registry credential and
// no docker login. It returns the VM and its gateway address.
func (b *base) dockerVM(e *experiment.E, vmName string, p *proxy.Proxy, extraPorts ...int) (*vm.VM, string, error) {
	if err := vm.Ready(bg); err != nil {
		return nil, "", err
	}
	v, err := vm.Create(bg, e, vm.Options{Name: vmName, Image: vm.DockerImage, MemoryMiB: 2048, HostPorts: append([]int{p.Port()}, extraPorts...)})
	if err != nil {
		return nil, "", err
	}
	b.onCleanup(func() {
		if err := v.Delete(bg); err != nil {
			e.Warn("cleanup: %v", err)
		}
	})
	gw, err := v.Gateway(bg)
	if err != nil {
		return v, "", err
	}
	if err := v.WriteFile(bg, "/usr/local/share/ca-certificates/la-boiste.crt", p.CAPEM()); err != nil {
		return v, gw, err
	}
	// The proxy URL holds the proxy token: it is written, never logged.
	if err := b.vmOK(e, v, "mkdir -p /etc/docker /run/lb && chmod 700 /run/lb && touch /etc/docker/daemon.json /run/lb/token && chmod 600 /etc/docker/daemon.json /run/lb/token"); err != nil {
		return v, gw, err
	}
	pu := p.URL(gw).Reveal()
	daemon := fmt.Sprintf(`{"proxies": {"http-proxy": %q, "https-proxy": %q}}`, pu, pu)
	if err := v.WriteFile(bg, "/etc/docker/daemon.json", []byte(daemon)); err != nil {
		return v, gw, err
	}
	if err := v.WriteFile(bg, "/run/lb/token", []byte(p.Token().Reveal())); err != nil {
		return v, gw, err
	}
	if err := b.vmOK(e, v, "cat /usr/local/share/ca-certificates/la-boiste.crt >> /etc/ssl/certs/ca-certificates.crt"); err != nil {
		return v, gw, err
	}
	if err := b.startDockerd(e, v); err != nil {
		return v, gw, err
	}
	b.logf(e, "dockerd of vm %s uses the proxy (gateway %s, port %d)", vmName, gw, p.Port())
	return v, gw, nil
}

// startDockerd starts dockerd in a dind VM and waits until it answers.
func (b *base) startDockerd(e *experiment.E, v *vm.VM) error {
	steps := []string{
		// cgroup v2 and a tmpfs for the images (overlay on overlay is refused: see 01-sandbox-vm T26).
		"mkdir -p /sys/fs/cgroup; mountpoint -q /sys/fs/cgroup || mount -t cgroup2 none /sys/fs/cgroup",
		"mkdir -p /var/lib/docker && { mountpoint -q /var/lib/docker || mount -t tmpfs -o size=1g tmpfs /var/lib/docker; }",
		"(dockerd > /var/log/dockerd.log 2>&1 &)",
	}
	for _, s := range steps {
		if err := b.vmOK(e, v, s); err != nil {
			return err
		}
	}
	for start := time.Now(); ; time.Sleep(time.Second) {
		r, err := v.Exec(bg, "docker info >/dev/null 2>&1", 20*time.Second)
		if err == nil && r.Code == 0 {
			b.logf(e, "dockerd up in vm %s after %d ms", v.Name, time.Since(start).Milliseconds())
			return nil
		}
		if time.Since(start) > 60*time.Second {
			r, _ := v.Exec(bg, "tail -n 10 /var/log/dockerd.log", 10*time.Second)
			return fmt.Errorf("dockerd not up: %s", trunc(r.Out(), 500))
		}
	}
}

// sh runs a command in the VM and logs it (secrets must not be in cmd).
func (b *base) sh(e *experiment.E, v *vm.VM, cmd string, timeout time.Duration) (vm.Result, error) {
	r, err := v.Exec(bg, cmd, timeout)
	b.logf(e, "vm exec cmd=%q exit=%d out=%q", cmd, r.Code, trunc(r.Out(), 600))
	return r, err
}

func (b *base) vmOK(e *experiment.E, v *vm.VM, cmd string) error {
	r, err := b.sh(e, v, cmd, 5*time.Minute)
	if err == nil && r.Code != 0 {
		err = fmt.Errorf("exit %d: %s", r.Code, trunc(r.Out(), 500))
	}
	return err
}

// vmFails runs cmd, which must fail, and returns its output (the client error).
func (b *base) vmFails(e *experiment.E, v *vm.VM, cmd string) (string, error) {
	r, err := b.sh(e, v, cmd, 5*time.Minute)
	if err != nil {
		return "", err
	}
	if r.Code == 0 {
		return r.Out(), fmt.Errorf("%q worked, want a failure", cmd)
	}
	return r.Out(), nil
}

// repoDigest is the digest that the docker daemon of the VM recorded for ref
// (the digest of the manifest or index that it pulled or pushed).
func (b *base) repoDigest(e *experiment.E, v *vm.VM, ref string) (string, error) {
	r, err := b.sh(e, v, "docker image inspect --format '{{json .RepoDigests}}' "+ref, time.Minute)
	if err != nil {
		return "", err
	}
	repo := ref
	if i := strings.LastIndex(ref, ":"); i > strings.LastIndex(ref, "/") {
		repo = ref[:i]
	}
	for _, f := range strings.FieldsFunc(r.Stdout, func(c rune) bool { return c == '"' || c == '[' || c == ']' || c == ',' }) {
		if n, d, ok := strings.Cut(f, "@"); ok && (n == repo || n == "docker.io/library/"+repo || n == "docker.io/"+repo) {
			return d, nil
		}
	}
	return "", fmt.Errorf("no repo digest for %s in %q", ref, trunc(r.Out(), 300))
}

// localImage makes a small image in the VM without any registry (docker
// import of a one-file root), tagged as each ref.
func (b *base) localImage(e *experiment.E, v *vm.VM, refs ...string) error {
	cmd := "mkdir -p /tmp/root && head -c 4096 /dev/urandom > /tmp/root/data && tar -C /tmp/root -c . | docker import - lb/local:1"
	for _, r := range refs {
		cmd += " && docker tag lb/local:1 " + r
	}
	return b.vmOK(e, v, cmd)
}

// rawProxy sends a raw request to the proxy from the VM (busybox nc) and
// returns the status line. withToken adds the Proxy-Authorization of the VM;
// the request is written to a file, so the token is not in the logged command.
func (b *base) rawProxy(e *experiment.E, v *vm.VM, gw string, p *proxy.Proxy, reqLine string, withToken bool) (string, error) {
	req := reqLine + "\r\nHost: x\r\n"
	if withToken {
		req += "Proxy-Authorization: Basic " + basic(proxy.ProxyUser, p.Token().Reveal()) + "\r\n"
	}
	if err := v.WriteFile(bg, "/run/lb/req", []byte(req+"\r\n")); err != nil {
		return "", err
	}
	r, err := b.sh(e, v, fmt.Sprintf("nc -w 5 %s %d < /run/lb/req | head -n 1", gw, p.Port()), 30*time.Second)
	return strings.TrimSpace(r.Stdout), err
}

// tlsGet sends method path to host through the proxy, inside the TLS tunnel,
// from the VM (openssl s_client), and returns the status line of the answer.
func (b *base) tlsGet(e *experiment.E, v *vm.VM, gw string, p *proxy.Proxy, method, host, path string) (string, error) {
	cmd := fmt.Sprintf(`{ printf '%s %s HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n'; } | timeout 20 openssl s_client -quiet -ign_eof -verify_return_error -CAfile /usr/local/share/ca-certificates/la-boiste.crt -proxy %s:%d -proxy_user %s -proxy_pass file:/run/lb/token -connect %s:443 -servername %s 2>/dev/null | head -n 1`,
		method, path, host, gw, p.Port(), proxy.ProxyUser, host, host)
	r, err := b.sh(e, v, cmd, time.Minute)
	return strings.TrimSpace(r.Stdout), err
}

// engineConf is the containers.conf drop-in of podman and buildah: [engine] env
// gives the proxy URL u to the tool itself; with hide, http_proxy = false keeps
// it out of the containers. Without hide it is the positive control.
func engineConf(u string, hide bool) []byte {
	s := fmt.Sprintf("[engine]\nenv = [%q, %q]\n", "https_proxy="+u, "HTTPS_PROXY="+u)
	if hide {
		s += "[containers]\nhttp_proxy = false\n"
	}
	return []byte(s)
}

var proxyVar = regexp.MustCompile(`(?i)\b(https?|all|no|ftp)_proxy=`)

// envProbe runs cmd, which prints the environment of a container. With leak
// (positive control) the proxy token must be seen there; without, no proxy
// variable and no token. The output can hold the token: it is never logged.
func (b *base) envProbe(e *experiment.E, v *vm.VM, p *proxy.Proxy, what, cmd string, leak bool) error {
	r, err := v.Exec(bg, cmd, 5*time.Minute)
	if err != nil {
		return err
	}
	tok := p.Token().Reveal()
	out := r.Out()
	if r.Code != 0 || !strings.Contains(out, "PATH=") {
		return fmt.Errorf("%s: exit %d, no environment printed: %s", what, r.Code, trunc(strings.ReplaceAll(out, tok, "[TOKEN]"), 600))
	}
	vars, seen := proxyVar.FindAllString(out, -1), strings.Contains(out, tok)
	b.logf(e, "%s: cmd=%q proxy variables %v, proxy token seen=%v (want %v)", what, cmd, vars, seen, leak)
	if seen != leak || (!leak && len(vars) > 0) {
		return fmt.Errorf("%s: proxy variables %v, token seen=%v, want %v", what, vars, seen, leak)
	}
	return nil
}

func basic(user, pass string) string {
	return base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
}

// remoteDigest reads the tag straight from a fake upstream, with its credential.
func remoteDigest(ref, user, pass string) (string, error) {
	r, err := name.ParseReference(ref, name.Insecure)
	if err != nil {
		return "", err
	}
	opts := []remote.Option{}
	if user != "" {
		opts = append(opts, remote.WithAuth(&authn.Basic{Username: user, Password: pass}))
	}
	d, err := remote.Head(r, opts...)
	if err != nil {
		return "", err
	}
	return d.Digest.String(), nil
}

// leak holds what the result scan (T14) looks for in the result files: the secrets of every
// experimentation of this run, and one control string per experimentation.
var leak struct {
	needles  []string
	controls map[string]string // result file name -> control written in it
}

// trackToken registers the proxy token, and its Proxy-Authorization value,
// for the result scan: they are VM credentials.
func trackToken(p *proxy.Proxy) {
	tok := p.Token().Reveal()
	leak.needles = append(leak.needles, tok, basic(proxy.ProxyUser, tok))
}

// secrets registers the secrets of this experimentation for the result scan.
func (b *base) secrets(e *experiment.E, needles ...string) {
	ctl := "lbctl-" + randHex(8)
	b.logf(e, "leak-scan control %s", ctl)
	if leak.controls == nil {
		leak.controls = map[string]string{}
	}
	leak.controls[b.ID+"_"+b.Name] = ctl
	leak.needles = append(leak.needles, needles...)
}

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b) //nolint:errcheck // never fails
	return hex.EncodeToString(b)
}

func findNeedle(hay string, needles []string) bool {
	for _, n := range needles {
		if n != "" && strings.Contains(hay, n) {
			return true
		}
	}
	return false
}

// requireEnv reports the variables that are not set.
func requireEnv(keys ...string) error {
	var missing []string
	for _, k := range keys {
		if os.Getenv(k) == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return errors.New("not set: " + strings.Join(missing, ", "))
	}
	return nil
}

// setEnv sets a variable until Teardown.
func (b *base) setEnv(k, v string) {
	os.Setenv(k, v)
	b.onCleanup(func() { os.Unsetenv(k) })
}

func freePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

// shQuote quotes s for sh.
func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// tokenCLI is a fake credential CLI: it prints the current token and mints one
// when there is none. Removing the token file expires the token. With the file
// "fail" it prints a token on both outputs and fails. It records its arguments
// and the argument lists of the processes of the host while it runs.
const tokenCLI = `#!/bin/sh
d=%s
echo run >>"$d/calls"
echo "$*" >>"$d/args"
ps -axww -o command= >>"$d/ps"
if [ -f "$d/fail" ]; then
  echo "error: login expired (last token $(cat "$d/last"))" >&2
  cat "$d/last"
  exit 1
fi
if [ ! -s "$d/token" ]; then
  umask 077
  printf 'lbcli-%%s' "$(od -An -N16 -tx1 /dev/urandom | tr -d ' \n')" >"$d/token"
  cat "$d/token" >"$d/last"
  { cat "$d/token"; echo; } >>"$d/minted"
fi
cat "$d/token"
`

var cliNames = []string{"fnox", "gh", "gcloud"}

// fakeCLIs writes a fake fnox, gh and gcloud and puts them first in PATH until
// Teardown, so that the real ones never run. The state of each one is in the
// directory dir/state-<name>.
func (b *base) fakeCLIs() (dir string, err error) {
	if dir, err = os.MkdirTemp("", "lb-r-cli-"); err != nil {
		return "", err
	}
	old := os.Getenv("PATH")
	b.onCleanup(func() { os.Setenv("PATH", old); os.RemoveAll(dir) })
	for _, n := range cliNames {
		state := filepath.Join(dir, "state-"+n)
		if err := os.Mkdir(state, 0o700); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(dir, n), []byte(fmt.Sprintf(tokenCLI, shQuote(state))), 0o700); err != nil {
			return "", err
		}
	}
	return dir, os.Setenv("PATH", dir+string(os.PathListSeparator)+old)
}
