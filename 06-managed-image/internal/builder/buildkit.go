// Package builder is the BuildKit build approach of experiment 02, copied and
// adapted: buildkitd runs in a microsandbox micro-VM (Alpine, apk add
// buildkit) and the host drives it with the BuildKit Go client (no CLI).
//
// Changes from experiment 02:
//   - Build network without the AllowDNS rule (experiment 05, T8): only the
//     names of the domain rules resolve. A host rule opens given host ports
//     (the fake dotfiles repository).
//   - Build secrets go through the BuildKit session (secretsprovider).
//   - Build returns the cache state of each Dockerfile step (T7).
//   - git is installed in the VM: BuildKit fetches `ADD <git url>` with it.
package builder

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/moby/buildkit/client"
	"github.com/moby/buildkit/session"
	"github.com/moby/buildkit/session/secrets/secretsprovider"
	ms "github.com/superradcompany/microsandbox/sdk/go"
	"github.com/tonistiigi/fsutil"
	"golang.org/x/sync/errgroup"
)

// VMName is the name of the buildkitd VM (prefix of the series).
const VMName = "lb-mi-builder"

const (
	guestPort = 1234
	LogTail   = 6000 // bytes of the build output that Result.Log keeps
)

// alpineHosts are needed by `apk add buildkit` when the VM starts.
var alpineHosts = []string{"cdn.alpinelinux.org", "dl-cdn.alpinelinux.org"}

// Logger is what the builder needs to log.
type Logger interface {
	Log(format string, args ...any)
	Warn(format string, args ...any)
}

// Network is the build network: deny by default, these domains, and TCP to
// these host ports.
type Network struct {
	Domains   []string
	HostPorts []int
}

func (n Network) key() string {
	d := slices.Clone(n.Domains)
	sort.Strings(d)
	return strings.Join(d, ",") + "|" + fmt.Sprint(n.HostPorts)
}

// Request is one build.
type Request struct {
	ContextDir string            // holds the Dockerfile
	Tag        string            // image name in the archive
	Args       map[string]string // build args
	Secrets    map[string][]byte // session secrets, by id
}

// Step is one Dockerfile step and its cache state.
type Step struct {
	Name   string
	Cached bool
}

// Result is the outcome of one build.
type Result struct {
	Tar      string // docker archive on the host
	Digest   string // config digest
	Duration time.Duration
	Steps    []Step // Dockerfile steps, sorted by name ("[1/9] FROM ...")
	Log      string // tail of the build output
}

// Cached counts the cached steps.
func (r Result) Cached() (cached, run int) {
	for _, s := range r.Steps {
		if s.Cached {
			cached++
		} else {
			run++
		}
	}
	return
}

// Builder is one buildkitd VM.
type Builder struct {
	mu  sync.Mutex
	sb  *ms.Sandbox
	cl  *client.Client
	net string
}

// Ensure starts the VM with this network, or keeps it when it already runs
// with the same network. A change of network recreates the VM (cache lost).
func (b *Builder) Ensure(e Logger, n Network) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.cl != nil && b.net == n.key() {
		return nil
	}
	b.stop(e)
	if err := b.boot(e, n); err != nil {
		b.stop(e)
		return err
	}
	b.net = n.key()
	return nil
}

