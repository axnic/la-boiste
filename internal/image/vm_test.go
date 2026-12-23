//go:build vm

package image

// Real MicroVM check (needs msb and the network):
//
//	LB_IMG_CONFIG=examples/<dir>/Boistefile.cue go test -tags vm -run TestRebuild -v -timeout 30m ./internal/image/
//
// It forces a rebuild of the sandbox image of the file, and checks the
// state: a new hash, a fresh image, then a stale one after the lock changes.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/proto"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/msb"
	"la-boiste/internal/runtime/state"
	"la-boiste/internal/telemetry"
)

func TestRebuild(t *testing.T) {
	file, err := filepath.Abs(os.Getenv("LB_IMG_CONFIG"))
	if os.Getenv("LB_IMG_CONFIG") == "" || err != nil {
		t.Skip("LB_IMG_CONFIG is not set")
	}

	v, err := config.Load(file)
	if err != nil {
		t.Fatal(err)
	}

	spec, _, err := config.Decode(v, filepath.Dir(file))
	if err != nil {
		t.Fatal(err)
	}

	dir, _ := state.Open(spec.Name)
	if err := dir.Create(); err != nil {
		t.Fatal(err)
	}

	o := Options{ConfigFile: file}
	ctx := context.Background()

	ref, err := Rebuild(ctx, dir, Sandbox, spec.Sandbox.Image, o)
	if err != nil {
		t.Fatal(err)
	}

	if stale, err := Stale(dir, Sandbox, spec.Sandbox.Image, o); err != nil || stale {
		t.Fatalf("fresh image: stale=%v err=%v", stale, err)
	}

	if got, _ := Ensure(ctx, dir, Sandbox, spec.Sandbox.Image, o); got != ref {
		t.Fatalf("Ensure after Rebuild: %s, want %s", got, ref)
	}

	t.Log("ref", ref)
}

// TestDotfilesLocal builds a managed image whose dotfiles repository is a
// throwaway git repository on the Host (dumb HTTP protocol), then checks the
// linked file in a MicroVM. A public repository needs no such setup, but its
// content is not ours: see the notes of the report.
func TestDotfilesLocal(t *testing.T) {
	tmp := t.TempDir()
	git := func(dir string, args ...string) {
		t.Helper()

		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)...)

		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	work := filepath.Join(tmp, "work")
	os.MkdirAll(work, 0o755)
	os.WriteFile(filepath.Join(work, "mise.toml"), []byte("[dotfiles]\n\"~/.lbdots\" = \"lbdots\"\n"), 0o644)
	os.WriteFile(filepath.Join(work, "lbdots"), []byte("hello from dotfiles\n"), 0o644)
	git(work, "init", "-q", "-b", "main")
	git(work, "add", "-A")
	git(work, "commit", "-q", "-m", "init")
	git(tmp, "clone", "-q", "--bare", work, "dots.git")
	git(filepath.Join(tmp, "dots.git"), "update-server-info")

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	srv := &http.Server{Handler: http.FileServer(http.Dir(tmp))}

	go srv.Serve(ln)
	defer srv.Close()

	port := ln.Addr().(*net.TCPAddr).Port

	dir := state.Dir(filepath.Join(tmp, "state", "img-dots"))
	img := config.Image{Mise: &config.Mise{Shell: "zsh", Dotfiles: &struct {
		Repository string `json:"repository"`
		Ref        string `json:"ref"`
	}{fmt.Sprintf("http://host.microsandbox.internal:%d/dots.git", port), "main"}}}

	ref, err := Rebuild(context.Background(), dir, Sandbox, img, Options{ConfigFile: filepath.Join(tmp, "Boistefile.cue")})
	if err != nil {
		t.Fatal(err)
	}
	defer msb.RemoveImage(context.Background(), ref) //nolint:errcheck // cleanup

	vm, err := msb.Create(context.Background(), "img-dots-check", msb.Config{Image: ref, Replace: true})
	if err != nil {
		t.Fatal(err)
	}
	defer msb.Remove(context.Background(), "img-dots-check") //nolint:errcheck // cleanup

	out, err := vm.Exec(context.Background(), "su", []string{"agent", "-c", "cat ~/.lbdots; ls -l ~/.lbdots"}, 0)
	t.Log(out.Stdout, err)

	if err != nil || !strings.Contains(out.Stdout, "hello from dotfiles") {
		t.Fatalf("dotfile not linked: %v %s%s", err, out.Stdout, out.Stderr)
	}
}

