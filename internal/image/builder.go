package image

// BuildKit in a MicroVM, driven by the Go client.
// buildkitd runs in the VM "lb-builder". The VM is kept between builds, and
// recreated when the network or the resources of the build change. The layer
// cache is on a volume of its own: a new VM takes it back.

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gofrs/flock"
	"github.com/moby/buildkit/client"
	"github.com/moby/buildkit/session"
	"github.com/moby/buildkit/session/secrets/secretsprovider"
	"github.com/tonistiigi/fsutil"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/sync/errgroup"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/state"
	"la-boiste/internal/telemetry"
)

// BuilderName is the name of the builder VM. It runs during a build only: the
// build stops it at its end (stopBuilder). Its root disk keeps BuildKit, so the
// next build starts it again in under a second.
const BuilderName = "lb-builder"

// cacheVolume is the disk volume of the layer cache. BuildKit frees the old
// layers itself when the disk fills up.
const cacheVolume = "lb-builder-cache"

const (
	guestPort = 1234
	logTail   = 6000
	builderKV = "builder.json" // in the state directory of the builder

	minCacheMiB = 32 << 10 // sparse: the Host pays for the used part only
	rootDiskMiB = 8 << 10  // the packages of BuildKit and its log
)

// alpineHosts: `apk add buildkit` runs when the builder VM starts.
var alpineHosts = []string{"cdn.alpinelinux.org", "dl-cdn.alpinelinux.org"}

// network is how the builder VM reaches the world. Open: the whole Internet.
// Otherwise: deny by default, and only these rules (TLS is intercepted, see
// runcWrapper).
type network struct {
	Open  bool
	Rules []string
	CPUs  int
	Mem   string
	Disk  uint32 // MiB of cacheVolume, minCacheMiB at least
}

// key identifies the VM configuration: a different key recreates the VM.
func (n network) key() string {
	r := slices.Clone(n.Rules)
	sort.Strings(r)

	w := sha256.Sum256([]byte(buildkitSetup)) // a new setup recreates the VM

	return fmt.Sprint(n.Open, r, n.CPUs, n.Mem, n.Disk, [4]byte(w[:4]))
}

// policy is the network policy of the builder VM.
func (n network) policy() *msb.Network {
	if n.Open {
		return &msb.Network{IsOpen: true}
	}

	return &msb.Network{Allow: slices.Concat(n.Rules, alpineHosts), TLS: &msb.TLS{}}
}

// netOf maps the build block of an image to the builder VM configuration.
func netOf(b *config.Build) network {
	n := network{Open: true, CPUs: 2, Mem: "4G", Disk: minCacheMiB} // schema defaults
	if b == nil {
		return n
	}

	if b.AllowOutbound != nil {
		n.Open, n.Rules = false, b.AllowOutbound
	}

	if r := b.Resources; r.CPUs > 0 {
		n.CPUs = r.CPUs
	}

	if b.Resources.Memory != "" {
		n.Mem = b.Resources.Memory
	}

	if d, err := config.MiB(b.Resources.Disk); err == nil { // the schema checks the format
		n.Disk = max(n.Disk, d)
	}

	return n
}

// builder is a connection to buildkitd.
type builder struct {
	cl *client.Client
}

type vmInfo struct {
	Key  string `json:"key"`
	Port uint16 `json:"port"`
}

// builderCall is what the steps of ensureBuilder share: the wanted network, the
// log, and the total of the waits for the memory of the Host (added to by each
// wait).
type builderCall struct {
	n      network
	logf   func(string, ...any)
	waited *time.Duration
}

