package main

import (
	"fmt"
	"net/http"
	"strings"

	"la-boiste/experimentations/registryproxy/internal/fakeup"
	"la-boiste/experimentations/registryproxy/internal/proxy"
	"la-boiste/experimentations/registryproxy/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// Push is experimentation T4: push globs.
type Push struct{ base }

var _ = experiment.Register(&Push{base{Info: experiment.Info{
	ID: "T4", Name: "push", Domain: "push", DependsOn: []string{"T1"},
	Description: "docker push in the VM, without credential: allowed for a repository that matches a glob (team/*, exact x/sticky, *); refused outside the globs, for a registry without glob, for an unconfigured registry, and DELETE is refused; each refusal makes zero upstream write, with a positive control.",
}}})

// rewrite sends every request to one fake registry: the anonymous registries
// of a test (the template has no url for them).
type rewrite struct{ host string }

func (r rewrite) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme, req.URL.Host, req.Host = "http", r.host, ""
	return http.DefaultTransport.RoundTrip(req)
}

// Run pushes from the VM to fake registries, which count their writes.
func (x *Push) Run(e *experiment.E) {
	pass := "lbpush-" + randHex(12)
	x.secrets(e, pass, basic("ci", pass))
	ups := map[string]*fakeup.Upstream{}
	for _, n := range []string{"push", "all", "ro"} {
		ups[n] = x.fakeUpstream("ci", pass)
	}
	anon := x.fakeUpstream("", "")
	writes := func(n string) int {
		if n == "anon" {
			return len(anon.Writes())
		}
		return len(ups[n].Writes())
	}
	if e.Step("seed-upstreams", func() error {
		if _, err := ups["ro"].Push("team/app", "v1"); err != nil {
			return err
		}
		_, err := anon.Push("team/app", "v1")
		return err
	}) != nil {
		return
	}
	x.setEnv("LB_T4_PASSWORD", pass)
	var p *proxy.Proxy
	if e.Step("start-proxy", func() (err error) {
		urls := map[string]string{}
		for n, u := range ups {
			urls[n] = u.URL()
		}
		p, err = x.startProxy(e, "t4.cue", gabaritSrc("T4_push.cue"), urls, func(c *proxy.Config) { c.Anonymous = rewrite{anon.Host()} })
		return
	}) != nil {
		return
	}
	var v *vm.VM
	var gw string
	if e.Step("start-vm-dockerd", func() (err error) { v, gw, err = x.dockerVM(e, "lb-r-t4", p); return }) != nil {
		return
	}
	if e.Step("local-image", func() error { return x.localImage(e, v) }) != nil {
		return
	}

	// pushOK pushes lb/local:1 as ref (registry name, upstream, repository).
	pushOK := func(reg, up, repo string) error {
		ref := reg + "/" + repo + ":v1"
		before := writes(up)
		if err := x.vmOK(e, v, "docker tag lb/local:1 "+ref+" && docker push "+ref); err != nil {
			return err
		}
		got, err := x.repoDigest(e, v, ref)
		if err != nil {
			return err
		}
		upd, err := remoteDigest(ups[up].Host()+"/"+repo+":v1", "ci", pass)
		if err != nil {
			return err
		}
		x.logf(e, "pushed %s: digest %s, upstream %s, upstream writes %d -> %d", ref, got, upd, before, writes(up))
		if got != upd || writes(up) == before {
			return fmt.Errorf("upstream digest %s, VM %s, writes %d -> %d", upd, got, before, writes(up))
		}
		return nil
	}
	// pushRefused pushes, which must fail with reason, and with no write upstream.
	pushRefused := func(reg, up, repo, reason string) error {
		ref := reg + "/" + repo + ":v2"
		before := writes(up)
		// A new layer: the client must upload it, so the refusal covers the blob upload too.
		if err := x.vmOK(e, v, "head -c 4096 /dev/urandom > /tmp/root/data && tar -C /tmp/root -c . | docker import - "+ref); err != nil {
			return err
		}
		out, err := x.vmFails(e, v, "docker push "+ref)
		if err != nil {
			return err
		}
		if !strings.Contains(out, reason) {
			return fmt.Errorf("the client error does not say %q: %s", reason, trunc(out, 300))
		}
		if writes(up) != before {
			return fmt.Errorf("upstream writes %d -> %d", before, writes(up))
		}
		return nil
	}

	e.Step("push-glob-allowed", func() error { return pushOK("push.example.com", "push", "team/app") })
	e.Step("push-glob-crosses-slash", func() error { return pushOK("push.example.com", "push", "team/a/b") })
	e.Step("push-exact-allowed", func() error { return pushOK("push.example.com", "push", "x/sticky") })
	e.Step("push-star-allowed", func() error { return pushOK("all.example.com", "all", "any/where/app") })
	e.Step("push-outside-glob-refused", func() error {
		return pushRefused("push.example.com", "push", "other/app", "matches no push glob")
	})
	e.Step("push-exact-neighbours-refused", func() error {
		if err := pushRefused("push.example.com", "push", "x/sticky2", "matches no push glob"); err != nil {
			return err
		}
		return pushRefused("push.example.com", "push", "x/sticky/sub", "matches no push glob")
	})
	e.Step("push-no-glob-refused", func() error {
		if err := pushRefused("ro.example.com", "ro", "team/app", "matches no push glob"); err != nil {
			return err
		}
		return x.vmOK(e, v, "docker pull ro.example.com/team/app:v1") // control: pull works
	})
	e.Step("push-unconfigured-refused", func() error {
		if err := pushRefused("unconfigured.example.com", "anon", "team/app", "not configured"); err != nil {
			return err
		}
		return x.vmOK(e, v, "docker pull unconfigured.example.com/team/app:v1") // control: anonymous pull works
	})
	e.Step("delete-refused", func() error {
		d, err := remoteDigest(ups["push"].Host()+"/team/app:v1", "ci", pass)
		if err != nil {
			return err
		}
		path := "/v2/team/app/manifests/" + d
		// Control: the same path is served to a GET.
		if got, err := x.tlsGet(e, v, gw, p, "GET", "push.example.com", path); err != nil || !strings.Contains(got, " 200 ") {
			return fmt.Errorf("control GET: %q %v", got, err)
		}
		before := writes("push")
		for _, pth := range []string{path, "/v2/team/app/blobs/" + d} {
			got, err := x.tlsGet(e, v, gw, p, "DELETE", "push.example.com", pth)
			if err != nil || !strings.Contains(got, " 403 ") {
				return fmt.Errorf("DELETE %s: %q %v", pth, got, err)
			}
		}
		if writes("push") != before {
			return fmt.Errorf("upstream writes %d -> %d", before, writes("push"))
		}
		if _, err := remoteDigest(ups["push"].Host()+"/team/app:v1", "ci", pass); err != nil {
			return fmt.Errorf("the manifest is gone: %w", err)
		}
		return nil
	})
}