func (b *Builder) boot(e Logger, n Network) error {
	port, err := freePort()
	if err != nil {
		return err
	}
	opts := []ms.SandboxOption{
		ms.WithImage("alpine:3.21"), ms.WithRegistryAnonymous(), ms.WithReplace(),
		ms.WithMemory(4096), ms.WithCPUs(4),
		ms.WithRootDisk(ms.RootDisk.Managed(16384)), // the default disk is too small for claude (160 MB) and its layers
		ms.WithPorts(map[uint16]uint16{port: guestPort}),
		ms.WithNetwork(networkPolicy(n)),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	t0 := time.Now()
	var sb *ms.Sandbox
	for attempt := 1; attempt <= 3; attempt++ { // the SDK sometimes fails once on the registry
		if sb, err = ms.CreateSandbox(ctx, VMName, opts...); err == nil {
			break
		}
		e.Warn("create vm attempt=%d err=%v", attempt, err)
		time.Sleep(time.Duration(attempt) * 2 * time.Second)
	}
	if err != nil {
		return fmt.Errorf("create %s: %w", VMName, err)
	}
	b.sb = sb
	e.Log("created vm name=%s port=%d domains=%d host_ports=%v ms=%d", VMName, port, len(n.Domains), n.HostPorts, time.Since(t0).Milliseconds())

	setup := `set -e
apk add --no-cache buildkit runc jq git >/tmp/apk.log 2>&1 || { cat /tmp/apk.log; exit 1; }
mkdir -p /var/lib/buildkit
cat >/usr/local/bin/runc-ca <<'WRAP'
` + runcWrapper + `WRAP
chmod +x /usr/local/bin/runc-ca
setsid nohup buildkitd --oci-worker-binary /usr/local/bin/runc-ca --addr tcp://0.0.0.0:1234 --root /var/lib/buildkit --oci-worker-snapshotter native >/var/log/buildkitd.log 2>&1 </dev/null &
`
	if out, err := b.Run(ctx, setup); err != nil {
		return fmt.Errorf("install buildkit: %w: %s", err, out)
	}
	if v, err := b.Run(ctx, "apk list -I 2>/dev/null | grep -E '^(buildkit|runc|git)-[0-9]' | cut -d' ' -f1 | tr '\\n' ' '"); err == nil {
		e.Log("buildkit installed ms=%d versions (apk, unpinned) %s", time.Since(t0).Milliseconds(), v)
	}
	cl, err := client.New(ctx, "tcp://127.0.0.1:"+strconv.Itoa(int(port)))
	if err != nil {
		return fmt.Errorf("buildkit client: %w", err)
	}
	b.cl = cl
	for {
		ws, err := cl.ListWorkers(ctx)
		if err == nil && len(ws) > 0 {
			e.Log("buildkitd ready ms=%d platforms=%v", time.Since(t0).Milliseconds(), ws[0].Platforms)
			return nil
		}
		if ctx.Err() != nil {
			out, _ := b.Run(context.Background(), "tail -20 /var/log/buildkitd.log")
			return fmt.Errorf("buildkitd not ready: %v: %s", err, out)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// Run executes a shell script in the builder VM.
func (b *Builder) Run(ctx context.Context, script string) (string, error) {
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

// networkPolicy denies all egress except the given domains (no AllowDNS
// rule: DNS answers only these names) and TCP to the given host ports. TLS is
// intercepted, as in experiment 02 (see runcWrapper for the CA of RUN steps).
func networkPolicy(n Network) *ms.NetworkConfig {
	var rules []ms.PolicyRule
	for _, h := range slices.Concat(n.Domains, alpineHosts) {
		rules = append(rules, ms.PolicyRule{Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress, Destination: h})
	}
	for _, p := range n.HostPorts {
		rules = append(rules, ms.PolicyRule{Action: ms.PolicyActionAllow, Direction: ms.PolicyDirectionEgress,
			Destination: "host", Protocols: []ms.PolicyProtocol{ms.PolicyProtocolTCP}, Port: strconv.Itoa(p)})
	}
	return &ms.NetworkConfig{
		DefaultEgress:  ms.PolicyActionDeny,
		DefaultIngress: ms.PolicyActionAllow,
		Rules:          rules,
		TLS:            &ms.TLSConfig{},
		HTTP:           &ms.HTTPConfig{DenyResponse: false},
	}
}

// Build builds r.ContextDir/Dockerfile and writes a docker archive.
func (b *Builder) Build(e Logger, r Request) (Result, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.cl == nil {
		return Result{}, errors.New("builder not started")
	}
	dir, err := os.MkdirTemp("", "lb-mi-build-")
	if err != nil {
		return Result{}, err
	}
	res := Result{Tar: filepath.Join(dir, "image.tar")}
	fail := func(err error) (Result, error) {
		os.RemoveAll(dir)
		return res, err
	}
	ctxFS, err := fsutil.NewFS(r.ContextDir)
	if err != nil {
		return fail(err)
	}
	attrs := map[string]string{"filename": "Dockerfile", "build-arg:SOURCE_DATE_EPOCH": "0"}
	for k, v := range r.Args {
		attrs["build-arg:"+k] = v
	}
	out, err := os.Create(res.Tar)
	if err != nil {
		return fail(err)
	}
	defer out.Close()
	var attach []session.Attachable
	if len(r.Secrets) > 0 {
		attach = append(attach, secretsprovider.FromMap(r.Secrets))
	}
	ch := make(chan *client.SolveStatus)
	var st status
	var resp *client.SolveResponse
	t0 := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	eg, ctx := errgroup.WithContext(ctx)
	eg.Go(func() (err error) {
		resp, err = b.cl.Solve(ctx, nil, client.SolveOpt{
			Frontend:      "dockerfile.v0",
			FrontendAttrs: attrs,
			LocalMounts:   map[string]fsutil.FS{"context": ctxFS, "dockerfile": ctxFS},
			Session:       attach,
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
	res.Steps = st.list()
	if err != nil {
		return fail(fmt.Errorf("%w\n%s", err, res.Log))
	}
	res.Digest = resp.ExporterResponse["containerimage.config.digest"]
	return res, nil
}

type status struct {
	steps map[string]Step // vertex digest -> step
	log   strings.Builder
}

func (s *status) add(ss *client.SolveStatus) {
	if s.steps == nil {
		s.steps = map[string]Step{}
	}
	for _, v := range ss.Vertexes {
		if strings.HasPrefix(v.Name, "[") && !strings.HasPrefix(v.Name, "[internal]") && v.Completed != nil {
			s.steps[v.Digest.String()] = Step{Name: v.Name, Cached: v.Cached}
		}
		if v.Error != "" {
			fmt.Fprintf(&s.log, "ERROR %s: %s\n", v.Name, v.Error)
		}
	}
	for _, l := range ss.Logs {
		s.log.Write(l.Data)
	}
}

// list gives one Step per name. An ADD of a URL or a git source has two
// vertices with the same name: the source check (always run) and the copy.
// The step is cached when one of its vertices is cached.
func (s *status) list() []Step {
	byName := map[string]bool{}
	for _, st := range s.steps {
		byName[st.Name] = byName[st.Name] || st.Cached
	}
	var l []Step
	for n, c := range byName {
		l = append(l, Step{Name: n, Cached: c})
	}
	sort.Slice(l, func(i, j int) bool {
		return stepNo(l[i].Name) < stepNo(l[j].Name) || (stepNo(l[i].Name) == stepNo(l[j].Name) && l[i].Name < l[j].Name)
	})
	return l
}

// stepNo reads N in "[N/M] ..." or "[stage N/M] ...".
func stepNo(name string) int {
	end := strings.Index(name, "/")
	if end < 0 {
		return 0
	}
	f := strings.Fields(name[1:end])
	n, _ := strconv.Atoi(f[len(f)-1])
	return n
}

func (s *status) tail() string {
	l := s.log.String()
	if len(l) > LogTail {
		l = l[len(l)-LogTail:]
	}
	return l
}

// Stop removes the VM.
func (b *Builder) Stop(e Logger) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.stop(e)
}

func (b *Builder) stop(e Logger) {
	if b.cl != nil {
		b.cl.Close()
		b.cl = nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if b.sb != nil {
		b.sb.StopWithTimeout(ctx, 10*time.Second) //nolint:errcheck // removed below
		b.sb = nil
	}
	if err := ms.RemoveSandbox(ctx, VMName); err == nil {
		e.Log("removed vm name=%s", VMName)
	}
	b.net = ""
}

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

func freePort() (uint16, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return uint16(l.Addr().(*net.TCPAddr).Port), nil
}
