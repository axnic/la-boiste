package gen

import "fmt"

// The features give the agent one container engine (the schema refuses
// both). The image holds no proxy URL, no token and no CA: the runtime writes
// them in each instance (see the program, runtime.go).

// dockerPkgs: docker-29 pulls the client, buildx, dockerd-29, containerd,
// runc and iptables.
const dockerPkgs = "docker-29 mount"

// podmanPkgs: mount: the runtime mounts tmpfs and cgroup2 (all images).
// rootlessPkgs: the setuid helpers of rootless user namespaces.
const (
	podmanPkgs   = "podman buildah fuse-overlayfs aardvark-dns mount"
	rootlessPkgs = "slirp4netns just-newuidmap-newgidmap"
)

// registriesConf: unqualified names resolve on Docker Hub only.
const registriesConf = `unqualified-search-registries = ["docker.io"]`

func featureSteps(w func(string, ...any), f map[string]any) {
	if _, ok := f["docker"]; ok {
		// dockerd and containerd run as root; the agent uses the socket
		// through the docker group (equal to root in the VM: DESIGN section 7).
		w("RUN apk add --no-cache %s && (addgroup -S docker 2>/dev/null || true) && addgroup agent docker", dockerPkgs)
	}
	if p, ok := f["podman"].(map[string]any); ok {
		// Wrappers first in PATH: podman 6 and buildah 1.43 do not apply
		// [containers] http_proxy = false to builds (T8), so a RUN step gets
		// the proxy token; the wrappers add --http-proxy=false.
		w("COPY --chmod=755 %s /usr/local/bin/", wrapDir+"/")
		reg := fmt.Sprintf("mkdir -p /etc/containers && printf '%%s\\n' %s > /etc/containers/registries.conf", shq(registriesConf))
		if rootless(p) {
			// Rootless for the agent: one subordinate id range. newuidmap
			// and newgidmap get setuid root: their file capabilities (xattr)
			// do not reach the sandbox (BuildKit export, msb load).
			w("RUN apk add --no-cache %s %s && chmod u+s /usr/bin/newuidmap /usr/bin/newgidmap && echo agent:100000:65536 > /etc/subuid && echo agent:100000:65536 > /etc/subgid && %s", podmanPkgs, rootlessPkgs, reg)
		} else {
			// Root: the runtime starts the podman service as root; the agent
			// uses its socket through the podman group (equal to root in the
			// VM, as the docker group). The podman CLI of the agent is a
			// remote client; buildah has no service: root only.
			w("RUN apk add --no-cache %s && (addgroup -S podman 2>/dev/null || true) && addgroup agent podman && %s", podmanPkgs, reg)
			w("ENV CONTAINER_HOST=unix://%s", PodmanSocket)
		}
	}
}

// PodmanSocket is the socket of the root podman service.
const PodmanSocket = "/run/podman/podman.sock"

// rootless: the podman default when rootless is not set.
func rootless(p map[string]any) bool {
	r, ok := p["rootless"].(bool)
	return !ok || r
}

// wrapDir is the directory of the wrappers in the build context.
const wrapDir = "lb-wrap"

// wrapper adds --http-proxy=false to the build commands of tool (build, bud,
// build-using-dockerfile, image build, buildx build), then runs
// the real binary. ponytail: only the first argument is read; a global flag
// before the subcommand (podman --log-level x build) skips the wrapper, and
// an explicit --http-proxy=true after it wins. The agent can call /usr/bin
// directly: the wrapper protects the build steps, not against the agent,
// which can read the token anyway.
const wrapper = `#!/bin/sh
# la-boiste: keep the proxy token out of RUN steps. podman 6 and buildah 1.43
# do not apply [containers] http_proxy = false of containers.conf to builds.
real=/usr/bin/%[1]s
case "$1" in
build|bud|build-using-dockerfile)
	sub=$1; shift; exec "$real" "$sub" --http-proxy=false "$@" ;;
image|buildx)
	if [ "$2" = build ]; then sub=$1; shift 2; exec "$real" "$sub" build --http-proxy=false "$@"; fi ;;
esac
exec "$real" "$@"
`

func featureFiles(f map[string]any, ctx Context) {
	if _, ok := f["podman"]; ok {
		for _, t := range []string{"podman", "buildah"} {
			ctx[wrapDir+"/"+t] = []byte(fmt.Sprintf(wrapper, t))
		}
	}
}
