package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	experiment "la-boiste/experimentations/sdk"
)

// TokenScope is T10: where the proxy token is, who reads it, and no
// registry credential in the VMs.
type TokenScope struct{ base }

var _ = experiment.Register(&TokenScope{base{Info: experiment.Info{
	ID: "T10", Name: "token-scope", Domain: "secret",
	Description: "Docker: the agent cannot read daemon.json (permission denied), but docker run -v /etc/docker reads it (positive control of the documented limit: the docker group is root). Podman: the drop-in is owned by agent, mode 0600. Root podman: the service config (/etc/la-boiste/podman.conf) is root 0600, the agent cannot read it, but podman run -v /etc/la-boiste reads it (the podman group is root, as docker). In the three VMs no registry credential: a file and environment scan finds a planted control and no credential.",
}}})

// scanVM greps the file systems and the process environments of the VM.
const scanVM = `n=0; for f in $(grep -rlsF -f /dev/shm/needles /etc /home /root /tmp /run /var /opt /usr/local 2>/dev/null); do echo "hit $f"; n=$((n+1)); done; for p in /proc/[0-9]*/environ; do tr '\0' '\n' < $p 2>/dev/null | grep -qsF -f /dev/shm/needles && { echo "hit $p"; n=$((n+1)); }; done; echo "count $n"`

func noCredential(e *experiment.E, env *engineEnv) error {
	needles := []string{env.pass, basic("ci", env.pass)}
	if err := root(e, env, "mkdir -p /dev/shm"); err != nil {
		return err
	}
	if err := env.v.WriteFile(bg, "/dev/shm/needles", []byte(strings.Join(needles, "\n")+"\n")); err != nil {
		return err
	}
	if err := env.v.WriteFile(bg, "/tmp/lb-planted", []byte("x "+env.pass+" y\n")); err != nil {
		return err
	}
	r, err := sh(e, env, scanVM, 5*time.Minute)
	if err != nil {
		return err
	}
	if !strings.Contains(r.Stdout, "hit /tmp/lb-planted") {
		return errors.New("control: the scan did not find the planted credential")
	}
	r, err = sh(e, env, "rm -f /tmp/lb-planted; "+scanVM, 5*time.Minute)
	if err != nil {
		return err
	}
	if !strings.Contains(r.Stdout, "count 0") {
		return fmt.Errorf("registry credential in the VM: %s", trunc(mask(r.Out()), 400))
	}
	return nil
}

func (x *TokenScope) Run(e *experiment.E) {
	e.Step("docker-daemon-json-denied-to-agent", func() error {
		env, err := envFor(e, "docker")
		if err != nil {
			return err
		}
		out, err := agentFails(e, env, "cat /etc/docker/daemon.json")
		if err != nil {
			return err
		}
		if !strings.Contains(strings.ToLower(out), "permission denied") {
			return fmt.Errorf("not a permission error: %s", trunc(mask(out), 200))
		}
		return nil
	})
	e.Step("docker-group-reads-it-control", func() error {
		env, err := envFor(e, "docker")
		if err != nil {
			return err
		}
		r, err := env.v.Exec(bg, agentCmd("docker run --rm -v /etc/docker:/h:ro "+hubRef+" cat /h/daemon.json"), 2*time.Minute)
		if err != nil {
			return err
		}
		seen := strings.Contains(r.Stdout, env.p.Token().Reveal())
		e.Log("agent reads daemon.json through a container: exit %d, token seen=%v (want true: documented limit)", r.Code, seen)
		if !seen {
			return errors.New("the agent did not read the token through the docker group")
		}
		return nil
	})
	e.Step("podman-drop-in-owner-mode", func() error {
		env, err := envFor(e, "podman")
		if err != nil {
			return err
		}
		r, err := sh(e, env, "stat -c '%U %a' "+podmanConf, time.Minute)
		if err := ok(r, err); err != nil {
			return err
		}
		if strings.TrimSpace(r.Stdout) != "agent 600" {
			return fmt.Errorf("owner and mode %q, want agent 600", strings.TrimSpace(r.Stdout))
		}
		return nil
	})
	e.Step("podman-root-drop-in-denied-to-agent", func() error {
		env, err := envFor(e, "podman-root")
		if err != nil {
			return err
		}
		r, err := sh(e, env, "stat -c '%U %a' "+rootConf, time.Minute)
		if err := ok(r, err); err != nil {
			return err
		}
		if strings.TrimSpace(r.Stdout) != "root 600" {
			return fmt.Errorf("owner and mode %q, want root 600", strings.TrimSpace(r.Stdout))
		}
		out, err := agentFails(e, env, "cat "+rootConf)
		if err != nil {
			return err
		}
		if !strings.Contains(strings.ToLower(out), "permission denied") {
			return fmt.Errorf("not a permission error: %s", trunc(mask(out), 200))
		}
		return nil
	})
	e.Step("podman-group-reads-it-control", func() error {
		env, err := envFor(e, "podman-root")
		if err != nil {
			return err
		}
		r, err := env.v.Exec(bg, agentCmd("podman run --rm -v /etc/la-boiste:/h:ro "+hubRef+" cat /h/podman.conf"), 2*time.Minute)
		if err != nil {
			return err
		}
		seen := strings.Contains(r.Stdout, env.p.Token().Reveal())
		e.Log("agent reads the service config through a root container: exit %d, token seen=%v (want true: the podman group is root)", r.Code, seen)
		if !seen {
			return errors.New("the agent did not read the token through the podman group")
		}
		return nil
	})
	for _, engine := range []string{"docker", "podman", "podman-root"} {
		e.Step("no-registry-credential-"+engine, func() error {
			env, err := envFor(e, engine)
			if err != nil {
				return err
			}
			return noCredential(e, env)
		})
	}
}
