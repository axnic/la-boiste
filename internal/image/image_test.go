package image

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/runtime/state"
)

// The hash changes with each input, and with nothing else.
func TestHash(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte("FROM alpine\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "app.txt"), []byte("1"), 0o644)

	img := func() config.Image {
		return config.Image{
			Dockerfile: &config.Dockerfile{Path: filepath.Join(dir, "Dockerfile"), Context: dir, Args: map[string]string{"A": "1"}},
			Build:      &config.Build{AllowOutbound: []string{"example.org"}},
		}
	}
	hash := func(i config.Image) string {
		j, err := prepare(i)
		if err != nil {
			t.Fatal(err)
		}

		return j.hash
	}

	base := hash(img())
	if hash(img()) != base {
		t.Fatal("hash not stable")
	}

	i := img()

	i.Build.AllowOutbound = nil // the build network is not an input of the content
	if hash(i) != base {
		t.Error("build network changed the hash")
	}

	i = img()

	i.Dockerfile.Args["A"] = "2"
	if hash(i) == base {
		t.Error("arg ignored")
	}

	i = img()

	i.Dockerfile.Target = "dev"
	if hash(i) == base {
		t.Error("target ignored")
	}

	os.WriteFile(filepath.Join(dir, "app.txt"), []byte("2"), 0o644)

	if hash(img()) == base {
		t.Error("context file ignored")
	}

	os.WriteFile(filepath.Join(dir, "app.txt"), []byte("1"), 0o644)
	os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte("FROM alpine:3\n"), 0o644)

	if hash(img()) == base {
		t.Error("Dockerfile ignored")
	}
}

func TestBuildNetwork(t *testing.T) {
	if n := netOf(nil); !n.Open {
		t.Error("no build block: the network must be open")
	}

	if n := netOf(&config.Build{AllowOutbound: []string{}}); n.Open {
		t.Error("an empty list closes the network")
	}
}

// The cache volume never goes under its default size: a small build.resources.disk
// must not cost the cache of the other environments.
func TestBuilderCache(t *testing.T) {
	small := netOf(&config.Build{Resources: config.Resources{Disk: "16G"}})
	if small.key() != netOf(nil).key() {
		t.Error("a disk under the default size recreates the builder")
	}

	cfg, _, err := builderConfig(netOf(&config.Build{Resources: config.Resources{Disk: "64G"}}))
	if err != nil {
		t.Fatal(err)
	}

	if m := cfg.Mounts["/var/lib/buildkit"]; m.Volume != cacheVolume || !m.IsDisk || m.SizeMiB != 64<<10 {
		t.Errorf("mount of the cache = %+v", m)
	}

	if _, ok := frontendAttrs(request{})["no-cache"]; ok {
		t.Error("no-cache without the option")
	}

	if v, ok := frontendAttrs(request{NoCache: true})["no-cache"]; !ok || v != "" {
		t.Error("NoCache must send an empty no-cache: a value names the stages")
	}
}

// Prune removes the images of this environment that no record names, and
// nothing else; Remove removes the recorded ones.
func TestPruneAndRemove(t *testing.T) {
	saved := images

	t.Cleanup(func() { images = saved })

	store := map[string]bool{"lb-e-sandbox:aaa": true, "lb-e-sandbox:bbb": true, "lb-e-mcp-x:ccc": true, "lb-e-b-sandbox:ddd": true, "alpine:3": true}
	images.list = func(context.Context) ([]Info, error) {
		var l []Info
		for r := range store {
			l = append(l, Info{Ref: r})
		}

		return l, nil
	}
	images.remove = func(_ context.Context, r string) error {
		delete(store, r)

		return nil
	}
	images.exists = func(_ context.Context, r string) bool { return store[r] }
	dir := state.Dir(filepath.Join(t.TempDir(), "e"))
	dir.Create()
	dir.WriteFile(refFile(Sandbox), []byte("lb-e-sandbox:bbb\n"))
	dir.WriteFile(hashFile(Sandbox), []byte("bbb\n"))

	if gone := Prune(dir); !slices.Equal(slices.Sorted(slices.Values(gone)), []string{"lb-e-mcp-x:ccc", "lb-e-sandbox:aaa"}) {
		t.Errorf("Prune removed %v", gone)
	}

	if gone, err := Remove(dir); err != nil || !slices.Equal(gone, []string{"lb-e-sandbox:bbb"}) {
		t.Errorf("Remove = %v, %v", gone, err)
	}

	if !store["lb-e-b-sandbox:ddd"] || !store["alpine:3"] || len(store) != 2 {
		t.Errorf("left %v", store)
	}
}

