package main

import (
	"fmt"
	"strings"
	"time"

	"la-boiste/experimentations/hostchannel/internal/fakeup"
	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// RegistryOverVsock is T4: pull and push through the vsock route.
type RegistryOverVsock struct{ base }

var _ = experiment.Register(&RegistryOverVsock{base{Info: experiment.Info{
	ID: "T4", Name: "registry-over-vsock", Domain: "registry",
	Description: "dockerd of the VM uses the proxy on 127.0.0.1:5000 (guest relay to vsock). Pull from Docker Hub and from a configured private registry (fake, basic auth); push inside the globs works, push outside is refused with no upstream write; no registry credential in the VM; no direct route to the registry.",
}}})

func (x *RegistryOverVsock) Run(e *experiment.E) {
	pass := "lbpw-" + randHex(12)
	up := fakeup.New(privateUser, pass)
	x.onCleanup(up.Close)
	x.setEnv(privatePWEnv, pass)
	var v *vm.VM
	var seeded string
	if e.Step("start-daemon-and-vm", func() (err error) {
		if h, err := up.Push("team/app", "v1"); err != nil {
			return err
		} else {
			seeded = h.String()
		}
		h, err := x.newHost(e, "t4", Config{Registry: &RegConf{Port: portRegistry, Registries: []RegEntry{{
			Host: privateHost, URL: up.URL(), Username: privateUser, PasswordEnv: privatePWEnv, Push: []string{"team/*"}}}}})
		if err != nil {
			return err
		}
		v, err = h.up(e)
		return err
	}) != nil {
		return
	}
	e.Step("docker-pull-alpine", func() error {
		if _, err := x.vmOK(e, v, "docker pull -q "+hubRef); err != nil {
			return err
		}
		got, err := x.repoDigest(e, v, hubRef)
		if err != nil {
			return err
		}
		want, err := remoteDigest("index.docker.io/library/"+hubRef, "", "")
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("digest %s, Docker Hub has %s", got, want)
		}
		return nil
	})
	e.Step("docker-pull-private", func() error {
		ref := privateHost + "/team/app:v1"
		if _, err := x.vmOK(e, v, "docker pull -q "+ref); err != nil {
			return err
		}
		got, err := x.repoDigest(e, v, ref)
		if err != nil {
			return err
		}
		if got != seeded {
			return fmt.Errorf("digest %s, upstream has %s", got, seeded)
		}
		return nil
	})
	e.Step("push-inside-glob", func() error {
		ref := privateHost + "/team/new:v1"
		before := len(up.Writes())
		if err := x.localImage(e, v, ref); err != nil {
			return err
		}
		if _, err := x.vmOK(e, v, "docker push -q "+ref); err != nil {
			return err
		}
		got, err := x.repoDigest(e, v, ref)
		if err != nil {
			return err
		}
		want, err := remoteDigest(up.Host()+"/team/new:v1", privateUser, pass)
		if err != nil {
			return err
		}
		e.Log("push inside glob: upstream writes %d -> %d", before, len(up.Writes()))
		if got != want {
			return fmt.Errorf("client digest %s, upstream %s", got, want)
		}
		return nil
	})
	e.Step("push-outside-glob-refused", func() error {
		ref := privateHost + "/other/x:v1"
		before := len(up.Writes())
		if _, err := x.vmOK(e, v, "docker tag lb/local:1 "+ref); err != nil {
			return err
		}
		out, err := x.vmFails(e, v, "docker push "+ref)
		if err != nil {
			return err
		}
		if n := len(up.Writes()); n != before {
			return fmt.Errorf("upstream got %d writes", n-before)
		}
		e.Log("refused: %s", trunc(out, 200))
		return nil
	})
	e.Step("no-credential-in-vm", func() error {
		return x.scanVM(e, v, "registry password", pass, basicB64(privateUser, pass))
	})
	e.Step("no-route-to-registry", func() error {
		gw, err := v.Gateway(bg)
		if err != nil {
			return err
		}
		r, _ := v.Exec(bg, fmt.Sprintf("%s dial %s %d", guestBin, gw, up.Port()), 30*time.Second)
		res := strings.TrimSpace(r.Stdout)
		e.Log("dial upstream %s:%d -> %s", gw, up.Port(), res)
		if reached(res) {
			return fmt.Errorf("the VM reaches the upstream port directly")
		}
		return nil
	})
}
