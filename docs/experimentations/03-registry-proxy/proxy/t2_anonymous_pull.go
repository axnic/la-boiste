package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/remote"

	"la-boiste/experimentations/registryproxy/internal/proxy"
	"la-boiste/experimentations/registryproxy/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// AnonymousPull is experimentation T2: docker pull alpine, no configuration.
type AnonymousPull struct{ base }

var _ = experiment.Register(&AnonymousPull{base{Info: experiment.Info{
	ID: "T2", Name: "anonymous-pull", Domain: "pull", DependsOn: []string{"T1"},
	Description: "A real docker daemon in a VM, whose only egress is the proxy, runs `docker pull alpine` like on a normal machine: anonymous, through the proxy, same digest as Docker Hub; another platform of the multi-arch index works too; `docker run` and `docker build` RUN get no proxy variable nor token (positive control with a proxy in the client config).",
}}})

// Run pulls from Docker Hub through a proxy without configuration.
func (x *AnonymousPull) Run(e *experiment.E) {
	var want, wantAMD64 string
	if e.Step("upstream-digest", func() error {
		ref, err := name.ParseReference(hubRef)
		if err != nil {
			return err
		}
		d, err := remote.Head(ref)
		if err != nil {
			return err
		}
		want = d.Digest.String()
		idx, err := remote.Index(ref)
		if err != nil {
			return err
		}
		m, err := idx.IndexManifest()
		if err != nil {
			return err
		}
		for _, d := range m.Manifests {
			if d.Platform != nil && d.Platform.Satisfies(v1.Platform{OS: "linux", Architecture: "amd64"}) {
				wantAMD64 = d.Digest.String()
			}
		}
		x.logf(e, "docker hub %s: index %s (%d manifests), linux/amd64 %s", hubRef, want, len(m.Manifests), wantAMD64)
		return nil
	}) != nil {
		return
	}
	var p *proxy.Proxy
	if e.Step("start-proxy", func() (err error) {
		p, err = x.startProxy(e, "t2.cue", gabaritSrc("T2_anonymous-pull.cue"), nil, nil)
		return
	}) != nil {
		return
	}
	var v *vm.VM
	var gw string
	if e.Step("start-vm-dockerd", func() (err error) { v, gw, err = x.dockerVM(e, "lb-r-t2", p); return }) != nil {
		return
	}
	if e.Step("docker-pull-alpine", func() error {
		start := time.Now()
		if err := x.vmOK(e, v, "docker pull "+hubRef); err != nil {
			return err
		}
		e.Measure("pull-ms", float64(time.Since(start).Milliseconds()), "ms")
		got, err := x.repoDigest(e, v, hubRef)
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("digest in the VM %s, docker hub %s", got, want)
		}
		return nil
	}) != nil {
		return
	}
	e.Step("through-proxy-anonymous", func() error {
		logs := x.logText()
		if !strings.Contains(logs, "proxy: connect host=docker.io") || !strings.Contains(logs, "ok method=GET host=docker.io path=/v2/library/alpine/manifests/") {
			return fmt.Errorf("the proxy log shows no pull of library/alpine")
		}
		r, err := x.sh(e, v, "test -e /root/.docker/config.json && cat /root/.docker/config.json; echo none", time.Minute)
		if err != nil || strings.TrimSpace(r.Stdout) != "none" {
			return fmt.Errorf("the VM has a docker client config (docker login?): %q %v", trunc(r.Out(), 200), err)
		}
		return nil
	})
	e.Step("run-pulled-image", func() error {
		r, err := x.sh(e, v, "docker run --rm "+hubRef+" cat /etc/alpine-release", 2*time.Minute)
		if err == nil && (r.Code != 0 || !strings.HasPrefix(strings.TrimSpace(r.Stdout), "3.21")) {
			err = fmt.Errorf("exit %d: %s", r.Code, trunc(r.Out(), 300))
		}
		return err
	})
	// The environment of `docker run` and of a `docker build` RUN step, no flag.
	// The daemon proxy (daemon.json) does not reach containers; a proxy in the
	// client config does: it is the positive control, removed after.
	probe := func(what string, leak bool) error {
		if err := x.envProbe(e, v, p, what+" docker run", "docker run --rm "+hubRef+" env", leak); err != nil {
			return err
		}
		return x.envProbe(e, v, p, what+" docker build RUN", "mkdir -p /run/lb/ctx && printf 'FROM "+hubRef+"\\nRUN env\\n' > /run/lb/Dockerfile && docker build --no-cache --progress=plain -f /run/lb/Dockerfile /run/lb/ctx 2>&1", leak)
	}
	e.Step("control-proxy-env-seen-with-client-config", func() error {
		if err := x.vmOK(e, v, "mkdir -p /root/.docker && touch /root/.docker/config.json && chmod 600 /root/.docker/config.json"); err != nil {
			return err
		}
		cfg := fmt.Sprintf(`{"proxies": {"default": {"httpsProxy": %q}}}`, p.URL(gw).Reveal())
		if err := v.WriteFile(bg, "/root/.docker/config.json", []byte(cfg)); err != nil {
			return err
		}
		return probe("control", true)
	})
	e.Step("no-proxy-env-in-containers", func() error {
		if err := x.vmOK(e, v, "rm /root/.docker/config.json"); err != nil {
			return err
		}
		return probe("daemon proxy only", false)
	})
	e.Step("multi-arch-other-platform", func() error {
		if wantAMD64 == "" {
			return fmt.Errorf("the docker hub index has no linux/amd64 manifest")
		}
		if err := x.vmOK(e, v, "docker pull --platform linux/amd64 "+hubRef); err != nil {
			return err
		}
		if !strings.Contains(x.logText(), "path=/v2/library/alpine/manifests/"+wantAMD64) {
			return fmt.Errorf("the proxy did not serve the linux/amd64 manifest %s", wantAMD64)
		}
		return nil
	})
}
