// Package buildkit is the "buildkit" build approach (see builder.Builder).
//
// The host runs the BuildKit Go client. buildkitd runs inside a microsandbox
// micro-VM (Alpine, apk add buildkit) and is reached through a published port
// on 127.0.0.1. The build context is streamed by the client (filesync
// session), the dockerfile.v0 frontend runs in the daemon, and the `docker`
// exporter writes the archive on the host (it loads in microsandbox).
//
// Guest facts (microsandbox 0.8.5, kernel 6.12 aarch64): the root filesystem
// is itself an overlay, so the overlayfs snapshotter cannot be stacked on it;
// the `native` snapshotter is used. runc works as root without more privileges.
//
// Network policy: a microsandbox policy is fixed when the VM is created. A
// build with AllowHosts therefore runs in a VM created with a deny-by-default
// egress policy and a domain allow-list; the VM is recreated (cache lost) when
// the requested policy changes. RUN steps use the guest network (buildkitd runs
// with host networking), so the policy applies to them.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/moby/buildkit/client"
	ms "github.com/superradcompany/microsandbox/sdk/go"
	"github.com/tonistiigi/fsutil"
	"golang.org/x/sync/errgroup"

	"la-boiste/experimentations/buildimage/internal/builder"
	experiment "la-boiste/experimentations/sdk"
)

const (
	vmName    = "lb-b-buildkit-1"
	guestPort = 1234
	logTail   = 4000
)

// extraHosts are allowed on top of Request.AllowHosts: the Alpine mirror used
// by `apk add buildkit` at VM creation, and the Docker Hub blob host (Hub now
// redirects blobs to production.cloudfront.docker.com, not only to
// production.cloudflare.docker.com).
var extraHosts = []string{"cdn.alpinelinux.org", "production.cloudfront.docker.com"}

// New returns the buildkit builder.
func newBuilder() builder.Builder { return &bk{} }

type bk struct {
	mu     sync.Mutex
	sb     *ms.Sandbox
	cl     *client.Client
	port   uint16
	policy []string // sorted AllowHosts of the running VM; nil = unrestricted
}

func (*bk) Name() string { return "buildkit" }

// Caps: RUN and multi-stage come from BuildKit; the network policy is the one
// of the VM (see the package comment); the daemon lives in the VM.
func (*bk) Caps() builder.Caps {
	return builder.Caps{Run: true, MultiStage: true, NetworkPolicy: true, NeedsDaemon: true}
}

func (b *bk) Start(e *experiment.E) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.ensure(e, nil)
}

// ensure makes sure a VM with the given policy runs buildkitd, recreating it
// when the policy differs.
func (b *bk) ensure(e *experiment.E, policy []string) error {
	if policy != nil {
		policy = slices.Clone(policy)
		slices.Sort(policy)
	}
	if b.cl != nil && slices.Equal(b.policy, policy) && (policy == nil) == (b.policy == nil) {
		return nil
	}
	b.stop(e)
	if err := b.boot(e, policy); err != nil {
		b.stop(e)
		return err
	}
	b.policy = policy
	return nil
}

