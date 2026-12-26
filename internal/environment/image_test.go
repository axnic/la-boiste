package environment

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"la-boiste/internal/config"
	"la-boiste/internal/image"
	"la-boiste/internal/runtime/state"
)

// The image package and the configuration give the same name to the sandbox
// image.
func TestSandboxImageName(t *testing.T) {
	t.Parallel()

	if image.Sandbox != config.SandboxImage {
		t.Errorf("image.Sandbox = %q, config.SandboxImage = %q", image.Sandbox, config.SandboxImage)
	}
}

func TestLastLines(t *testing.T) {
	path := t.TempDir() + "/build.log"
	if err := os.WriteFile(path, []byte("a\nb\nc\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if got := lastLines(path, 2); len(got) != 2 || got[0] != "b" || got[1] != "c" {
		t.Errorf("lastLines = %q", got)
	}

	if got := lastLines(path+".missing", 2); len(got) != 1 || got[0] != "" {
		t.Errorf("missing file: %q", got)
	}
}

// fakeImages replaces the image store for one test. states gives the state of
// each image built from a file, by name; an image given by its reference is
// "reference". A built image has the hash "0123456789abcdef".
func fakeImages(t *testing.T, states map[string]ImageState) {
	t.Helper()

	saved := images

	t.Cleanup(func() { images = saved })

	images.state = func(_ state.Dir, name string, img config.Image) (string, error) {
		if img.Ref != "" {
			return string(ImageReference), nil
		}

		if states[name] == "" {
			return "", errors.New("unknown state")
		}

		return string(states[name]), nil
	}
	images.stale = func(_ state.Dir, name string, _ config.Image) (bool, error) {
		return states[name] == ImageStale, nil
	}
	images.ref = func(_ state.Dir, name string) string {
		if states[name] == ImageCurrent || states[name] == ImageStale {
			return "lb-demo-" + name + ":0123456789abcdef"
		}

		return ""
	}
	images.list = func() ([]image.Info, error) {
		return []image.Info{{Ref: "alpine:3", Bytes: 4 << 20}, {Ref: "lb-demo-mcp-git:0123456789abcdef", Bytes: 1 << 20}}, nil
	}
	images.built = func(_ state.Dir, name string) string {
		if states[name] == ImageCurrent || states[name] == ImageStale {
			return "0123456789abcdef"
		}

		return ""
	}
}

// demo is an environment with three images: the sandbox and the MCP server
// "git", built from a file, and the MCP server "ref", an existing reference.
func demo(t *testing.T) *Environment {
	t.Helper()

	spec := &config.Spec{Name: "demo"}
	spec.Sandbox.Image = config.Image{Dockerfile: &config.Dockerfile{}}
	spec.Toolset.MCP.Servers = map[string]config.MCPServer{
		"git": {Image: config.Image{Dockerfile: &config.Dockerfile{}}},
		"ref": {Image: config.Image{Ref: "alpine:3"}},
	}

	return &Environment{Spec: spec, Dir: state.Dir(t.TempDir())}
}

func TestPendingBuilds(t *testing.T) {
	tests := []struct {
		name     string
		states   map[string]ImageState
		all      bool
		expected []Build
	}{
		{
			name:     "missing only",
			states:   map[string]ImageState{"sandbox": ImageMissing, "mcp-git": ImageCurrent},
			expected: []Build{{Image: "sandbox", Reason: ReasonMissing}},
		},
		{
			name:     "stale only",
			states:   map[string]ImageState{"sandbox": ImageCurrent, "mcp-git": ImageStale},
			expected: []Build{{Image: "mcp-git", Reason: ReasonStale}},
		},
		{
			name:     "all adds the current ones",
			states:   map[string]ImageState{"sandbox": ImageStale, "mcp-git": ImageCurrent},
			all:      true,
			expected: []Build{{Image: "sandbox", Reason: ReasonStale}, {Image: "mcp-git", Reason: ReasonAll}},
		},
		{
			name:   "nothing to build",
			states: map[string]ImageState{"sandbox": ImageCurrent, "mcp-git": ImageCurrent},
		},
		{
			name:     "unknown state is not listed",
			states:   map[string]ImageState{"mcp-git": ImageMissing},
			all:      true,
			expected: []Build{{Image: "mcp-git", Reason: ReasonMissing}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeImages(t, tt.states)

			if got := demo(t).PendingBuilds(tt.all); !slices.Equal(got, tt.expected) {
				t.Errorf("PendingBuilds(%v) = %v, want %v", tt.all, got, tt.expected)
			}
		})
	}
}

// Rebuild builds every image built from a file, never a reference.
func TestRebuildTargets(t *testing.T) {
	tests := []struct {
		name     string
		states   map[string]ImageState
		expected []Build
	}{
		{
			name:     "current images",
			states:   map[string]ImageState{"sandbox": ImageCurrent, "mcp-git": ImageCurrent},
			expected: []Build{{Image: "sandbox", Reason: ReasonRebuild}, {Image: "mcp-git", Reason: ReasonRebuild}},
		},
		{
			name:     "a stale image says why",
			states:   map[string]ImageState{"sandbox": ImageMissing, "mcp-git": ImageStale},
			expected: []Build{{Image: "sandbox", Reason: ReasonRebuild}, {Image: "mcp-git", Reason: ReasonStale}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeImages(t, tt.states)

			if got := demo(t).RebuildTargets(); !slices.Equal(got, tt.expected) {
				t.Errorf("RebuildTargets() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestStaleImages(t *testing.T) {
	fakeImages(t, map[string]ImageState{"sandbox": ImageStale, "mcp-git": ImageCurrent})

	if got := demo(t).staleImages(); !maps.Equal(got, map[string]bool{"sandbox": true}) {
		t.Errorf("staleImages() = %v, want only the sandbox", got)
	}
}

// Build skips the references and the current images: with nothing to build,
// it resolves no key and builds nothing.
func TestBuildNothingToDo(t *testing.T) {
	fakeImages(t, map[string]ImageState{"sandbox": ImageCurrent, "mcp-git": ImageCurrent})

	rep := &fakeReporter{}

	result, err := demo(t).Build(t.Context(), rep, false)
	if err != nil || result != (BuildResult{Skipped: 3}) {
		t.Fatalf("Build = %+v, %v, want 3 skipped", result, err)
	}

	want := []string{"Image sandbox Up to date 0123456789ab", "Image mcp-git Up to date 0123456789ab", "Image mcp-ref Existing nothing to build: alpine:3"}

	var got []string
	for _, s := range rep.steps {
		got = append(got, strings.Join([]string{s.Kind, s.Name, s.Action, s.Detail}, " "))
	}

	if !slices.Equal(got, want) {
		t.Errorf("steps = %q, want %q", got, want)
	}

	if !slices.Equal(rep.headers, []string{"Building demo"}) {
		t.Errorf("headers = %q, want one", rep.headers)
	}
}

func TestBuildError(t *testing.T) {
	cause := errors.New("exit status 1")
	err := fmt.Errorf("start demo: %w", &BuildError{Image: "sandbox", Err: cause})

	if !errors.Is(err, cause) || err.Error() != "start demo: build image sandbox: exit status 1" {
		t.Errorf("err = %v", err)
	}
}

// Build builds the stale images. A failed build tells the end of its log and
// stops the others.
func TestBuildStale(t *testing.T) {
	fakeImages(t, map[string]ImageState{"sandbox": ImageStale, "mcp-git": ImageStale})

	images.list = func() ([]image.Info, error) {
		return []image.Info{{Ref: "lb-demo-sandbox:0123", Bytes: 307 << 20}}, nil
	}
	images.ref = func(_ state.Dir, name string) string { return "lb-demo-" + name + ":0123" }
	images.rebuild = func(_ context.Context, _ state.Dir, name string, _ config.Image, o image.Options) (string, error) {
		o.Log.Write([]byte("step 1\nstep 2\n")) //nolint:errcheck // a fake build log

		if !o.NoCache {
			t.Error("WithoutCache does not reach the build")
		}

		if name == "mcp-git" {
			return "", errors.New("exit status 1")
		}

		return "lb-demo-" + name + ":0123", nil
	}

	rep := &fakeReporter{}
	env := demo(t)

	result, err := env.WithoutCache().Build(t.Context(), rep, false)

	var buildErr *BuildError
	if !errors.As(err, &buildErr) || buildErr.Image != "mcp-git" || result.Built != 1 {
		t.Fatalf("Build = %+v, %v, want the sandbox built and mcp-git failed", result, err)
	}

	built, failed := rep.steps[0], rep.steps[1]
	if built.Action != "Built" || built.Detail != "0123456789ab" || built.Bytes != 307<<20 || failed.Action != "Failed" || failed.Outcome != OutcomeFailed {
		t.Errorf("steps = %+v", rep.steps)
	}

	if !slices.Equal(rep.failedTail, []string{"step 1", "step 2"}) || rep.failedLog != env.Dir.Path("build-mcp-git.log") {
		t.Errorf("BuildFailed(%q, %q)", rep.failedLog, rep.failedTail)
	}
}