// ensureBuilder takes back the running builder VM when its configuration is
// the wanted one, and creates it otherwise.
func ensureBuilder(ctx context.Context, c builderCall) (b *builder, err error) {
	logf := c.logf

	ctx, span := telemetry.Tracer().Start(ctx, "la_boiste.builder.ensure")
	action := "recreate"

	defer func() {
		span.SetAttributes(attribute.String("builder.action", action))

		if err != nil {
			span.SetStatus(codes.Error, "builder not ready")
		}

		span.End()
	}()

	kv, err := state.Open("_builder")
	if err != nil {
		return nil, err
	}

	if err := kv.Create(); err != nil {
		return nil, err
	}

	if vm, err := msb.Get(ctx, BuilderName); err == nil {
		existing, started := reuseBuilder(ctx, kv, c, vm)
		vm.Close() //nolint:errcheck // release only

		if existing != nil {
			if started {
				action = "start"

				logf("builder: start %s again", BuilderName)
			} else {
				action = "reuse"

				logf("builder: reuse %s", BuilderName)
			}

			return existing, nil
		}

		logf("builder: recreate %s", BuilderName)
	}

	return bootBuilder(ctx, kv, c)
}

// reuseBuilder connects to the builder VM when it has the wanted configuration
// and buildkitd answers. A stopped VM starts again first, and buildkitd with it:
// started tells it. It returns nil when the VM cannot be reused.
func reuseBuilder(ctx context.Context, kv state.Dir, c builderCall, vm *msb.Sandbox) (b *builder, started bool) {
	n, logf := c.n, c.logf

	var info vmInfo

	raw, _ := os.ReadFile(kv.Path(builderKV))
	if json.Unmarshal(raw, &info) != nil || info.Key != n.key() {
		return nil, false
	}

	if !vm.IsRunning(ctx) {
		if c.waitHost(ctx) != nil {
			return nil, false // the context ends: the next step reports it
		}

		bctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()

		// The published port stays with the VM: the Host port of info is the same.
		sb, err := msb.Start(bctx, BuilderName)
		if err != nil {
			logf("builder: start: %v", err)

			return nil, false
		}

		defer sb.Close() //nolint:errcheck // release only

		if out, err := sb.Exec(bctx, "sh", []string{"-c", buildkitRun}, time.Minute); err != nil || out.Code != 0 {
			logf("builder: start buildkitd: %v: %s", err, out.Stdout+out.Stderr)

			return nil, false
		}

		cl, err := waitBuildkit(bctx, sb, info.Port)
		if err != nil {
			logf("builder: %v", err)

			return nil, false
		}

		return &builder{cl}, true
	}

	cl, err := client.New(ctx, "tcp://127.0.0.1:"+strconv.Itoa(int(info.Port)))
	if err != nil {
		return nil, false
	}

	if workers, err := cl.ListWorkers(ctx); err != nil || len(workers) == 0 {
		_ = cl.Close() // the builder is recreated: this connection is useless

		return nil, false
	}

	return &builder{cl}, false
}

// stopBuilder stops the builder VM at the end of a build. It does not remove it:
// the next build starts it again. A failure is logged, not returned: the
// build is over, and the next build takes a VM that still runs.
func stopBuilder(logf func(string, ...any)) {
	// A new context: the one of the build may be cancelled (Ctrl-C).
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	vm, err := msb.Get(ctx, BuilderName)
	if err != nil {
		return
	}

	defer vm.Close() //nolint:errcheck // release only

	if !vm.IsRunning(ctx) {
		return
	}

	if err := vm.Stop(ctx); err != nil {
		logf("builder: stop: %v", err)

		return
	}

	logf("builder: stop %s", BuilderName)
}

