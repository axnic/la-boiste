package image

// BuildKit in a MicroVM, driven by the Go client (experiments 02 and 09).
// buildkitd runs in the VM "lb-builder". The VM is kept between builds (the
// layer cache lives in it) and recreated when the network or the resources
// of the build change.

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/moby/buildkit/client"
	"github.com/moby/buildkit/session"
	"github.com/moby/buildkit/session/secrets/secretsprovider"
	ms "github.com/superradcompany/microsandbox/sdk/go"
	"github.com/tonistiigi/fsutil"
	"golang.org/x/sync/errgroup"

	"la-boiste/internal/config"
	"la-boiste/internal/netrule"
	"la-boiste/internal/state"
)

// BuilderName is the name of the builder VM.
const BuilderName = "lb-builder"

const (
	guestPort = 1234
	logTail   = 6000
	builderKV = "builder.json" // in the state directory of the builder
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
	Disk  string
}

// key identifies the VM configuration: a different key recreates the VM.
func (n network) key() string {
	r := slices.Clone(n.Rules)
	sort.Strings(r)
	w := sha256.Sum256([]byte(runcWrapper)) // a new wrapper recreates the VM
	return fmt.Sprint(n.Open, r, n.CPUs, n.Mem, n.Disk, w[:4])
}

func (n network) policy() *ms.NetworkConfig {
	if n.Open {
		return &ms.NetworkConfig{DefaultEgress: ms.PolicyActionAllow}
	}
	var rules []ms.PolicyRule
	for _, h := range slices.Concat(n.Rules, alpineHosts) {
		rules = append(rules, rule(h))
	}
	return &ms.NetworkConfig{
		DefaultEgress:  ms.PolicyActionDeny,
		DefaultIngress: ms.PolicyActionAllow,
		Rules:          rules,
		TLS:            &ms.TLSConfig{},
		HTTP:           &ms.HTTPConfig{DenyResponse: false},
	}
}

func rule(r string) ms.PolicyRule { return netrule.Rule(r) }