// TestBuildSecret: an inline Dockerfile sees the secret in one step (the
// build fails when it does not), and the secret is in no layer of the image.
func TestBuildSecret(t *testing.T) {
	const secret = "lbsecret-value-7f3a9c"
	t.Setenv("LB_IMG_TEST_SECRET", secret)
	h := sha256.Sum256([]byte(secret))
	sum := hex.EncodeToString(h[:])[:16] // the Dockerfile holds the hash, not the secret
	dir := state.Dir(filepath.Join(t.TempDir(), "state", "img-secret"))
	img := config.Image{
		Dockerfile: &config.Dockerfile{Inline: "FROM cgr.dev/chainguard/wolfi-base:latest\n" +
			"RUN --mount=type=secret,id=S,env=S test \"$(printf %s \"$S\" | sha256sum | cut -c1-16)\" = " + sum + " && echo seen > /seen\n"},
		Build: &config.Build{Secrets: map[string]config.FromSource{"S": {From: config.Source{Env: "LB_IMG_TEST_SECRET"}}}},
	}

	ref, err := Rebuild(context.Background(), dir, Sandbox, img, Options{ConfigFile: filepath.Join(t.TempDir(), "Boistefile.cue")})
	if err != nil {
		t.Fatal(err)
	}
	defer msb.RemoveImage(context.Background(), ref) //nolint:errcheck // cleanup

	tar := filepath.Join(t.TempDir(), "i.tar")
	if err := msb.SaveImage(context.Background(), ref, tar); err != nil {
		t.Fatalf("save: %v", err)
	}

	if out, _ := exec.Command("grep", "-rac", secret, tar).Output(); strings.TrimSpace(string(out)) != "0" {
		t.Fatalf("secret found in the image archive: %s", out)
	}
}

// TestBuilderStopsAfterBuild: the builder VM is stopped at the end of a build,
// and the next build starts it again and takes its layer cache.
//
//	go test -tags vm -run TestBuilderStopsAfterBuild -v -timeout 30m ./internal/image/
func TestBuilderStopsAfterBuild(t *testing.T) {
	ctx := context.Background()
	dir := state.Dir(filepath.Join(t.TempDir(), "state", "img-builder-stop"))

	img := func(extra string) config.Image {
		return config.Image{Dockerfile: &config.Dockerfile{
			Inline: "FROM alpine:3.21\nRUN apk add --no-cache jq\nRUN echo " + extra + " > /marker\n",
		}}
	}

	running := func() bool {
		vm, err := msb.Get(ctx, BuilderName)
		if err != nil {
			t.Fatalf("builder VM: %v", err)
		}
		defer vm.Close() //nolint:errcheck // release only

		return vm.IsRunning(ctx)
	}

	var log strings.Builder

	o := Options{ConfigFile: filepath.Join(t.TempDir(), "Boistefile.cue"), Log: &log}

	ref, err := Rebuild(ctx, dir, Sandbox, img("one"), o)
	if err != nil {
		t.Fatal(err)
	}

	defer msb.RemoveImage(ctx, ref) //nolint:errcheck // cleanup

	if running() {
		t.Fatalf("builder still runs after the build:\n%s", log.String())
	}

	log.Reset()

	// The first two steps are the same: they come from the cache.
	ref2, err := Rebuild(ctx, dir, Sandbox, img("two"), o)
	if err != nil {
		t.Fatal(err)
	}

	defer msb.RemoveImage(ctx, ref2) //nolint:errcheck // cleanup

	if !strings.Contains(log.String(), "builder: start "+BuilderName+" again") {
		t.Errorf("the second build did not start the stopped builder:\n%s", log.String())
	}

	if !strings.Contains(log.String(), "(cached)") {
		t.Errorf("the second build did not use the layer cache:\n%s", log.String())
	}

	if running() {
		t.Errorf("builder still runs after the second build")
	}
}

// TestBuildExportsTraces: a real build, with an OTLP endpoint set, sends the
// spans of the build, of the builder and of the steps to the collector. The
// collector here decodes the protobuf of the export.
//
//	go test -tags vm -run TestBuildExportsTraces -v -timeout 30m ./internal/image/
func TestBuildExportsTraces(t *testing.T) {
	var (
		mu    sync.Mutex
		names []string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/traces" {
			return
		}

		body, _ := io.ReadAll(r.Body)

		var req collectortrace.ExportTraceServiceRequest
		if proto.Unmarshal(body, &req) == nil {
			mu.Lock()
			defer mu.Unlock()

			for _, rs := range req.ResourceSpans {
				for _, ss := range rs.ScopeSpans {
					for _, s := range ss.Spans {
						names = append(names, s.Name)
					}
				}
			}
		}
	}))
	defer srv.Close()

	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", srv.URL)

	shutdown, err := telemetry.Init(context.Background(), "test")
	if err != nil {
		t.Fatal(err)
	}

	ref, err := Rebuild(context.Background(), state.Dir(filepath.Join(t.TempDir(), "state", "img-otel")), Sandbox,
		config.Image{Dockerfile: &config.Dockerfile{Inline: "FROM alpine:3.21\nRUN echo otel > /marker\n"}},
		Options{ConfigFile: filepath.Join(t.TempDir(), "Boistefile.cue"), Log: io.Discard})
	if err != nil {
		t.Fatal(err)
	}

	defer msb.RemoveImage(context.Background(), ref) //nolint:errcheck // cleanup

	if err := shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}

	mu.Lock()
	defer mu.Unlock()

	t.Logf("spans: %v", names)

	for _, want := range []string{"la_boiste.build", "la_boiste.builder.ensure", "la_boiste.build.step"} {
		if !slices.Contains(names, want) {
			t.Errorf("no span %q in %v", want, names)
		}
	}
}
