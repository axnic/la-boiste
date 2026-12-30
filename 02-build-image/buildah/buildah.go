// Package buildah is the "buildah" build approach (see builder.Builder): the
// buildah CLI runs inside a microsandbox micro-VM and the host drives it with
// the microsandbox Go SDK. buildah is not imported as a Go library: its
// imagebuildah package has a no-op stub on non-Linux systems, so a RUN step
// cannot run on darwin.
package main

import (
	"archive/tar"
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	"la-boiste/experimentations/buildimage/internal/builder"
	"la-boiste/experimentations/microsandbox/lab"
	experiment "la-boiste/experimentations/sdk"
)

const (
	vmOpen       = "lb-b-buildah-1" // unrestricted network (apk, registries)
	vmRestricted = "lb-b-buildah-2" // egress limited to Request.AllowHosts
	vmPrefix     = "lb-b-buildah-"
	logTail      = 4000
)

// baseHosts are always reachable by the restricted VM: it installs buildah from
// the Alpine CDN, and Docker Hub redirects blob downloads to cloudfront (not
// only to production.cloudflare.docker.com: a pull fails with EOF otherwise).
var baseHosts = []string{"dl-cdn.alpinelinux.org", "cdn.alpinelinux.org", "production.cloudfront.docker.com"}

// New returns the buildah builder.
func newBuilder() builder.Builder { return &b{} }

type b struct {
	vms map[string]*guest
	seq atomic.Int64
}

// guest is one micro-VM with buildah installed.
type guest struct {
	name    string
	sb      *ms.Sandbox
	driver  string // buildah storage driver: overlay or vfs
	allowed string // joined AllowHosts of the restricted VM
}

func (*b) Name() string { return "buildah" }

// Caps: no daemon (buildah is a CLI), but a micro-VM is needed (see T7).
// NetworkPolicy is real: the restricted VM has a microsandbox egress policy.
func (*b) Caps() builder.Caps {
	return builder.Caps{Run: true, MultiStage: true, NetworkPolicy: true}
}

func (x *b) Start(e *experiment.E) error {
	if x.vms[vmOpen] != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if err := lab.Ready(ctx, e); err != nil {
		return err
	}
	if err := lab.CleanupPrefix(e, vmPrefix); err != nil { // leftovers of an earlier run
		e.Warn("cleanup err=%v", err)
	}
	g, err := x.create(ctx, e, vmOpen, nil)
	if err != nil {
		return err
	}
	x.vms = map[string]*guest{vmOpen: g}
	return nil
}