func bootBuilder(ctx context.Context, kv state.Dir, c builderCall) (*builder, error) {
	n, logf := c.n, c.logf

	if err := c.waitHost(ctx); err != nil {
		return nil, err
	}

	bctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	disk, err := cacheSize(bctx, n.Disk, logf)
	if err != nil {
		return nil, err
	}

	key := n.key() // of the wanted size: the next build compares the same one
	n.Disk = disk

	cfg, port, err := builderConfig(n)
	if err != nil {
		return nil, err
	}

	vm, err := createBuilder(bctx, cfg, logf)
	if err != nil {
		return nil, err
	}

	defer vm.Close() //nolint:errcheck // release only

	logf("builder: install buildkit (first start, a minute)")

	if out, err := vm.Exec(bctx, "sh", []string{"-c", buildkitSetup}, 5*time.Minute); err != nil || out.Code != 0 {
		return nil, fmt.Errorf("install buildkit: %v: %s", err, out.Stdout+out.Stderr) //nolint:errorlint // %v: err may be nil
	}

	cl, err := waitBuildkit(bctx, vm, port)
	if err != nil {
		return nil, err
	}

	raw, _ := json.Marshal(vmInfo{Key: key, Port: port})

	return &builder{cl}, kv.WriteFile(builderKV, raw)
}

// cacheSize gives the size to mount the cache volume with, for a build that
// wants mib: msb accepts only the exact size of an existing volume, and cannot
// grow it. A larger volume stays as it is. A smaller one is removed: its layers
// are built again once.
func cacheSize(ctx context.Context, mib uint32, logf func(string, ...any)) (uint32, error) {
	all, err := msb.Volumes(ctx)
	if err != nil {
		return 0, err
	}

	for _, v := range all {
		if v.Name() != cacheVolume {
			continue
		}

		have, ok := v.CapacityMiB(ctx)
		if !ok {
			return 0, fmt.Errorf("volume %s: unknown size", cacheVolume)
		}

		if have >= mib {
			return have, nil
		}

		logf("builder: the build cache grows to %d MiB: it starts empty", mib)

		if err := msb.Remove(ctx, BuilderName); err != nil && !msb.IsNotFound(err) { // it holds the volume
			return 0, err
		}

		return mib, v.Destroy(ctx)
	}

	return mib, nil
}

// buildkitSetup installs BuildKit in the builder VM and starts buildkitd on
// guestPort.
const buildkitSetup = `set -e
apk add --no-cache buildkit runc jq git >/tmp/apk.log 2>&1 || { cat /tmp/apk.log; exit 1; }
mkdir -p /var/lib/buildkit
cat >/usr/local/bin/runc-ca <<'WRAP'
` + runcWrapper + `WRAP
chmod +x /usr/local/bin/runc-ca
` + buildkitRun

// buildkitRun starts buildkitd. A VM that started again runs only this: the
// packages and the wrapper are on its disk.
const buildkitRun = `setsid nohup buildkitd --oci-worker-binary /usr/local/bin/runc-ca --addr tcp://0.0.0.0:1234 --root /var/lib/buildkit --oci-worker-snapshotter overlayfs >/var/log/buildkitd.log 2>&1 </dev/null &
`

// builderConfig is the MicroVM of the builder for n. It publishes guestPort on
// a free Host port, which it also returns.
func builderConfig(n network) (msb.Config, uint16, error) {
	p, err := msb.FreePort()
	if err != nil {
		return msb.Config{}, 0, err
	}

	port := uint16(p)

	mem, err := config.MiB(n.Mem)
	if err != nil {
		return msb.Config{}, 0, err
	}

	return msb.Config{
		Image:         "alpine:3.21",
		MemoryMiB:     mem,
		CPUs:          uint8(n.CPUs), //nolint:gosec // the schema bounds the CPUs
		RootDiskMiB:   rootDiskMiB,
		Mounts:        map[string]msb.Mount{"/var/lib/buildkit": {Volume: cacheVolume, IsDisk: true, SizeMiB: n.Disk}},
		Network:       n.policy(),
		LoopbackPorts: map[uint16]uint16{port: guestPort},
		Replace:       true,
		Detached:      true,
	}, port, nil
}