// netOf maps the build block of an image to the builder VM configuration.
func netOf(b *config.Build) network {
	n := network{Open: true, CPUs: 2, Mem: "4G", Disk: "16G"} // schema defaults; disk: claude and its layers need room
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
	if b.Resources.Disk != "" {
		n.Disk = b.Resources.Disk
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

// ensureBuilder takes back the running builder VM when its configuration is
// the wanted one, and creates it otherwise.
func ensureBuilder(ctx context.Context, n network, logf func(string, ...any)) (*builder, error) {
	kv, err := state.Open("_builder")
	if err != nil {
		return nil, err
	}
	if err := kv.Create(); err != nil {
		return nil, err
	}
	if b, err := ms.GetSandbox(ctx, BuilderName); err == nil {
		st, _ := b.Status(ctx)
		b.Close() //nolint:errcheck // release only
		var info vmInfo
		raw, _ := os.ReadFile(kv.F(builderKV))
		if json.Unmarshal(raw, &info) == nil && info.Key == n.key() && strings.EqualFold(string(st), "running") {
			if cl, err := client.New(ctx, "tcp://127.0.0.1:"+strconv.Itoa(int(info.Port))); err == nil {
				if ws, err := cl.ListWorkers(ctx); err == nil && len(ws) > 0 {
					logf("builder: reuse %s", BuilderName)
					return &builder{cl}, nil
				}
				cl.Close()
			}
		}
		logf("builder: recreate %s", BuilderName)
	}
	return bootBuilder(ctx, kv, n, logf)
}

func bootBuilder(ctx context.Context, kv state.Dir, n network, logf func(string, ...any)) (*builder, error) {
	port, err := freePort()
	if err != nil {
		return nil, err
	}
	mem, err := config.MiB(n.Mem)
	if err != nil {
		return nil, err
	}
	disk, err := config.MiB(n.Disk)
	if err != nil {
		return nil, err
	}
	opts := []ms.SandboxOption{
		ms.WithImage("alpine:3.21"), ms.WithRegistryAnonymous(), ms.WithReplace(), ms.WithDetached(),
		ms.WithMemory(mem), ms.WithCPUs(uint8(n.CPUs)), ms.WithRootDisk(ms.RootDisk.Managed(disk)),
		ms.WithPorts(map[uint16]uint16{port: guestPort}),
		ms.WithNetwork(n.policy()),
		ms.WithMaxDuration(183 * 24 * time.Hour),
	}
	bctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	var sb *ms.Sandbox
	for attempt := 1; attempt <= 3; attempt++ { // the SDK sometimes fails once on the registry
		if sb, err = ms.CreateSandbox(bctx, BuilderName, opts...); err == nil {
			break
		}
		logf("builder: create attempt %d: %v", attempt, err)
		time.Sleep(time.Duration(attempt) * 2 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("create %s: %w", BuilderName, err)
	}
	defer sb.Close() //nolint:errcheck // release only
	setup := `set -e
apk add --no-cache buildkit runc jq git >/tmp/apk.log 2>&1 || { cat /tmp/apk.log; exit 1; }
mkdir -p /var/lib/buildkit
cat >/usr/local/bin/runc-ca <<'WRAP'
` + runcWrapper + `WRAP
chmod +x /usr/local/bin/runc-ca
setsid nohup buildkitd --oci-worker-binary /usr/local/bin/runc-ca --addr tcp://0.0.0.0:1234 --root /var/lib/buildkit --oci-worker-snapshotter native >/var/log/buildkitd.log 2>&1 </dev/null &
`
	logf("builder: install buildkit (first start, a minute)")
	if out, err := sb.Exec(bctx, "sh", []string{"-c", setup}, ms.WithExecTimeout(5*time.Minute)); err != nil || out.ExitCode() != 0 {
		return nil, fmt.Errorf("install buildkit: %v: %s", err, out.Stdout()+out.Stderr())
	}
	cl, err := client.New(bctx, "tcp://127.0.0.1:"+strconv.Itoa(int(port)))
	if err != nil {
		return nil, fmt.Errorf("buildkit client: %w", err)
	}
	for {
		if ws, err := cl.ListWorkers(bctx); err == nil && len(ws) > 0 {
			break
		}
		if bctx.Err() != nil {
			out, _ := sb.Exec(context.Background(), "tail", []string{"-20", "/var/log/buildkitd.log"})
			return nil, fmt.Errorf("buildkitd not ready: %s", out.Stdout())
		}
		time.Sleep(500 * time.Millisecond)
	}
	raw, _ := json.Marshal(vmInfo{Key: n.key(), Port: port})
	return &builder{cl}, kv.WriteFile(builderKV, raw)
}

// lockBuilder takes the lock of the builder VM, shared by every process: one
// build at a time (two environments share the VM, and a build may recreate
// it). It waits for the holder. The returned function releases it.
func lockBuilder() (func(), error) {
	kv, err := state.Open("_builder")
	if err != nil {
		return nil, err
	}
	if err := kv.Create(); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(kv.F("build.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() { f.Close() }, nil // closing releases the lock
}

// StopBuilder removes the builder VM and its cache. Not called by the build:
// the VM stays for the next one.
func StopBuilder(ctx context.Context) error {
	err := ms.RemoveSandbox(ctx, BuilderName)
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "not found") {
		return nil
	}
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
}

// build builds the request and writes a docker archive. Secrets reach a
// "RUN --mount=type=secret" step through the BuildKit session only.
func (b *builder) build(ctx context.Context, r request, tar string, logf func(string, ...any)) error {
	ctxFS, err := fsutil.NewFS(r.ContextDir)
	if err != nil {
		return err
	}
	dfFS, err := fsutil.NewFS(r.DockerfileDir)
	if err != nil {
		return err
	}
	attrs := map[string]string{"filename": r.Dockerfile, "build-arg:SOURCE_DATE_EPOCH": "0"}
	if r.Target != "" {
		attrs["target"] = r.Target
	}
	for k, v := range r.Args {
		attrs["build-arg:"+k] = v
	}
	out, err := os.Create(tar)
	if err != nil {
		return err
	}
	defer out.Close()
	var attach []session.Attachable
	if len(r.Secrets) > 0 {
		attach = append(attach, secretsprovider.FromMap(r.Secrets))
	}
	ch := make(chan *client.SolveStatus)
	var st status
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	eg, ctx := errgroup.WithContext(ctx)
	eg.Go(func() error {
		_, err := b.cl.Solve(ctx, nil, client.SolveOpt{
			Frontend:      "dockerfile.v0",
			FrontendAttrs: attrs,
			LocalMounts:   map[string]fsutil.FS{"context": ctxFS, "dockerfile": dfFS},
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
			st.add(s, logf)
		}
		return nil
	})
	if err := eg.Wait(); err != nil {
		return fmt.Errorf("%w\n%s", err, st.tail())
	}
	return nil
}

func (b *builder) close() { b.cl.Close() }

// status keeps the tail of the build output. The progress goes to logf.
type status struct {
	seen map[string]bool
	log  strings.Builder
}

func (s *status) add(ss *client.SolveStatus, logf func(string, ...any)) {
	if s.seen == nil {
		s.seen = map[string]bool{}
	}
	for _, v := range ss.Vertexes {
		if strings.HasPrefix(v.Name, "[") && !strings.HasPrefix(v.Name, "[internal]") && v.Completed != nil && !s.seen[v.Digest.String()] {
			s.seen[v.Digest.String()] = true
			logf("build: %s%s", v.Name, map[bool]string{true: " (cached)"}[v.Cached])
		}
		if v.Error != "" {
			fmt.Fprintf(&s.log, "ERROR %s: %s\n", v.Name, v.Error)
		}
	}
	for _, l := range ss.Logs {
		s.log.Write(l.Data)
	}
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

func freePort() (uint16, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return uint16(l.Addr().(*net.TCPAddr).Port), nil
}