// create starts a micro-VM, installs buildah and picks the storage driver.
// allow nil means unrestricted egress.
func (x *b) create(ctx context.Context, e *experiment.E, name string, allow []string) (*guest, error) {
	opts := []ms.SandboxOption{ms.WithImage(lab.DefaultImage), ms.WithRegistryAnonymous(), ms.WithMemory(2048), ms.WithCPUs(2)}
	if allow != nil {
		opts = append(opts, ms.WithNetwork(policy(allow)))
	}
	var sb *ms.Sandbox
	var err error
	for attempt := 1; attempt <= 3; attempt++ { // the SDK sometimes fails once on the registry
		start := time.Now()
		if sb, err = ms.CreateSandbox(ctx, name, opts...); err == nil {
			e.Log("created vm name=%s ms=%d restricted=%t", name, time.Since(start).Milliseconds(), allow != nil)
			break
		}
		e.Warn("create vm name=%s attempt=%d err=%v", name, attempt, err)
		time.Sleep(time.Duration(attempt) * 2 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("create %s: %w", name, err)
	}
	g := &guest{name: name, sb: sb, allowed: strings.Join(allow, ",")}
	start := time.Now()
	if out, code, err := g.run(ctx, "apk add --no-cache buildah netavark shadow-uidmap && buildah --version", 8*time.Minute); err != nil || code != 0 {
		return nil, fmt.Errorf("install buildah in %s: exit %d err=%v: %s", name, code, err, tail(out, 600))
	}
	e.Log("installed buildah vm=%s ms=%d", name, time.Since(start).Milliseconds())
	if v, _, _ := g.run(ctx, "apk list -I 2>/dev/null | grep -E '^(buildah|runc|crun|netavark)-[0-9]' | cut -d' ' -f1", time.Minute); v != "" {
		e.Log("versions (apk, unpinned) vm=%s %s", name, strings.Join(strings.Fields(v), " "))
	}
	// The guest root is itself an overlay: the kernel refuses an overlay whose
	// upper dir sits on it (EINVAL). Back the containers storage with an ext4
	// loop file (sparse, on the guest disk) so that native overlay works.
	const ext4 = `truncate -s 6G /var/lib/containers.img && mkfs.ext4 -q -F /var/lib/containers.img && mkdir -p /var/lib/containers && mount -o loop /var/lib/containers.img /var/lib/containers && mkdir -p /var/lib/containers/tmp && mount --bind /var/lib/containers/tmp /var/tmp`
	if out, code, _ := g.run(ctx, "apk add --no-cache e2fsprogs >/dev/null && "+ext4, 2*time.Minute); code == 0 {
		g.driver = "overlay"
	} else {
		g.driver = "vfs"
		e.Log("ext4 loop storage failed, using vfs: %s", tail(out, 300))
	}
	e.Log("storage driver vm=%s driver=%s", name, g.driver)
	return g, nil
}

// policy denies all egress except DNS, the Alpine CDN and the given hosts.
// TLS interception is on: without it HTTPS to an allowed domain is reset. A
// denied HTTP request is rejected at TCP (no synthetic 403 from the proxy).
func policy(allow []string) *ms.NetworkConfig {
	rules := []ms.PolicyRule{ms.Rule.AllowDNS()}
	for _, h := range append(slices.Clone(baseHosts), allow...) {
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

// run executes cmd with sh -c; a non-zero exit code is not an error.
func (g *guest) run(ctx context.Context, cmd string, timeout time.Duration) (out string, code int, err error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	o, err := g.sb.Exec(ctx, "sh", []string{"-c", cmd}, ms.WithExecTimeout(timeout))
	if err != nil {
		return "", -1, err
	}
	return o.Stdout() + o.Stderr(), o.ExitCode(), nil
}

// guestFor returns the micro-VM that applies the request's network policy.
func (x *b) guestFor(ctx context.Context, e *experiment.E, allow []string) (*guest, error) {
	if allow == nil {
		return x.vms[vmOpen], nil
	}
	key := strings.Join(allow, ",")
	if g := x.vms[vmRestricted]; g != nil {
		if g.allowed == key {
			return g, nil
		}
		x.drop(ctx, vmRestricted) // policy changed: a VM policy is fixed at creation
	}
	g, err := x.create(ctx, e, vmRestricted, allow)
	if err != nil {
		return nil, err
	}
	g.allowed = key
	x.vms[vmRestricted] = g
	return g, nil
}

func (x *b) drop(ctx context.Context, name string) {
	if g := x.vms[name]; g != nil {
		_ = g.sb.StopWithTimeout(ctx, 10*time.Second)
		_ = ms.RemoveSandbox(ctx, name)
		delete(x.vms, name)
	}
}

func (x *b) Build(e *experiment.E, r builder.Request) (builder.Result, error) {
	if x.vms[vmOpen] == nil {
		return builder.Result{}, fmt.Errorf("buildah: Start was not called")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	g, err := x.guestFor(ctx, e, r.AllowHosts)
	if err != nil {
		return builder.Result{}, err
	}
	start := time.Now()
	n := x.seq.Add(1)
	hostTar, err := tarContext(r.ContextDir)
	if err != nil {
		return builder.Result{}, err
	}
	defer os.Remove(hostTar)
	gctx := fmt.Sprintf("/tmp/ctx-%d", n)
	gout := fmt.Sprintf("/out/img-%d.tar", n)
	if err := g.sb.FS().CopyFromHost(ctx, hostTar, gctx+".tar"); err != nil {
		return builder.Result{}, fmt.Errorf("copy context into %s: %w", g.name, err)
	}
	df := r.Dockerfile
	if df == "" {
		df = "Dockerfile"
	}
	// --layers keeps intermediate images (the cache); --no-cache alone would
	// not store them, so a later cached build would find nothing.
	// --timestamp 0: image creation time and layer mtimes clamped to epoch 0.
	flags := "--layers --timestamp 0"
	cold := ""
	if r.NoCache {
		flags += " --no-cache"
		// Cold = empty state: the VM is private to this approach, so remove
		// every image in its storage (base image and the --layers cache images).
		cold = fmt.Sprintf("buildah --storage-driver %s rmi --all --force >/dev/null 2>&1 || true\n", g.driver)
	}
	if g.allowed != "" {
		// The restricted VM intercepts TLS with its own CA, trusted by the VM but
		// not by the build container: mount the VM bundle over the container one
		// (RUN only, it never lands in the image).
		flags += " -v /etc/ssl/certs/ca-certificates.crt:/etc/ssl/certs/ca-certificates.crt:ro"
	}
	script := fmt.Sprintf(`set -e
mkdir -p %[1]s /out && tar -xf %[1]s.tar -C %[1]s && rm -f %[1]s.tar && cd %[1]s
%[7]sbuildah --storage-driver %[2]s build --isolation chroot %[3]s -f %[4]s -t %[5]s . 2>&1
buildah --storage-driver %[2]s push %[5]s oci-archive:%[6]s:%[5]s 2>&1
echo "IMAGE_ID=$(buildah --storage-driver %[2]s images -q --no-trunc %[5]s)"
rm -rf %[1]s`, gctx, g.driver, flags, shq(df), shq(r.Tag), gout, cold)
	out, code, err := g.run(ctx, script, 12*time.Minute)
	if err != nil {
		return builder.Result{}, fmt.Errorf("buildah build in %s: %w", g.name, err)
	}
	if code != 0 {
		return builder.Result{Log: tail(out, logTail)}, fmt.Errorf("buildah build exit %d: %s", code, tail(out, 1500))
	}
	dir, err := os.MkdirTemp("", "lb-b-buildah-")
	if err != nil {
		return builder.Result{}, err
	}
	res := builder.Result{Tar: filepath.Join(dir, "image.tar"), Log: tail(out, logTail), CachedSteps: strings.Count(out, "Using cache")}
	if err := g.sb.FS().CopyToHost(ctx, gout, res.Tar); err != nil {
		os.RemoveAll(dir)
		return builder.Result{}, fmt.Errorf("copy archive out of %s: %w", g.name, err)
	}
	_, _, _ = g.run(ctx, "rm -f "+gout, 30*time.Second)
	res.Digest = imageID(out)
	res.Duration = time.Since(start)
	return res, nil
}

// ReproducibleNote says how this approach tries to give one digest for two
// clean builds.
func (*b) ReproducibleNote() string {
	return "buildah build --timestamp 0 (image creation time and layer file mtimes clamped to epoch 0)"
}

func (x *b) Stop(e *experiment.E) {
	x.vms = nil
	if err := lab.CleanupPrefix(e, vmPrefix); err != nil {
		e.Warn("cleanup err=%v", err)
	}
}

// imageID extracts the IMAGE_ID line printed by the build script.
func imageID(out string) string {
	for _, l := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(l), "IMAGE_ID="); ok {
			return v
		}
	}
	return ""
}

// tarContext packs dir into a temporary tar file (regular files and directories).
func tarContext(dir string) (string, error) {
	f, err := os.CreateTemp("", "lb-b-buildah-ctx-*.tar")
	if err != nil {
		return "", err
	}
	defer f.Close()
	tw := tar.NewWriter(f)
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == dir {
			return err
		}
		info, err := d.Info()
		if err != nil || !(info.Mode().IsRegular() || info.IsDir()) {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		h, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		h.Name = filepath.ToSlash(rel)
		if err := tw.WriteHeader(h); err != nil || info.IsDir() {
			return err
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		_, err = io.Copy(tw, in)
		return err
	})
	if err == nil {
		err = tw.Close()
	}
	if err != nil {
		os.Remove(f.Name())
		return "", fmt.Errorf("tar context %s: %w", dir, err)
	}
	return f.Name(), nil
}

func shq(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}