// A file that .dockerignore excludes is not in the context: it does not change
// the hash. The negations and the directory patterns of Docker apply.
func TestHashDockerignore(t *testing.T) {
	dir := t.TempDir()
	w := func(p, s string) {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		os.WriteFile(filepath.Join(dir, p), []byte(s), 0o644)
	}
	w("app.txt", "1")
	w("logs/a.log", "1")
	w("tmp/x", "1")
	w("tmp/keep", "1")
	w(".dockerignore", "logs\ntmp/*\n!tmp/keep\n")

	img := config.Image{Dockerfile: &config.Dockerfile{Inline: "FROM alpine\n", Context: dir}}
	hash := func() string {
		j, err := prepare(img)
		if err != nil {
			t.Fatal(err)
		}

		return j.hash
	}
	base := hash()

	for _, c := range []struct {
		path    string
		changes bool
	}{
		{"logs/a.log", false},
		{"logs/new/b.log", false},
		{"tmp/x", false},
		{"tmp/keep", true},
		{"app.txt", true},
		{"new.txt", true},
	} {
		w(c.path, "2")

		if got := hash() != base; got != c.changes {
			t.Errorf("%s: hash changed = %v, want %v", c.path, got, c.changes)
		}

		base = hash()
	}
}

// With no .dockerignore, the hash is the one of the whole tree. It does not
// depend on the permissions of a symlink, which differ between Linux and macOS.
func TestHashNoDockerignore(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644)
	os.WriteFile(filepath.Join(dir, "sub", "b"), []byte("b"), 0o755)
	os.Symlink("a.txt", filepath.Join(dir, "link"))

	for p, m := range map[string]os.FileMode{"": 0o755, "sub": 0o755, "a.txt": 0o644, "sub/b": 0o755} {
		os.Chmod(filepath.Join(dir, p), m)
	}

	j, err := prepare(config.Image{Dockerfile: &config.Dockerfile{Inline: "FROM alpine\n", Context: dir}})
	if err != nil || j.hash != "b88131e603054a373e09883b98efed7c54eec702cfa8d90acdc5d09a5c00d9c0" {
		t.Errorf("hash = %v, %v", j.hash, err)
	}
}

// An image is a Dockerfile and nothing else: a reference or an empty image has
// nothing to build, and the Dockerfile text is a part of the hash.
func TestPrepareDockerfileOnly(t *testing.T) {
	if _, err := prepare(config.Image{}); err == nil {
		t.Error("an image with no Dockerfile is prepared")
	}

	a, err := prepare(config.Image{Dockerfile: &config.Dockerfile{Inline: "FROM alpine\n"}})
	if err != nil {
		t.Fatal(err)
	}

	b, _ := prepare(config.Image{Dockerfile: &config.Dockerfile{Inline: "FROM alpine:3\n"}})
	if a.hash == b.hash {
		t.Error("the text of an inline Dockerfile is not in the hash")
	}
}

// A build records its Dockerfile and its context: the plan tells which one
// changed. The Dockerfile is in its own context: its edit is not a change of
// the context.
func TestLastBuild(t *testing.T) {
	t.Parallel()

	src, dir := t.TempDir(), state.Dir(filepath.Join(t.TempDir(), "e"))
	df := filepath.Join(src, "Dockerfile")
	img := config.Image{Dockerfile: &config.Dockerfile{Path: df, Context: src}}
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(src, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	current := func() Inputs {
		in, err := Current(img)
		if err != nil {
			t.Fatal(err)
		}

		return in
	}

	write("Dockerfile", "FROM a\n")
	write("app.txt", "1")

	if _, ok := LastBuild(dir, Sandbox); ok {
		t.Fatal("a record with no build")
	}

	j, err := prepare(img)
	if err != nil {
		t.Fatal(err)
	}

	if err := j.record(dir, Sandbox, "lb-e-sandbox:1"); err != nil {
		t.Fatal(err)
	}

	write("Dockerfile", "FROM b\n")

	last, ok := LastBuild(dir, Sandbox)
	if now := current(); !ok || last.Dockerfile != "FROM a\n" || now.Dockerfile != "FROM b\n" || last.Context != now.Context {
		t.Errorf("after an edit of the Dockerfile: last %+v, now %+v", last, now)
	}

	write("app.txt", "2")

	if last.Context == current().Context {
		t.Error("a change of the context is not seen")
	}
}