// createBuilder creates the builder VM. It tries three times: the SDK
// sometimes fails once on the registry.
func createBuilder(ctx context.Context, cfg msb.Config, logf func(string, ...any)) (*msb.Sandbox, error) {
	var err error

	for attempt := 1; attempt <= 3; attempt++ {
		var vm *msb.Sandbox
		if vm, err = msb.Create(ctx, BuilderName, cfg); err == nil {
			return vm, nil
		}

		logf("builder: create attempt %d: %v", attempt, err)
		time.Sleep(time.Duration(attempt) * 2 * time.Second)
	}

	return nil, fmt.Errorf("create %s: %w", BuilderName, err)
}

// waitBuildkit connects to buildkitd on the Host port, and waits until it has
// a worker, for a minute at most. On timeout, the error holds the end of the
// buildkitd log, and how to drop a broken cache: a new VM takes the same one.
func waitBuildkit(ctx context.Context, vm *msb.Sandbox, port uint16) (*client.Client, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	cl, err := client.New(ctx, "tcp://127.0.0.1:"+strconv.Itoa(int(port)))
	if err != nil {
		return nil, fmt.Errorf("buildkit client: %w", err)
	}

	for {
		if ws, err := cl.ListWorkers(ctx); err == nil && len(ws) > 0 {
			return cl, nil
		}

		if ctx.Err() != nil {
			out, _ := vm.Exec(context.Background(), "tail", []string{"-20", "/var/log/buildkitd.log"}, 0) //nolint:errcheck // the log is a hint

			return nil, fmt.Errorf("buildkitd not ready: %s\n(if the build cache is broken, remove it: msb rm -f %s && msb volume rm %s)", out.Stdout, BuilderName, cacheVolume)
		}

		time.Sleep(500 * time.Millisecond)
	}
}

// lockBuilder takes the lock of the builder VM, shared by every process: one
// build at a time (two environments share the VM, and a build may recreate
// it). It waits for the holder. The returned function releases it.
func lockBuilder(ctx context.Context, logf func(string, ...any)) (unlock func(), waited time.Duration, err error) {
	kv, err := state.Open("_builder")
	if err != nil {
		return nil, 0, err
	}

	if err := kv.Create(); err != nil {
		return nil, 0, err
	}

	fl := flock.New(kv.Path("build.lock"))

	got, err := fl.TryLock()
	if err != nil {
		return nil, 0, err
	}

	if !got {
		logf("builder: another build is running, waiting")

		start := time.Now()
		if _, err := fl.TryLockContext(ctx, 500*time.Millisecond); err != nil {
			return nil, time.Since(start), err
		}

		waited = time.Since(start)
	}

	return func() { fl.Unlock() }, waited, nil //nolint:errcheck // release only
}

// waitHost waits for the memory of the Host before the builder VM starts or
// is created. It adds the wait to *c.waited.
func (c builderCall) waitHost(ctx context.Context) error {
	mib, err := config.MiB(c.n.Mem)
	if err != nil {
		return nil //nolint:nilerr // no number to wait for: go on
	}

	d, err := waitMemory(ctx, uint64(mib)<<20+memMargin, availableMemory, c.logf, memPoll, memTimeout)
	*c.waited += d

	return err
}

// request is one build.
type request struct {
	ContextDir    string // build context
	DockerfileDir string
	Dockerfile    string // file name in DockerfileDir
	Target        string
	Args          map[string]string
	Secrets       map[string][]byte // session secrets, by id: never in a layer
	Tag           string
	NoCache       bool // run every step again
}

// build builds the request and writes a docker archive. Secrets reach a
// "RUN --mount=type=secret" step through the BuildKit session only.
func (b *builder) build(ctx context.Context, r request, tar string, logf func(string, ...any)) (err error) {
	mounts, err := localMounts(r)
	if err != nil {
		return err
	}

	out, err := os.Create(tar)
	if err != nil {
		return err
	}

	defer func() {
		// BuildKit closes the archive when the export ends: a second close is not an error.
		if closeErr := out.Close(); !errors.Is(closeErr, os.ErrClosed) {
			err = errors.Join(err, closeErr)
		}
	}()

	var attach []session.Attachable
	if len(r.Secrets) > 0 {
		attach = append(attach, secretsprovider.FromMap(r.Secrets))
	}

	return b.solve(ctx, client.SolveOpt{
		Frontend:      "dockerfile.v0",
		FrontendAttrs: frontendAttrs(r),
		LocalMounts:   mounts,
		Session:       attach,
		Exports: []client.ExportEntry{{
			Type:   client.ExporterDocker,
			Attrs:  map[string]string{"name": r.Tag, "rewrite-timestamp": "true"},
			Output: func(map[string]string) (io.WriteCloser, error) { return out, nil },
		}},
	}, logf)
}