func (b *bk) boot(e *experiment.E, policy []string) error {
	port, err := freePort()
	if err != nil {
		return err
	}
	opts := []ms.SandboxOption{
		ms.WithImage("alpine"), ms.WithRegistryAnonymous(), ms.WithReplace(),
		ms.WithMemory(3072), ms.WithCPUs(2),
		ms.WithPorts(map[uint16]uint16{port: guestPort}),
	}
	if policy != nil {
		opts = append(opts, ms.WithNetwork(networkPolicy(policy)))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	t0 := time.Now()
	var sb *ms.Sandbox
	for attempt := 1; attempt <= 3; attempt++ { // the SDK sometimes fails once on the registry
		if sb, err = ms.CreateSandbox(ctx, vmName, opts...); err == nil {
			break
		}
		e.Warn("create vm attempt=%d err=%v", attempt, err)
		time.Sleep(time.Duration(attempt) * 2 * time.Second)
	}
	if err != nil {
		return fmt.Errorf("create %s: %w", vmName, err)
	}
	b.sb, b.port = sb, port
	e.Log("created vm name=%s port=%d restricted=%t ms=%d", vmName, port, policy != nil, time.Since(t0).Milliseconds())

	// The native snapshotter keeps the cache in /var/lib/buildkit, inside the VM.
	setup := `set -e
apk add --no-cache buildkit runc jq >/tmp/apk.log 2>&1 || { cat /tmp/apk.log; exit 1; }
mkdir -p /var/lib/buildkit
cat >/usr/local/bin/runc-ca <<'WRAP'
` + runcWrapper + `WRAP
chmod +x /usr/local/bin/runc-ca
setsid nohup buildkitd --oci-worker-binary /usr/local/bin/runc-ca --addr tcp://0.0.0.0:1234 --root /var/lib/buildkit --oci-worker-snapshotter native >/var/log/buildkitd.log 2>&1 </dev/null &
`
	if out, err := b.run(ctx, setup); err != nil {
		return fmt.Errorf("install buildkit: %w: %s", err, out)
	}
	e.Log("buildkit installed and started ms=%d", time.Since(t0).Milliseconds())
	if v, err := b.run(ctx, "apk list -I 2>/dev/null | grep -E '^(buildkit|runc)-[0-9]' | cut -d' ' -f1 | tr '\\n' ' '"); err == nil {
		e.Log("versions (apk, unpinned) %s", v)
	}

	cl, err := client.New(ctx, "tcp://127.0.0.1:"+strconv.Itoa(int(port)))
	if err != nil {
		return fmt.Errorf("buildkit client: %w", err)
	}
	b.cl = cl
	for {
		ws, err := cl.ListWorkers(ctx)
		if err == nil && len(ws) > 0 {
			e.Log("buildkitd ready ms=%d worker=%s snapshotter=%s platforms=%v", time.Since(t0).Milliseconds(),
				ws[0].Labels["org.mobyproject.buildkit.worker.executor"], ws[0].Labels["org.mobyproject.buildkit.worker.snapshotter"], ws[0].Platforms)
			return nil
		}
		if ctx.Err() != nil {
			out, _ := b.run(context.Background(), "tail -20 /var/log/buildkitd.log")
			return fmt.Errorf("buildkitd not ready: %v: %s", err, out)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// run executes a shell script in the guest.
func (b *bk) run(ctx context.Context, script string) (string, error) {
	o, err := b.sb.Exec(ctx, "sh", []string{"-c", script}, ms.WithExecTimeout(5*time.Minute))
	if err != nil {
		return "", err
	}
	out := strings.TrimSpace(o.Stdout() + o.Stderr())
	if o.ExitCode() != 0 {
		return out, fmt.Errorf("exit %d", o.ExitCode())
	}
	return out, nil
}

// runcWrapper is the runc binary of buildkitd. With TLS interception the guest
// trusts the proxy CA, but a RUN step sees the CA bundle of its image, which
// does not: apk reports "certificate verify failed". The wrapper bind-mounts the
// guest bundle over /etc/ssl/certs/ca-certificates.crt in the OCI config of
// each container before `runc run`. Images that keep their CAs elsewhere are
// not covered.
const runcWrapper = `#!/bin/sh
prev=
for a in "$@"; do
  if [ "$prev" = --bundle ] && [ -f "$a/config.json" ]; then
    jq '.mounts += [{"destination":"/etc/ssl/certs/ca-certificates.crt","type":"bind","source":"/etc/ssl/certs/ca-certificates.crt","options":["rbind","ro"]}]' "$a/config.json" >"$a/config.json.new" && mv "$a/config.json.new" "$a/config.json"
  fi
  prev=$a
done
exec runc "$@"
`

// networkPolicy denies all egress except DNS and the given domains. TLS is
// intercepted (HTTPS to a declared domain is reset otherwise, and address rules
// are not an option: the guest resolves CDN hosts to other addresses than the
// host does). A denied HTTP request is reset instead of answered with a
// synthetic 403. See runcWrapper for the CA trusted by RUN steps.
func networkPolicy(hosts []string) *ms.NetworkConfig {
	rules := []ms.PolicyRule{ms.Rule.AllowDNS()}
	for _, h := range slices.Concat(hosts, extraHosts) {
		rules = append(rules, ms.PolicyRule{Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress, Destination: h})
	}
	return &ms.NetworkConfig{
		DefaultEgress:  ms.PolicyActionDeny,
		DefaultIngress: ms.PolicyActionAllow,
		Rules:          rules,
		TLS:            &ms.TLSConfig{},
		HTTP:           &ms.HTTPConfig{DenyResponse: false},
	}
}

func freePort() (uint16, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return uint16(l.Addr().(*net.TCPAddr).Port), nil
}

func (b *bk) Build(e *experiment.E, r builder.Request) (builder.Result, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.ensure(e, r.AllowHosts); err != nil {
		return builder.Result{}, err
	}
	dir, err := os.MkdirTemp("", "lb-b-buildkit-")
	if err != nil {
		return builder.Result{}, err
	}
	res := builder.Result{Tar: filepath.Join(dir, "image.tar"), CachedSteps: -1}
	fail := func(err error) (builder.Result, error) {
		os.RemoveAll(dir)
		return builder.Result{}, err
	}

	ctxFS, err := fsutil.NewFS(r.ContextDir)
	if err != nil {
		return fail(err)
	}
	if r.NoCache {
		// Cold = empty state: drop every cache record of OUR buildkitd (the VM
		// is private to this approach). The pulled base image goes with them,
		// so the build pulls it again.
		pctx, pcancel := context.WithTimeout(context.Background(), 2*time.Minute)
		err := b.cl.Prune(pctx, nil, client.PruneAll)
		pcancel()
		if err != nil {
			return fail(fmt.Errorf("prune buildkit cache: %w", err))
		}
	}
	attrs := map[string]string{
		"filename": filepath.Base(r.DockerfilePath()),
		// Reproducible image: fixed creation time, so two clean builds give one digest.
		"build-arg:SOURCE_DATE_EPOCH": "0",
	}
	if r.NoCache {
		attrs["no-cache"] = ""
	}
	ctxDir := filepath.Dir(r.DockerfilePath())
	dfFS, err := fsutil.NewFS(ctxDir)
	if err != nil {
		return fail(err)
	}
	out, err := os.Create(res.Tar)
	if err != nil {
		return fail(err)
	}
	defer out.Close() // the exporter closes it too; the second Close only returns an ignored error

	ch := make(chan *client.SolveStatus)
	var st status
	var resp *client.SolveResponse
	t0 := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	eg, ctx := errgroup.WithContext(ctx)
	eg.Go(func() (err error) {
		resp, err = b.cl.Solve(ctx, nil, client.SolveOpt{
			Frontend:      "dockerfile.v0",
			FrontendAttrs: attrs,
			LocalMounts:   map[string]fsutil.FS{"context": ctxFS, "dockerfile": dfFS},
			Exports: []client.ExportEntry{{
				Type:   client.ExporterDocker,
				Attrs:  map[string]string{"name": r.Tag, "rewrite-timestamp": "true"},
				Output: func(map[string]string) (io.WriteCloser, error) { return out, nil },
			}},
		}, ch)
		return err
	})
	eg.Go(func() error {
		for s := range ch {
			st.add(s)
		}
		return nil
	})
	err = eg.Wait()
	res.Duration = time.Since(t0)
	res.Log = st.tail()
	if err != nil {
		return fail(fmt.Errorf("%w\n%s", err, res.Log))
	}
	res.CachedSteps = st.cached()
	res.Digest = resp.ExporterResponse["containerimage.config.digest"]
	if res.Digest == "" {
		res.Digest = resp.ExporterResponse["containerimage.digest"]
	}
	if res.Digest == "" {
		return fail(errors.New("buildkit returned no image digest"))
	}
	e.Log("buildkit manifest=%s cached=%d", resp.ExporterResponse["containerimage.digest"], res.CachedSteps)
	return res, nil
}

// status accumulates the solve status: the cached flag of each Dockerfile
// step and the log output.
type status struct {
	steps map[string]bool // vertex digest -> cached
	log   strings.Builder
}

func (s *status) add(ss *client.SolveStatus) {
	if s.steps == nil {
		s.steps = map[string]bool{}
	}
	for _, v := range ss.Vertexes {
		if strings.HasPrefix(v.Name, "[") && !strings.HasPrefix(v.Name, "[internal]") && v.Completed != nil {
			s.steps[v.Digest.String()] = v.Cached
		}
		if v.Error != "" {
			fmt.Fprintf(&s.log, "ERROR %s: %s\n", v.Name, v.Error)
		}
	}
	for _, l := range ss.Logs {
		s.log.Write(l.Data)
	}
}

func (s *status) cached() int {
	n := 0
	for _, c := range s.steps {
		if c {
			n++
		}
	}
	return n
}

func (s *status) tail() string {
	l := s.log.String()
	if len(l) > logTail {
		l = l[len(l)-logTail:]
	}
	return l
}

// ReproducibleNote says how this approach tries to give one digest for two
// clean builds.
func (*bk) ReproducibleNote() string {
	return "build-arg SOURCE_DATE_EPOCH=0 + exporter rewrite-timestamp=true (image creation time and layer file mtimes clamped to epoch 0)"
}

func (b *bk) Stop(e *experiment.E) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stop(e)
}

func (b *bk) stop(e *experiment.E) {
	if b.cl != nil {
		b.cl.Close()
		b.cl = nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if b.sb != nil {
		if err := b.sb.StopWithTimeout(ctx, 10*time.Second); err != nil {
			e.Debug("stop vm err=%v", err)
		}
		b.sb = nil
	}
	// Also removes a VM left by an earlier run (b.sb is nil after a crash).
	if err := ms.RemoveSandbox(ctx, vmName); err == nil {
		e.Log("removed vm name=%s", vmName)
	}
	b.policy = nil
}
