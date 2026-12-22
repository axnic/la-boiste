package main

import (
	"fmt"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// NoDirectEgress is T9: the proxy is the only way out.
type NoDirectEgress struct{ base }

var _ = experiment.Register(&NoDirectEgress{base{Info: experiment.Info{
	ID: "T9", Name: "no-direct-egress", Domain: "network",
	Description: "Docker sandbox: a direct TCP connection (bash /dev/tcp) to the Docker Hub registry port 443 and to a public IP fails, the same through the proxy works (control), and a bridge container cannot reach the public IP either. Podman sandbox: with the drop-in moved away, podman pull fails; with it back, the pull works (control). Root podman sandbox: direct TCP (name and IP) fails, the agent pull through the root service works (control).",
}}})

func (x *NoDirectEgress) Run(e *experiment.E) {
	e.Step("docker-direct-tcp-fails", func() error {
		env, err := envFor(e, "docker")
		if err != nil {
			return err
		}
		if err := directFails(e, env); err != nil {
			return err
		}
		// Control: the daemon reaches it through the proxy.
		if err := root(e, env, "docker pull busybox:1.37"); err != nil {
			return err
		}
		// A container on the bridge (NAT of the VM): no direct TCP to a
		// public IP either. BusyBox nc; exit 125 (docker), 126 or 127 is an error.
		r, err := sh(e, env, "docker run --rm busybox:1.37 nc -w 5 "+publicIP+" 443 </dev/null", 2*time.Minute)
		if err != nil {
			return err
		}
		if r.Code == 125 { // docker run itself failed: not a probe result
			return fmt.Errorf("docker run failed: %s", trunc(r.Out(), 200))
		}
		return failedForRealReason(r.Code, r.Out(), "container TCP to "+publicIP)
	})
	e.Step("podman-root-direct-tcp-fails", func() error {
		env, err := envFor(e, "podman-root")
		if err != nil {
			return err
		}
		if err := directFails(e, env); err != nil {
			return err
		}
		// Control: the root service reaches it through the proxy.
		return agentOK(e, env, "podman pull docker.io/library/busybox:1.37")
	})
	e.Step("podman-pull-without-proxy-fails", func() error {
		env, err := envFor(e, "podman")
		if err != nil {
			return err
		}
		if _, err := agentFails(e, env, "mv "+podmanConf+" /tmp/lb-off.conf && timeout 60 podman pull docker.io/library/busybox:1.37; rc=$?; mv /tmp/lb-off.conf "+podmanConf+"; exit $rc"); err != nil {
			return err
		}
		return agentOK(e, env, "podman pull docker.io/library/busybox:1.37")
	})
}

// publicIP is a public address with no DNS step: the probe shows that the
// network policy, not only the DNS, stops a direct connection.
const publicIP = "1.1.1.1"

// directFails: a direct TCP connection to the Docker Hub registry (by name)
// and to a public IP must fail. bash (/dev/tcp) is in every image (base
// packages); exit 126 or 127 (no tool) is an error, not a pass.
func directFails(e *experiment.E, env *engineEnv) error {
	for _, target := range []string{"registry-1.docker.io", publicIP} {
		r, err := sh(e, env, "timeout 15 bash -c 'exec 3<>/dev/tcp/"+target+"/443'", time.Minute)
		if err != nil {
			return err
		}
		if err := failedForRealReason(r.Code, r.Out(), "direct TCP to "+target); err != nil {
			return err
		}
	}
	return nil
}

// failedForRealReason: the probe must fail, and not because a tool is missing.
func failedForRealReason(code int, out, what string) error {
	switch code {
	case 0:
		return fmt.Errorf("%s worked", what)
	case 126, 127:
		return fmt.Errorf("probe tool missing: exit %d: %s", code, trunc(out, 200))
	}
	return nil
}
