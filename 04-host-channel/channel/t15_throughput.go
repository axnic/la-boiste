package main

import (
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"la-boiste/experimentations/hostchannel/internal/proxy"
	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// Throughput is T15: a large pull over vsock and over the gateway rule of 03.
type Throughput struct{ base }

var _ = experiment.Register(&Throughput{base{Info: experiment.Info{
	ID: "T15", Name: "throughput", Domain: "performance",
	Description: "Measure. python:3.13-slim is pulled three times over vsock (daemon, guest relay) and three times over the gateway rule of experiment 03 (same proxy code, TCP to the host gateway). The image is removed between pulls. Record each time and the medians.",
}}})

const bigRef = "python:3.13-slim"

func (x *Throughput) Run(e *experiment.E) {
	var vv, vg *vm.VM
	var blobs atomic.Int64
	if e.Step("start-vsock-path", func() (err error) {
		_, vv, err = x.upRegistry(e, "t15")
		return err
	}) != nil {
		return
	}
	if e.Step("start-gateway-path", func() (err error) {
		p, err := proxy.Start(proxy.Config{Logf: func(f string, a ...any) {
			if strings.Contains(fmt.Sprintf(f, a...), "/blobs/") {
				blobs.Add(1)
			}
		}})
		if err != nil {
			return err
		}
		x.onCleanup(p.Close)
		vg, err = x.gatewayDockerVM(e, vm.Prefix+"t15-gw", p)
		return err
	}) != nil {
		return
	}
	pulls := func(v *vm.VM, path string) ([]float64, error) {
		var ms []float64
		for i := 0; i < 3; i++ {
			if _, err := x.vmOK(e, v, "docker rmi -f "+bigRef+" >/dev/null 2>&1; docker image prune -af >/dev/null 2>&1; true"); err != nil {
				return nil, err
			}
			start := time.Now()
			if _, err := x.vmOK(e, v, "docker pull -q "+bigRef); err != nil {
				return nil, err
			}
			d := float64(time.Since(start).Milliseconds())
			ms = append(ms, d)
			e.Measure(fmt.Sprintf("pull-%s-%d", path, i+1), d, "ms")
		}
		return ms, nil
	}
	var mv, mg []float64
	e.Step("pull-over-vsock", func() (err error) { mv, err = pulls(vv, "vsock"); return })
	e.Step("pull-over-gateway", func() (err error) {
		before := blobs.Load()
		mg, err = pulls(vg, "gateway")
		e.Log("gateway proxy: %d blob requests for 3 pulls (the image is fetched each time)", blobs.Load()-before)
		return
	})
	e.Step("compare", func() error {
		if len(mv) != 3 || len(mg) != 3 {
			return fmt.Errorf("missing measures")
		}
		size, _ := x.vmOK(e, vv, "docker image inspect -f '{{.Size}}' "+bigRef)
		e.Measure("median-vsock", median(mv), "ms")
		e.Measure("median-gateway", median(mg), "ms")
		e.Log("image %s size (bytes, as docker reports) %s; median vsock %.0f ms, gateway %.0f ms", bigRef, size, median(mv), median(mg))
		return nil
	})
}

func median(v []float64) float64 {
	s := slices.Clone(v)
	slices.Sort(s)
	return s[len(s)/2]
}

// gatewayDockerVM is the path of experiment 03: dockerd reaches the proxy by
// TCP to the host gateway (one network rule), with the proxy token.
func (b *base) gatewayDockerVM(e *experiment.E, name string, p *proxy.Proxy) (*vm.VM, error) {
	if err := vm.Ready(bg); err != nil {
		return nil, err
	}
	vm.Remove(bg, name) //nolint:errcheck // left by a crashed run
	v, err := vm.Create(bg, e, vm.Options{Name: name, Image: vm.DockerImage, MemoryMiB: 2048, HostPorts: []int{p.Port()}})
	if err != nil {
		return nil, err
	}
	b.onCleanup(func() { v.Delete(bg) }) //nolint:errcheck // cleanup
	gw, err := v.Gateway(bg)
	if err != nil {
		return v, err
	}
	if err := b.dockerWithProxy(e, v, p.CAPEM(), p.URL(gw).Reveal()); err != nil {
		return v, err
	}
	return v, nil
}

// dockerWithProxy trusts the CA, writes daemon.json (when proxyURL is set) and
// starts dockerd. The URL can hold a token: it is written, never logged.
func (b *base) dockerWithProxy(e *experiment.E, v *vm.VM, ca []byte, proxyURL string) error {
	if _, err := b.vmOK(e, v, "mkdir -p /etc/docker /usr/local/share/ca-certificates"); err != nil {
		return err
	}
	if err := v.WriteFile(bg, "/usr/local/share/ca-certificates/la-boiste.crt", ca); err != nil {
		return err
	}
	if proxyURL != "" {
		if err := v.WriteFile(bg, "/etc/docker/daemon.json", []byte(fmt.Sprintf(`{"proxies": {"http-proxy": %q, "https-proxy": %q}}`, proxyURL, proxyURL))); err != nil {
			return err
		}
	}
	for _, s := range []string{
		"chmod 600 /etc/docker/daemon.json 2>/dev/null; cat /usr/local/share/ca-certificates/la-boiste.crt >> /etc/ssl/certs/ca-certificates.crt",
		"mkdir -p /sys/fs/cgroup; mountpoint -q /sys/fs/cgroup || mount -t cgroup2 none /sys/fs/cgroup",
		"mkdir -p /var/lib/docker && { mountpoint -q /var/lib/docker || mount -t tmpfs -o size=1g tmpfs /var/lib/docker; }",
		"(dockerd > /var/log/dockerd.log 2>&1 &)",
	} {
		if _, err := b.vmOK(e, v, s); err != nil {
			return err
		}
	}
	_, err := waitUntil(90*time.Second, time.Second, func() error {
		r, err := v.Exec(bg, "docker info >/dev/null 2>&1", 20*time.Second)
		if err == nil && r.Code != 0 {
			err = fmt.Errorf("dockerd not up")
		}
		return err
	})
	return err
}
