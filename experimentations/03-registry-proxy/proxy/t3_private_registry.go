package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"golang.org/x/crypto/bcrypt"

	"la-boiste/experimentations/registryproxy/internal/proxy"
	"la-boiste/experimentations/registryproxy/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// PrivateRegistry is experimentation T3: a configured private registry.
type PrivateRegistry struct{ base }

var _ = experiment.Register(&PrivateRegistry{base{Info: experiment.Info{
	ID: "T3", Name: "private-registry", Domain: "pull", DependsOn: []string{"T1"},
	Description: "A local private registry (CNCF distribution registry:3 with htpasswd, in another VM, published on host loopback) is configured as registry.example.com: `docker pull registry.example.com/team/app` works in the VM with no registry credential and no docker login, with the upstream digest; the VM has no direct route to the registry.",
}}})

// registryImage is CNCF distribution.
const registryImage = "docker.io/library/registry:3"

// startRegistry starts a registry VM that accepts user and pass only, and
// returns its port on the host loopback.
func (b *base) startRegistry(e *experiment.E, vmName, user, pass string) (int, error) {
	port, err := freePort()
	if err != nil {
		return 0, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	if err := vm.Ready(bg); err != nil {
		return 0, err
	}
	v, err := vm.Create(bg, e, vm.Options{Name: vmName, Image: registryImage, MemoryMiB: 512, Publish: 5000, PublishHost: port})
	if err != nil {
		return 0, err
	}
	b.onCleanup(func() {
		if err := v.Delete(bg); err != nil {
			e.Warn("cleanup: %v", err)
		}
	})
	if err := v.WriteFile(bg, "/tmp/htpasswd", []byte(user+":"+string(hash)+"\n")); err != nil {
		return 0, err
	}
	// The image command is not run at VM start.
	if err := b.vmOK(e, v, "(REGISTRY_AUTH=htpasswd REGISTRY_AUTH_HTPASSWD_REALM=lb REGISTRY_AUTH_HTPASSWD_PATH=/tmp/htpasswd nohup registry serve /etc/distribution/config.yml >/tmp/registry.log 2>&1 </dev/null &)"); err != nil {
		return 0, err
	}
	for start := time.Now(); ; time.Sleep(200 * time.Millisecond) {
		res, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/v2/", port))
		if err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusUnauthorized {
				return port, nil
			}
			err = fmt.Errorf("HTTP %d, want 401", res.StatusCode)
		}
		if time.Since(start) > 30*time.Second {
			r, _ := v.Exec(bg, "tail -n 5 /tmp/registry.log", 10*time.Second)
			return 0, fmt.Errorf("the registry does not answer: %w: %s", err, trunc(r.Out(), 300))
		}
	}
}

// seedFromHub copies the linux/arm64 alpine image of Docker Hub to dst (a
// local registry) with the credential, and returns its digest there.
func seedFromHub(dst string, cred remote.Option) (string, error) {
	src, err := name.ParseReference(hubRef)
	if err != nil {
		return "", err
	}
	idx, err := remote.Index(src)
	if err != nil {
		return "", err
	}
	d, err := name.ParseReference(dst, name.Insecure)
	if err != nil {
		return "", err
	}
	if err := remote.WriteIndex(d, idx, cred); err != nil {
		return "", err
	}
	return remoteDigestOpt(d, cred)
}

func remoteDigestOpt(r name.Reference, opts ...remote.Option) (string, error) {
	desc, err := remote.Head(r, opts...)
	if err != nil {
		return "", err
	}
	return desc.Digest.String(), nil
}

// Run seeds the private registry, then pulls from it in a VM through the proxy.
func (x *PrivateRegistry) Run(e *experiment.E) {
	user, pass := "ci", "lbreg-"+randHex(16)
	cred := remote.WithAuth(&authn.Basic{Username: user, Password: pass})
	x.secrets(e, pass, basic(user, pass))
	var regPort int
	if e.Step("start-private-registry", func() (err error) { regPort, err = x.startRegistry(e, "lb-r-t3reg", user, pass); return }) != nil {
		return
	}
	reg := fmt.Sprintf("127.0.0.1:%d", regPort)
	var want string
	if e.Step("seed-team-app", func() (err error) {
		want, err = seedFromHub(reg+"/team/app:v1", cred)
		x.logf(e, "digest in the private registry: %s", want)
		return
	}) != nil {
		return
	}
	// Positive control of the credential: the step above wrote with it.
	e.Step("registry-is-private", func() error {
		_, err := remoteDigest(reg+"/team/app:v1", "", "")
		if err == nil || !strings.Contains(err.Error(), "401") {
			return fmt.Errorf("anonymous read: %v, want HTTP 401", err)
		}
		return nil
	})

	x.setEnv("LB_T3_PASSWORD", pass)
	var p *proxy.Proxy
	if e.Step("start-proxy", func() (err error) {
		p, err = x.startProxy(e, "t3.cue", gabaritSrc("T3_private-registry.cue"), map[string]string{"private": "http://" + reg}, nil)
		return
	}) != nil {
		return
	}
	var v *vm.VM
	var gw string
	if e.Step("start-vm-dockerd", func() (err error) { v, gw, err = x.dockerVM(e, "lb-r-t3", p); return }) != nil {
		return
	}
	e.Step("docker-pull-private", func() error {
		ref := "registry.example.com/team/app:v1"
		if err := x.vmOK(e, v, "docker pull "+ref); err != nil {
			return err
		}
		got, err := x.repoDigest(e, v, ref)
		if err == nil && got != want {
			err = fmt.Errorf("digest in the VM %s, private registry %s", got, want)
		}
		return err
	})
	e.Step("no-registry-credential-in-vm", func() error {
		// The needle goes in a file: the logged command does not hold it.
		if err := x.vmOK(e, v, "mkdir -p /dev/shm"); err != nil {
			return err
		}
		if err := v.WriteFile(bg, "/dev/shm/n", []byte(pass+"\n")); err != nil {
			return err
		}
		r, err := x.sh(e, v, "ls /root/.docker/config.json 2>&1; grep -rlF -f /dev/shm/n /etc /root /run /var/log /tmp 2>/dev/null | head; echo end", time.Minute)
		if err != nil {
			return err
		}
		if !strings.Contains(r.Stdout, "No such file") || strings.TrimSpace(r.Stdout[strings.Index(r.Stdout, "\n")+1:]) != "end" {
			return fmt.Errorf("docker config or password in the VM: %q", trunc(r.Out(), 300))
		}
		return nil
	})
	e.Step("no-direct-route-to-registry", func() error {
		// Control: the proxy port answers from the same VM.
		if err := x.vmOK(e, v, fmt.Sprintf("nc -z -w 5 %s %d", gw, p.Port())); err != nil {
			return fmt.Errorf("control: the proxy port is not reachable: %w", err)
		}
		_, err := x.vmFails(e, v, fmt.Sprintf("nc -z -w 5 %s %d", gw, regPort))
		return err
	})
}
