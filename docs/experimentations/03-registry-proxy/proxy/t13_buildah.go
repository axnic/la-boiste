package main

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strings"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/remote"

	"la-boiste/experimentations/registryproxy/internal/proxy"
	"la-boiste/experimentations/registryproxy/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// Buildah is experimentation T13: the buildah CLI as the client of the VM.
type Buildah struct{ base }

var _ = experiment.Register(&Buildah{base{Info: experiment.Info{
	ID: "T13", Name: "buildah", Domain: "clients", DependsOn: []string{"T1"},
	Description: "buildah (quay.io/buildah/stable, vfs storage, chroot isolation, tmpfs on /var/tmp) in a VM whose only egress is the proxy, with the proxy URL and token in containers.conf [engine] env and the CA in the system trust: anonymous pull of alpine from Docker Hub (same digest), build FROM a private image of a configured registry with a RUN step; with [containers] http_proxy = false no proxy variable nor token in `buildah build` RUN and `buildah run` (positive control without it), wget and apk from RUN recorded both ways, the proxy token is not in the config, history or layers of the pushed image, a push inside the glob arrives upstream with the same digest, a push outside is refused with zero upstream write, the proxy URL without the token fails (407), no registry credential in the VM.",
}}})

const buildahImage = "quay.io/buildah/stable"

