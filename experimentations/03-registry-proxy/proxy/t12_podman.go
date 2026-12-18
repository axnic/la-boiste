package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"

	"la-boiste/experimentations/registryproxy/internal/proxy"
	"la-boiste/experimentations/registryproxy/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// Podman is experimentation T12: podman as the client of the VM.
type Podman struct{ base }

var _ = experiment.Register(&Podman{base{Info: experiment.Info{
	ID: "T12", Name: "podman", Domain: "clients", DependsOn: []string{"T1"},
	Description: "podman (quay.io/podman/stable) in a VM whose only egress is the proxy, with the proxy URL and token in containers.conf [engine] env and the CA in the system trust: anonymous pull of alpine from Docker Hub (same digest), no proxy variable nor token in the environment of `podman run` and `podman build` RUN with [containers] http_proxy = false (positive control without it), pull from a configured registry with no registry credential in the VM, a push inside the glob arrives upstream with the same digest, a push outside is refused with zero upstream write, and the same proxy URL without the token fails (407).",
}}})

// podmanImage has podman (no skopeo, no buildah: see T13 for buildah).
const podmanImage = "quay.io/podman/stable"

// proxyConf is the containers.conf drop-in that gives the proxy to podman (and
// to buildah in T13). It holds the token: written, never logged.
const proxyConf = "/etc/containers/containers.conf.d/90-la-boiste.conf"