// localMounts opens the build context and the Dockerfile directory of r.
func localMounts(r request) (map[string]fsutil.FS, error) {
	ctxFS, err := contextFS(r.ContextDir)
	if err != nil {
		return nil, err
	}

	dfFS, err := fsutil.NewFS(r.DockerfileDir)
	if err != nil {
		return nil, err
	}

	return map[string]fsutil.FS{"context": ctxFS, "dockerfile": dfFS}, nil
}

// frontendAttrs is the options of the Dockerfile frontend for r.
func frontendAttrs(r request) map[string]string {
	attrs := map[string]string{"filename": r.Dockerfile, "build-arg:SOURCE_DATE_EPOCH": "0"}
	if r.Target != "" {
		attrs["target"] = r.Target
	}

	if r.NoCache {
		attrs["no-cache"] = "" // empty: every stage
	}

	for k, v := range r.Args {
		attrs["build-arg:"+k] = v
	}

	return attrs
}

// solve runs opt, for 30 minutes at most. The progress goes to logf; after a
// failure, the build output also goes to logf, and the error ends with its tail.
func (b *builder) solve(ctx context.Context, opt client.SolveOpt, logf func(string, ...any)) error {
	ch := make(chan *client.SolveStatus)

	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()

	st := status{span: trace.SpanContextFromContext(ctx)}

	eg, ctx := errgroup.WithContext(ctx)
	eg.Go(func() error {
		_, err := b.cl.Solve(ctx, nil, opt, ch)

		return err
	})
	eg.Go(func() error {
		for s := range ch {
			st.add(s, logf)
		}

		return nil
	})

	if err := eg.Wait(); err != nil {
		return st.fail(err, logf)
	}

	return nil
}

// close drops the connection. A failed close changes nothing: the build is over.
func (b *builder) close() { _ = b.cl.Close() }

// status keeps the build output. The progress goes to logf.
type status struct {
	span    trace.SpanContext // parent of the spans of the steps. Zero: none
	seen    map[string]bool
	running []*client.Vertex // the steps in progress, the last one started at the end
	current string           // the step that the last "build: " line names
	log     strings.Builder
}

// stepSpan records a finished step of BuildKit as a span, with its own start
// and end. It exports the kind of the step (FROM, RUN, COPY...) and whether it
// came from the cache, and nothing else: the arguments of a step can hold a
// value of the user. Only the image of a FROM step is a public reference.
func (s *status) stepSpan(v *client.Vertex) {
	if v.Started == nil || v.Completed == nil {
		return
	}

	ctx := trace.ContextWithSpanContext(context.Background(), s.span)

	kind, rest, _ := strings.Cut(strings.TrimSpace(strings.TrimPrefix(v.Name, "["+stepIndex(v.Name)+"]")), " ")
	if strings.HasPrefix(v.Name, "[internal]") {
		kind = "internal"
	}

	attrs := []attribute.KeyValue{
		attribute.String("buildkit.step.kind", kind),
		attribute.Bool("buildkit.step.cached", v.Cached),
	}
	if kind == "FROM" {
		attrs = append(attrs, attribute.String("buildkit.step.image", rest))
	}

	_, span := telemetry.Tracer().Start(ctx, "la_boiste.build.step", trace.WithTimestamp(*v.Started), trace.WithAttributes(attrs...))
	if v.Error != "" {
		span.SetStatus(codes.Error, "step failed") // the output of the step stays in the log of the build
	}

	span.End(trace.WithTimestamp(*v.Completed))
}

