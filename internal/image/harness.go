package image

import (
	"fmt"
	"sort"
	"strings"

	"la-boiste/internal/config"
)

// Each harness goes where its own install method puts it: the npm global
// prefix (/usr/local on Wolfi, root owned) or ~/.local/bin of the agent.
type harness struct {
	Npm     string   // npm package, when the method is npm
	Domains []string // build network the install needs
}

var npmDomains = []string{"registry.npmjs.org"}

// harnesses is the catalog of the schema.
var harnesses = map[string]harness{
	"claude":   {Npm: "@anthropic-ai/claude-code", Domains: append([]string{"storage.googleapis.com"}, npmDomains...)},
	"codex":    {Npm: "@openai/codex", Domains: npmDomains},
	"gemini":   {Npm: "@google/gemini-cli", Domains: npmDomains},
	"opencode": {Npm: "opencode-ai", Domains: npmDomains},
	"copilot":  {Npm: "@github/copilot", Domains: npmDomains},
	"qwen":     {Npm: "@qwen-code/qwen-code", Domains: npmDomains},
	"auggie":   {Npm: "@augmentcode/auggie", Domains: npmDomains},
	// Release binary of GitHub (glibc, arm64).
	"goose": {Domains: []string{"github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com"}},
}

// harnessSteps writes one RUN as root for apk, npm and goose: each layer is a
// full copy of its parent in the native snapshotter of BuildKit.
func harnessSteps(w func(string, ...any), names []string) {
	if len(names) == 0 {
		return
	}
	var npm, allow []string
	goose := false
	for _, n := range sorted(names) {
		if n == "goose" {
			goose = true
			continue
		}
		npm = append(npm, harnesses[n].Npm)
		allow = append(allow, harnesses[n].Npm)
	}
	run := []string{"apk add --no-cache curl bzip2"}
	if len(npm) > 0 {
		run[0] += " nodejs-24 npm"
		// npm 12 blocks install scripts by default; allow only the harness
		// packages (claude and opencode fetch their native binary there).
		run = append(run, fmt.Sprintf("npm install -g --no-fund --no-audit --cache /tmp/lb-npm --allow-scripts=%s %s",
			strings.Join(allow, ","), strings.Join(npm, " ")), "rm -rf /tmp/lb-npm")
	}
	if goose {
		run = append(run, fmt.Sprintf("mkdir -p %[1]s/.local/bin && curl -fsSL https://github.com/block/goose/releases/latest/download/goose-aarch64-unknown-linux-gnu.tar.bz2 | tar -xj -C %[1]s/.local/bin && chown -R agent:agent %[1]s/.local", home))
	}
	w("RUN %s", strings.Join(run, " && "))
}

func sorted(s []string) []string {
	c := append([]string{}, s...)
	sort.Strings(c)
	return c
}

// The engines. The image holds no proxy URL, no token and no CA: the runtime
// writes them in each instance.
const (
	dockerPkgs   = "docker-29 mount"
	podmanPkgs   = "podman buildah fuse-overlayfs aardvark-dns mount"
	rootlessPkgs = "slirp4netns just-newuidmap-newgidmap"

	// registriesConf: unqualified names resolve on Docker Hub only.
	registriesConf = `unqualified-search-registries = ["docker.io"]`

	// wrapDir is the directory of the wrappers in the build context.
	wrapDir = "lb-wrap"

	podmanSocket = "/run/podman/podman.sock"
)

func engineSteps(w func(string, ...any), m *config.Mise) {
	e := m.ContainerEngine
	switch {
	case e == nil:
	case e.Docker != nil:
		// dockerd and containerd run as root; the agent uses the socket
		// through the docker group (equal to root in the VM).
		w("RUN apk add --no-cache %s && (addgroup -S docker 2>/dev/null || true) && addgroup agent docker", dockerPkgs)
	case e.Podman != nil:
		// Wrappers first in PATH: podman 6 and buildah 1.43 do not apply
		// [containers] http_proxy = false to builds, so a RUN step gets the
		// proxy token; the wrappers add --http-proxy=false.
		w("COPY --chmod=755 %s/ /usr/local/bin/", wrapDir)
		reg := fmt.Sprintf("mkdir -p /etc/containers && printf '%%s\\n' %s > /etc/containers/registries.conf", shq(registriesConf))
		if e.Podman.Rootless {
			// One subordinate id range. newuidmap and newgidmap get setuid
			// root: their file capabilities do not reach the sandbox.
			w("RUN apk add --no-cache %s %s && chmod u+s /usr/bin/newuidmap /usr/bin/newgidmap && echo agent:100000:65536 > /etc/subuid && echo agent:100000:65536 > /etc/subgid && %s", podmanPkgs, rootlessPkgs, reg)
		} else {
			// Root: the runtime starts the podman service as root; the agent
			// uses its socket through the podman group.
			w("RUN apk add --no-cache %s && (addgroup -S podman 2>/dev/null || true) && addgroup agent podman && %s", podmanPkgs, reg)
			w("ENV CONTAINER_HOST=unix://%s", podmanSocket)
		}
	}
}

// wrapper adds --http-proxy=false to the build commands of tool, then runs
// the real binary.
// ponytail: only the first argument is read; a global flag before the
// subcommand (podman --log-level x build) skips the wrapper, and an explicit
// --http-proxy=true after it wins. The wrapper protects the build steps, not
// against the agent, which can read the token anyway.
const wrapper = `#!/bin/sh
# la-boiste: keep the proxy token out of RUN steps. podman 6 and buildah 1.43
# do not apply [containers] http_proxy = false of containers.conf to builds.
real=/usr/bin/%[1]s
case "$1" in
build|bud|build-using-dockerfile)
	sub=$1; shift; exec "$real" "$sub" --http-proxy=false "$@" ;;
image)
	if [ "$2" = build ]; then shift 2; exec "$real" image build --http-proxy=false "$@"; fi ;;
esac
exec "$real" "$@"
`
