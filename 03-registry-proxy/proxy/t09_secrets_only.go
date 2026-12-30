package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	ms "github.com/superradcompany/microsandbox/sdk/go"

	"la-boiste/experimentations/registryproxy/internal/fakeup"
	"la-boiste/experimentations/registryproxy/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// SecretsOnly is experimentation T9: microsandbox secrets without a proxy.
type SecretsOnly struct{ base }

var _ = experiment.Register(&SecretsOnly{base{Info: experiment.Info{
	ID: "T9", Name: "secrets-only", Domain: "secrets",
	Description: "microsandbox secrets without proxy, local plain HTTP registries (PASS = observation confirmed): the VM logs in with a placeholder, the network layer puts the real credential in the Basic header, the VM never holds it; with a Bearer registry the issued token lands in the VM, which asks for the push scope and pushes: secrets alone cannot enforce a push rule.",
}}})

// secretHost is the name of the host in a microsandbox VM.
const secretHost = "host.microsandbox.internal"

// Run gives the VM a secret and a direct route to two fake registries.
func (x *SecretsOnly) Run(e *experiment.E) {
	pass := "lbsec-" + randHex(12)
	cred := basic("ci", pass)
	x.secrets(e, pass, cred)
	var basicUp, bearerUp *fakeup.Upstream
	if e.Step("seed-upstreams", func() error {
		basicUp = x.fakeUpstream("ci", pass)
		bearerUp = fakeup.NewBearer("ci", pass)
		x.onCleanup(bearerUp.Close)
		if _, err := basicUp.Push("team/app", "v1"); err != nil {
			return err
		}
		_, err := bearerUp.Push("team/app", "v1")
		return err
	}) != nil {
		return
	}
	basicReg, bearerReg := fmt.Sprintf("%s:%d", secretHost, basicUp.Port()), fmt.Sprintf("%s:%d", secretHost, bearerUp.Port())

	var v *vm.VM
	if e.Step("start-vm-with-secret-and-dockerd", func() (err error) {
		if err = vm.Ready(bg); err != nil {
			return err
		}
		noTLS := false // the registries of this test are plain HTTP
		v, err = vm.Create(bg, e, vm.Options{Name: "lb-r-t9", Image: vm.DockerImage, MemoryMiB: 2048,
			HostPorts: []int{basicUp.Port(), bearerUp.Port()},
			Secrets:   []ms.SecretEntry{ms.Secret.Env("LB_REG_PASSWORD", pass, ms.SecretEnvOptions{Allow: []string{secretHost}, RequireTLSIdentity: &noTLS})}})
		if err != nil {
			return err
		}
		x.onCleanup(func() {
			if err := v.Delete(bg); err != nil {
				e.Warn("cleanup: %v", err)
			}
		})
		if err := x.vmOK(e, v, "mkdir -p /etc/docker /run/lb"); err != nil {
			return err
		}
		if err := v.WriteFile(bg, "/etc/docker/daemon.json", []byte(fmt.Sprintf(`{"insecure-registries": [%q, %q]}`, basicReg, bearerReg))); err != nil {
			return err
		}
		return x.startDockerd(e, v)
	}) != nil {
		return
	}

	if e.Step("vm-logs-in-with-placeholder", func() error {
		if err := x.vmOK(e, v, `echo "placeholder: $LB_REG_PASSWORD"`); err != nil {
			return err
		}
		for _, reg := range []string{basicReg, bearerReg} {
			if err := x.vmOK(e, v, `echo "$LB_REG_PASSWORD" | docker login -u ci --password-stdin `+reg); err != nil {
				return err
			}
		}
		return nil
	}) != nil {
		return
	}
	e.Step("server-receives-real-credential", func() error {
		if err := x.vmOK(e, v, "docker pull "+basicReg+"/team/app:v1"); err != nil {
			return err
		}
		auth, _, _ := basicUp.Stats()
		x.logf(e, "%d Authorization headers received by the Basic registry", len(auth))
		if !slices.Contains(auth, "Basic "+cred) {
			return errors.New("the registry never received the real credential")
		}
		return nil
	})
	e.Step("bearer-token-lands-in-vm", func() error {
		// The VM asks the token itself, for the scope that it chooses.
		if err := x.vmOK(e, v, fmt.Sprintf(`wget -q -O /run/lb/tok.json --header "Authorization: Basic $(printf 'ci:%%s' "$LB_REG_PASSWORD" | base64 | tr -d '\n')" 'http://%s/token?scope=repository:team/app:pull,push' && sed -e 's/.*"token":"//' -e 's/".*//' /run/lb/tok.json > /run/lb/tok`, bearerReg)); err != nil {
			return err
		}
		r, err := v.Exec(bg, "cat /run/lb/tok", time.Minute) // not logged: the token
		if err != nil {
			return err
		}
		issued, scopes := bearerUp.Tokens()
		if !slices.Contains(issued, strings.TrimSpace(r.Stdout)) {
			return errors.New("the VM does not hold a token that the registry issued")
		}
		x.logf(e, "the VM holds an issued token; scopes asked to the token server: %v", slices.Compact(slices.Sorted(slices.Values(scopes))))
		return nil
	})
	e.Step("vm-token-has-push-scope", func() error {
		before := len(bearerUp.Writes())
		r, err := x.sh(e, v, fmt.Sprintf(`wget -S -O /dev/null --post-data='' --header "Authorization: Bearer $(cat /run/lb/tok)" http://%s/v2/team/app/blobs/uploads/ 2>&1 | grep HTTP/`, bearerReg), time.Minute)
		if err != nil {
			return err
		}
		if !strings.Contains(r.Stdout, " 202 ") || len(bearerUp.Writes()) == before {
			return fmt.Errorf("the upload was not accepted: %q", trunc(r.Out(), 300))
		}
		return nil
	})
	e.Step("docker-push-succeeds", func() error {
		ref := bearerReg + "/team/pushed:v1"
		if err := x.localImage(e, v, ref); err != nil {
			return err
		}
		if err := x.vmOK(e, v, "docker push "+ref); err != nil {
			return err
		}
		got, err := x.repoDigest(e, v, ref)
		if err != nil {
			return err
		}
		upd, err := remoteDigest(bearerUp.Host()+"/team/pushed:v1", "ci", pass)
		if err == nil && got != upd {
			err = fmt.Errorf("registry digest %s, pushed %s", upd, got)
		}
		return err
	})
	e.Step("vm-never-holds-the-credential", func() error { return x.vmLeaks(e, v, []string{pass, cred}) })
}