// stepIndex is the "2/3" of a step name "[2/3] RUN ...", or "".
func stepIndex(name string) string {
	if !strings.HasPrefix(name, "[") {
		return ""
	}

	i, _, ok := strings.Cut(name[1:], "]")
	if !ok {
		return ""
	}

	return i
}

func (s *status) add(ss *client.SolveStatus, logf func(string, ...any)) {
	if s.seen == nil {
		s.seen = map[string]bool{}
	}

	for _, v := range ss.Vertexes {
		if strings.HasPrefix(v.Name, "[") && !strings.HasPrefix(v.Name, "[internal]") && v.Completed != nil && !s.seen[v.Digest.String()] {
			s.seen[v.Digest.String()] = true
			logf("build done: %s%s", v.Name, map[bool]string{true: " (cached)"}[v.Cached])
		}

		if v.Completed != nil && !s.seen["span:"+v.Digest.String()] {
			s.seen["span:"+v.Digest.String()] = true
			s.stepSpan(v)
		}

		if v.Error != "" {
			fmt.Fprintf(&s.log, "ERROR %s: %s\n", v.Name, v.Error)
		}
	}

	s.follow(ss.Vertexes, logf)

	for _, l := range ss.Logs {
		s.log.Write(l.Data)
	}
}

// follow logs "build: <step>" each time the step in progress changes: the
// spinner shows that line. BuildKit runs steps in parallel: the step in
// progress is the last one started that did not end.
func (s *status) follow(vs []*client.Vertex, logf func(string, ...any)) {
	for _, v := range vs {
		if strings.HasPrefix(v.Name, "[internal]") {
			continue
		}

		i := slices.IndexFunc(s.running, func(r *client.Vertex) bool { return r.Digest == v.Digest })

		switch {
		case v.Completed != nil && i >= 0:
			s.running = slices.Delete(s.running, i, i+1)
		case v.Completed == nil && v.Started != nil && i < 0:
			s.running = append(s.running, v)
		}
	}

	if n := len(s.running); n > 0 && s.running[n-1].Name != s.current {
		s.current = s.running[n-1].Name
		logf("build: %s", s.current)
	}
}

// fail writes all the build output to logf, so the log of the build shows why
// it failed, and adds the tail of the output to err.
func (s *status) fail(err error, logf func(string, ...any)) error {
	logf("%s", strings.TrimRight(s.log.String(), "\n"))

	return fmt.Errorf("%w\n%s", err, s.tail())
}

func (s *status) tail() string {
	l := s.log.String()
	if len(l) > logTail {
		l = l[len(l)-logTail:]
	}

	return l
}

// runcWrapper mounts the CA bundle of the VM (it holds the CA of the TLS
// interception) in the containers of the RUN steps, and the CA file for node,
// which ignores the system bundle. Needed on a closed network only.
const runcWrapper = `#!/bin/sh
# No CA file, no interception (open network): leave the bundle alone.
[ -f /.msb/tls/ca.pem ] || exec runc "$@"
prev=
for a in "$@"; do
  if [ "$prev" = --bundle ] && [ -f "$a/config.json" ]; then
    jq '.mounts += [{"destination":"/etc/ssl/certs/ca-certificates.crt","type":"bind","source":"/etc/ssl/certs/ca-certificates.crt","options":["rbind","ro"]},{"destination":"/lb-ca.pem","type":"bind","source":"/.msb/tls/ca.pem","options":["rbind","ro"]}] | .process.env += ["NODE_EXTRA_CA_CERTS=/lb-ca.pem"]' "$a/config.json" >"$a/config.json.new" && mv "$a/config.json.new" "$a/config.json"
  fi
  prev=$a
done
exec runc "$@"
`