// Run uses a fake configured registry, and Docker Hub for the anonymous pull.
func (x *Podman) Run(e *experiment.E) {
	pass := "lbpod-" + randHex(12)
	x.secrets(e, pass, basic("ci", pass))
	up := x.fakeUpstream("ci", pass)
	var want, hubWant string
	if e.Step("seed-upstream-and-hub-digest", func() error {
		d, err := up.Push("team/app", "v1")
		if err != nil {
			return err
		}
		want = d.String()
		ref, err := name.ParseReference(hubRef)
		if err != nil {
			return err
		}
		hd, err := remote.Head(ref)
		if err != nil {
			return err
		}
		hubWant = hd.Digest.String()
		x.logf(e, "upstream team/app:v1 %s; docker hub %s %s", want, hubRef, hubWant)
		return nil
	}) != nil {
		return
	}
	x.setEnv("LB_T12_PASSWORD", pass)
	var p *proxy.Proxy
	if e.Step("start-proxy", func() (err error) {
		p, err = x.startProxy(e, "t12.cue", gabaritSrc("T12_podman.cue"), map[string]string{"push": up.URL()}, nil)
		return
	}) != nil {
		return
	}
	var v *vm.VM
	var gw string
	// conf gives the proxy URL u to podman.
	conf := func(u string) error {
		return v.WriteFile(bg, proxyConf, engineConf(u, true))
	}
	if e.Step("start-vm-podman", func() (err error) {
		if err = vm.Ready(bg); err != nil {
			return err
		}
		if v, err = vm.Create(bg, e, vm.Options{Name: "lb-r-t12", Image: podmanImage, MemoryMiB: 2048, HostPorts: []int{p.Port()}}); err != nil {
			return err
		}
		x.onCleanup(func() {
			if err := v.Delete(bg); err != nil {
				e.Warn("cleanup: %v", err)
			}
		})
		if gw, err = v.Gateway(bg); err != nil {
			return err
		}
		if err := v.WriteFile(bg, "/etc/pki/ca-trust/source/anchors/la-boiste.crt", p.CAPEM()); err != nil {
			return err
		}
		if err := x.vmOK(e, v, "update-ca-trust && mkdir -p /etc/containers/containers.conf.d && touch "+proxyConf+" && chmod 600 "+proxyConf); err != nil {
			return err
		}
		if err := conf(p.URL(gw).Reveal()); err != nil {
			return err
		}
		return x.vmOK(e, v, "podman --version && podman info --format '{{.Store.GraphDriverName}}' && env | grep -ci proxy || true")
	}) != nil {
		return
	}
	pullDigest := func(ref, d string) error {
		if err := x.vmOK(e, v, "podman pull "+ref); err != nil {
			return err
		}
		r, err := x.sh(e, v, "podman image inspect --format '{{json .RepoDigests}}' "+ref, time.Minute)
		if err == nil && (r.Code != 0 || !strings.Contains(r.Stdout, "@"+d)) {
			err = fmt.Errorf("%s: RepoDigests %s, want %s", ref, trunc(r.Out(), 300), d)
		}
		return err
	}

	e.Step("pull-alpine-anonymous", func() error {
		if err := pullDigest("docker.io/library/"+hubRef, hubWant); err != nil {
			return err
		}
		if !strings.Contains(x.logText(), "ok method=GET host=docker.io path=/v2/library/alpine/manifests/") {
			return errors.New("the proxy log shows no pull of library/alpine")
		}
		return nil
	})
	e.Step("pull-configured-registry", func() error { return pullDigest("push.example.com/team/app:v1", want) })
	// The environment of `podman run` and of a `podman build` RUN step, no flag.
	probe := func(what string, leak bool) error {
		if err := x.envProbe(e, v, p, what+" podman run", "podman run --rm docker.io/library/"+hubRef+" env", leak); err != nil {
			return err
		}
		return x.envProbe(e, v, p, what+" podman build RUN", "mkdir -p /run/lb/ctx && printf 'FROM docker.io/library/"+hubRef+"\\nRUN env; echo lbdone; sleep 2\\n' > /run/lb/Containerfile && podman build --no-cache -f /run/lb/Containerfile /run/lb/ctx 2>&1", leak)
	}
	e.Step("control-proxy-env-seen-without-setting", func() error {
		if err := v.WriteFile(bg, proxyConf, engineConf(p.URL(gw).Reveal(), false)); err != nil {
			return err
		}
		return probe("control", true)
	})
	e.Step("no-proxy-env-in-containers", func() error {
		if err := conf(p.URL(gw).Reveal()); err != nil {
			return err
		}
		return probe("http_proxy=false", false)
	})
	e.Step("push-inside-glob", func() error {
		ref := "push.example.com/team/pushed:v1"
		before := len(up.Writes())
		if err := x.vmOK(e, v, "mkdir -p /tmp/root && head -c 4096 /dev/urandom > /tmp/root/data && tar -C /tmp/root -c . | podman import - "+ref+" && podman push --digestfile /tmp/digest "+ref+" && cat /tmp/digest"); err != nil {
			return err
		}
		r, err := v.Exec(bg, "cat /tmp/digest", time.Minute)
		if err != nil {
			return err
		}
		got := strings.TrimSpace(r.Stdout)
		upd, err := remoteDigest(up.Host()+"/team/pushed:v1", "ci", pass)
		if err != nil {
			return err
		}
		x.logf(e, "pushed %s: podman %s, upstream %s, upstream writes %d -> %d", ref, got, upd, before, len(up.Writes()))
		if got != upd || len(up.Writes()) == before {
			return fmt.Errorf("podman digest %q, upstream %s", got, upd)
		}
		return nil
	})
	e.Step("push-outside-glob-refused", func() error {
		ref := "push.example.com/other/app:v1"
		before := len(up.Writes())
		if err := x.vmOK(e, v, "mkdir -p /tmp/root && head -c 4096 /dev/urandom > /tmp/root/data && tar -C /tmp/root -c . | podman import - "+ref); err != nil {
			return err
		}
		out, err := x.vmFails(e, v, "podman push "+ref)
		if err != nil {
			return err
		}
		if !strings.Contains(out, "matches no push glob") {
			return fmt.Errorf("the client error does not say why: %s", trunc(out, 300))
		}
		if n := len(up.Writes()); n != before {
			return fmt.Errorf("upstream writes %d -> %d", before, n)
		}
		return nil
	})
	e.Step("proxy-without-token-fails", func() error {
		if err := conf(fmt.Sprintf("http://%s:%d", gw, p.Port())); err != nil {
			return err
		}
		out, err := x.vmFails(e, v, "podman rmi -f push.example.com/team/app:v1 >/dev/null; podman pull push.example.com/team/app:v1")
		if err != nil {
			return err
		}
		if !strings.Contains(out, "Proxy Authentication Required") && !strings.Contains(out, "407") {
			return fmt.Errorf("the client error does not show a 407: %s", trunc(out, 300))
		}
		// Control: the same pull with the token again.
		if err := conf(p.URL(gw).Reveal()); err != nil {
			return err
		}
		return x.vmOK(e, v, "podman pull push.example.com/team/app:v1")
	})
	e.Step("no-credential-in-vm", func() error {
		if err := x.vmOK(e, v, "! test -e /run/containers/0/auth.json && ! test -e /root/.config/containers/auth.json && ! test -e /root/.docker/config.json"); err != nil {
			return err
		}
		return x.vmLeaks(e, v, []string{pass, basic("ci", pass)})
	})
}