// Run uses a fake configured registry, and Docker Hub for alpine.
func (x *Buildah) Run(e *experiment.E) {
	pass := "lbbah-" + randHex(12)
	x.secrets(e, pass, basic("ci", pass))
	up := x.fakeUpstream("ci", pass)
	auth := remote.WithAuth(&authn.Basic{Username: "ci", Password: pass})
	upRef := func(repo string) (name.Reference, error) {
		return name.ParseReference(up.Host()+"/"+repo+":v1", name.Insecure)
	}
	const (
		base    = "push.example.com/team/base:v1"
		built   = "push.example.com/team/built:v1"
		buildah = "buildah --storage-driver vfs "
	)
	var hubWant, baseWant string
	// The private base image needs a shell for RUN: it is alpine, copied from the
	// host into the fake registry.
	if e.Step("seed-private-base-and-hub-digest", func() error {
		hub, err := name.ParseReference(hubRef)
		if err != nil {
			return err
		}
		hd, err := remote.Head(hub)
		if err != nil {
			return err
		}
		hubWant = hd.Digest.String()
		img, err := remote.Image(hub, remote.WithPlatform(v1.Platform{OS: "linux", Architecture: runtime.GOARCH}))
		if err != nil {
			return err
		}
		ref, err := upRef("team/base")
		if err != nil {
			return err
		}
		if err := remote.Write(ref, img, auth); err != nil {
			return err
		}
		d, err := img.Digest()
		baseWant = d.String()
		x.logf(e, "upstream team/base:v1 %s; docker hub %s %s", baseWant, hubRef, hubWant)
		return err
	}) != nil {
		return
	}
	x.setEnv("LB_T13_PASSWORD", pass)
	var p *proxy.Proxy
	if e.Step("start-proxy", func() (err error) {
		p, err = x.startProxy(e, "t13.cue", gabaritSrc("T13_buildah.cue"), map[string]string{"push": up.URL()}, nil)
		return
	}) != nil {
		return
	}
	var v *vm.VM
	var gw string
	// conf gives the proxy URL u to buildah, in containers.conf as for podman
	// (buildah reads [engine] env too). It holds the token: written, never logged.
	conf := func(u string) error {
		return v.WriteFile(bg, proxyConf, engineConf(u, true))
	}
	if e.Step("start-vm-buildah", func() (err error) {
		if err = vm.Ready(bg); err != nil {
			return err
		}
		if v, err = vm.Create(bg, e, vm.Options{Name: "lb-r-t13", Image: buildahImage, MemoryMiB: 2048, HostPorts: []int{p.Port()}}); err != nil {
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
		if err := x.vmOK(e, v, "update-ca-trust && mkdir -p /etc/containers/containers.conf.d /run/lb/ctx && touch "+proxyConf+" && chmod 600 "+proxyConf); err != nil {
			return err
		}
		if err := conf(p.URL(gw).Reveal()); err != nil {
			return err
		}
		// buildah mounts an overlay over the build context, with its upper directory
		// in /var/tmp. The guest root is an overlay, which the kernel refuses there.
		if err := x.vmOK(e, v, "mount -t tmpfs tmpfs /var/tmp"); err != nil {
			return err
		}
		return x.vmOK(e, v, "buildah --version && env | grep -ci proxy || true")
	}) != nil {
		return
	}
	e.Step("pull-alpine-anonymous", func() error {
		ref := "docker.io/library/" + hubRef
		if err := x.vmOK(e, v, buildah+"pull "+ref); err != nil {
			return err
		}
		r, err := x.sh(e, v, buildah+"images --digests --format '{{.Name}}:{{.Tag}} {{.Digest}}'; "+buildah+"inspect --type image --format '{{.FromImageDigest}}' "+ref, time.Minute)
		if err != nil {
			return err
		}
		if r.Code != 0 || !strings.Contains(r.Stdout, hubWant) {
			return fmt.Errorf("digests %s, want %s", trunc(r.Out(), 300), hubWant)
		}
		if !strings.Contains(x.logText(), "ok method=GET host=docker.io path=/v2/library/alpine/manifests/") {
			return errors.New("the proxy log shows no pull of library/alpine")
		}
		return nil
	})
	// The environment of a `buildah build` RUN step and of `buildah run`, no
	// flag, then what RUN gets from hosts that are not registries.
	// ponytail: buildah can lose the output of a very short RUN (chroot
	// isolation, seen here), hence the sleeps.
	probe := func(what string, leak bool) error {
		if err := v.WriteFile(bg, "/run/lb/Envfile", []byte("FROM "+base+"\nRUN env; echo lbdone; sleep 2\n")); err != nil {
			return err
		}
		if err := x.envProbe(e, v, p, what+" buildah build RUN", buildah+"build --no-cache --isolation chroot -f /run/lb/Envfile /run/lb/ctx 2>&1", leak); err != nil {
			return err
		}
		if err := x.envProbe(e, v, p, what+" buildah run", "c=$("+buildah+"from "+base+") && "+buildah+"run --isolation chroot $c sh -c 'env; sleep 2'; s=$?; "+buildah+"rm $c >/dev/null; exit $s", leak); err != nil {
			return err
		}
		if err := v.WriteFile(bg, "/run/lb/Netfile", []byte("FROM "+base+"\n"+
			"RUN wget -T 10 -O /dev/null https://example.com 2>&1; echo wget-exit=$?; sleep 2\n"+
			"RUN apk add --no-cache curl 2>&1; echo apk-exit=$?; sleep 2\n")); err != nil {
			return err
		}
		r, err := v.Exec(bg, buildah+"build --no-cache --isolation chroot -f /run/lb/Netfile /run/lb/ctx 2>&1", 5*time.Minute)
		if err != nil {
			return err
		}
		out := strings.ReplaceAll(r.Out(), p.Token().Reveal(), "[TOKEN]")
		x.logf(e, "%s: wget and apk to non-registry hosts from RUN: %q", what, trunc(out, 2500))
		if r.Code != 0 || !strings.Contains(out, "wget-exit=") || !strings.Contains(out, "apk-exit=") {
			return fmt.Errorf("%s: network probe did not run: exit %d %s", what, r.Code, trunc(out, 600))
		}
		if strings.Contains(out, "wget-exit=0") || strings.Contains(out, "apk-exit=0") {
			return fmt.Errorf("%s: a non-registry host answered RUN", what)
		}
		return nil
	}
	if e.Step("control-proxy-env-seen-without-setting", func() error {
		if err := v.WriteFile(bg, proxyConf, engineConf(p.URL(gw).Reveal(), false)); err != nil {
			return err
		}
		return probe("control", true)
	}) != nil {
		return
	}
	e.Step("no-proxy-env-in-containers", func() error {
		if err := conf(p.URL(gw).Reveal()); err != nil {
			return err
		}
		return probe("http_proxy=false", false)
	})
	marker := "lbmark-" + randHex(8)
	if e.Step("build-from-private-with-run", func() error {
		// A line of the CA certificate, to see if RUN has it.
		ca := strings.Split(string(p.CAPEM()), "\n")[3]
		run := fmt.Sprintf(`{ echo marker=%s; `+
			`echo proxy-env=$([ -n "$https_proxy$HTTPS_PROXY" ] && echo yes || echo no); `+
			`echo ca=$(grep -qF '%s' /etc/ssl/certs/ca-certificates.crt && echo yes || echo no); `+
			`echo direct=$(nc -z -w 3 1.1.1.1 443 && echo open || echo closed); `+
			`echo proxy-port=$(nc -z -w 3 %s %d && echo open || echo closed); } > /probe.txt; cat /probe.txt; sleep 2`, marker, ca, gw, p.Port())
		if err := v.WriteFile(bg, "/run/lb/Dockerfile", []byte("FROM "+base+"\nRUN "+run+"\n")); err != nil {
			return err
		}
		r, err := x.sh(e, v, buildah+"build --no-cache --isolation chroot -f /run/lb/Dockerfile -t "+built+" /run/lb/ctx 2>&1", 5*time.Minute)
		if err != nil {
			return err
		}
		if r.Code != 0 {
			return fmt.Errorf("buildah build: exit %d %s", r.Code, trunc(r.Out(), 800))
		}
		for _, want := range []string{"proxy-env=no", "ca=no", "direct=closed", "proxy-port=open"} {
			if !strings.Contains(r.Stdout, want) {
				return fmt.Errorf("RUN probe: no %q in %s", want, trunc(r.Out(), 800))
			}
		}
		x.logf(e, "RUN probe: proxy-env=no ca=no direct=closed proxy-port=open")
		if !strings.Contains(x.logText(), "path=/v2/team/base/blobs/") {
			return errors.New("the proxy log shows no blob pull of team/base")
		}
		return nil
	}) != nil {
		return
	}
	e.Step("push-inside-glob", func() error {
		before := len(up.Writes())
		if err := x.vmOK(e, v, buildah+"push --digestfile /tmp/digest "+built); err != nil {
			return err
		}
		r, err := v.Exec(bg, "cat /tmp/digest", time.Minute)
		if err != nil {
			return err
		}
		got := strings.TrimSpace(r.Stdout)
		upd, err := remoteDigest(up.Host()+"/team/built:v1", "ci", pass)
		if err != nil {
			return err
		}
		x.logf(e, "pushed %s: buildah %s, upstream %s, upstream writes %d -> %d", built, got, upd, before, len(up.Writes()))
		if got != upd || len(up.Writes()) == before {
			return fmt.Errorf("buildah digest %q, upstream %s", got, upd)
		}
		return nil
	})
	e.Step("no-proxy-token-in-pushed-image", func() error {
		ref, err := upRef("team/built")
		if err != nil {
			return err
		}
		img, err := remote.Image(ref, auth)
		if err != nil {
			return err
		}
		tok := p.Token().Reveal()
		return scanImage(img, marker, []string{tok, basic(proxy.ProxyUser, tok), pass, basic("ci", pass)},
			func(f string, a ...any) { x.logf(e, f, a...) })
	})
	e.Step("push-outside-glob-refused", func() error {
		ref := "push.example.com/other/app:v1"
		before := len(up.Writes())
		if err := x.vmOK(e, v, buildah+"tag "+built+" "+ref); err != nil {
			return err
		}
		out, err := x.vmFails(e, v, buildah+"push "+ref+" 2>&1")
		if err != nil {
			return err
		}
		if !strings.Contains(out, "matches no push glob") {
			return fmt.Errorf("the client error does not say why: %s", trunc(out, 600))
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
		out, err := x.vmFails(e, v, buildah+"rmi -a -f >/dev/null; "+buildah+"pull "+base+" 2>&1")
		if err != nil {
			return err
		}
		if !strings.Contains(out, "Proxy Authentication Required") && !strings.Contains(out, "407") {
			return fmt.Errorf("the client error does not show a 407: %s", trunc(out, 600))
		}
		// Control: the same pull with the token again.
		if err := conf(p.URL(gw).Reveal()); err != nil {
			return err
		}
		return x.vmOK(e, v, buildah+"pull "+base)
	})
	e.Step("no-credential-in-vm", func() error {
		if err := x.vmOK(e, v, "! test -e /run/containers/0/auth.json && ! test -e /root/.config/containers/auth.json && ! test -e /root/.docker/config.json"); err != nil {
			return err
		}
		return x.vmLeaks(e, v, []string{pass, basic("ci", pass)})
	})
}

// scanImage fails if a needle is in the config (environment, history), the
// manifest or an uncompressed layer of img. control must be in a layer: it
// proves that the layers were read.
func scanImage(img v1.Image, control string, needles []string, logf func(string, ...any)) error {
	cfg, err := img.RawConfigFile()
	if err != nil {
		return err
	}
	man, err := img.RawManifest()
	if err != nil {
		return err
	}
	if findNeedle(string(cfg)+string(man), needles) {
		return errors.New("a secret is in the image config, history or manifest")
	}
	layers, err := img.Layers()
	if err != nil {
		return err
	}
	found, files := false, 0
	for i, l := range layers {
		rc, err := l.Uncompressed()
		if err != nil {
			return err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return err
		}
		if findNeedle(string(b), needles) {
			return fmt.Errorf("a secret is in layer %d", i)
		}
		found = found || bytes.Contains(b, []byte(control))
		for tr := tar.NewReader(bytes.NewReader(b)); ; files++ {
			if _, err := tr.Next(); err == io.EOF {
				break
			} else if err != nil {
				return err
			}
		}
	}
	if !found {
		return errors.New("control: the marker that RUN wrote is in no layer")
	}
	logf("pushed image: config+history %d bytes, %d layers, %d files scanned, control found, no proxy token and no registry secret", len(cfg), len(layers), files)
	return nil
}
