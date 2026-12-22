package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"la-boiste/experimentations/persistence/internal/spec"
	experiment "la-boiste/experimentations/sdk"
)

// NoInstanceSecretInVolumes is T7: no proxy token and no CA in a volume.
type NoInstanceSecretInVolumes struct{ base }

var _ = experiment.Register(&NoInstanceSecretInVolumes{base{Info: experiment.Info{
	ID: "T7", Name: "no-instance-secret-in-volumes", Domain: "secret",
	Description: "Docker sandbox with dir volumes (work, .claude) and a disk volume (docker); a pull, a container kept (no --rm) and a docker build fill the docker storage. Control: a copy of the token of instance 1 in the dir volume and in the disk volume is found by the scan. Rebuild (instance 2: new token, new CA), a container kept. Scan of all the volumes for the token and a CA line of instance 1 and the token of instance 2: no match. daemon.json of instance 2 holds its token, not the token of instance 1.",
}}})

// scanVols greps the volume paths for the needles of /dev/shm/needles.
func scanVols(paths []string) string {
	return `n=0; for f in $(grep -rlsF -f /dev/shm/needles ` + strings.Join(paths, " ") + ` 2>/dev/null); do echo "hit $f"; n=$((n+1)); done; echo "count $n"`
}

func (x *NoInstanceSecretInVolumes) Run(e *experiment.E) {
	x.dropVolumes("t7-work", "t7-claude", "t7-docker")
	var refA, refB string
	if e.Step("images", func() (err error) {
		if refA, err = x.image(e, "docker", "a"); err != nil {
			return err
		}
		refB, err = x.image(e, "docker", "b")
		return err
	}) != nil {
		return
	}
	v := diskVols("t7")
	v["/home/agent/work"] = spec.Volume{Named: "t7-work", Kind: "dir"}
	v["/home/agent/.claude"] = spec.Volume{Named: "t7-claude", Kind: "dir"}
	var paths []string
	for p := range v {
		paths = append(paths, p)
	}
	sb := sbSpec{name: "t7", engine: "docker", image: refA, vols: v}
	var env *engineEnv
	var tok1, ca1 string
	if e.Step("start-instance-1", func() (err error) {
		if env, err = x.start(e, sb); err != nil {
			return err
		}
		tok1, ca1 = env.p.Token().Reveal(), caNeedle(env.p.CAPEM())
		// A kept container (its config is in the volume) and a build (its
		// cache and history are in the volume): the places where a proxy
		// setting of the instance can stay.
		return agentOK(e, env, "docker pull "+hubRef+" && echo lb-t7 > work/t7.txt && docker run --name lbt7-1 "+hubRef+" env && mkdir -p /tmp/lbb && printf 'FROM "+hubRef+"\\nRUN env > /env.txt\\n' > /tmp/lbb/Dockerfile && docker build -t lbt7-build /tmp/lbb")
	}) != nil {
		return
	}
	planted := []string{"/home/agent/work/lb-planted", "/var/lib/docker/lb-planted"}
	if e.Step("plant-control", func() error {
		for _, p := range planted {
			if err := env.v.WriteFile(bg, p, []byte("x "+tok1+" y\n")); err != nil {
				return err
			}
		}
		return nil
	}) != nil {
		return
	}
	scan := func(needles ...string) (string, error) {
		if err := root(e, env, "mkdir -p /dev/shm"); err != nil {
			return "", err
		}
		if err := env.v.WriteFile(bg, "/dev/shm/needles", []byte(strings.Join(needles, "\n")+"\n")); err != nil {
			return "", err
		}
		r, err := sh(e, env, scanVols(paths), 5*time.Minute)
		return r.Stdout, err
	}
	if e.Step("scan-finds-control", func() error {
		out, err := scan(tok1)
		if err != nil {
			return err
		}
		for _, p := range planted {
			if !strings.Contains(out, "hit "+p) {
				return fmt.Errorf("control: the scan did not find the planted token in %s", p)
			}
		}
		return root(e, env, "rm -f "+strings.Join(planted, " "))
	}) != nil {
		return
	}
	if e.Step("rebuild-instance-2", func() (err error) {
		if env, err = x.rebuild(e, env, sb, refB); err != nil {
			return err
		}
		if env.p.Token().Reveal() == tok1 || caNeedle(env.p.CAPEM()) == ca1 {
			return errors.New("instance 2 has the token or the CA of instance 1")
		}
		return agentOK(e, env, "docker run --name lbt7-2 "+hubRef+" env")
	}) != nil {
		return
	}
	e.Step("scan-volumes", func() error {
		out, err := scan(tok1, ca1, env.p.Token().Reveal())
		if err != nil {
			return err
		}
		if !strings.Contains(out, "count 0") {
			return fmt.Errorf("secret of an instance in a volume: %s", trunc(mask(out), 400))
		}
		e.Log("volumes %v: no token and no CA line of instance 1, no token of instance 2", paths)
		return nil
	})
	e.Step("new-files-hold-new-token", func() error {
		r, err := sh(e, env, "cat /etc/docker/daemon.json", time.Minute)
		if err := ok(r, err); err != nil {
			return err
		}
		if strings.Contains(r.Stdout, tok1) || !strings.Contains(r.Stdout, env.p.Token().Reveal()) {
			return errors.New("daemon.json does not hold the token of instance 2 only")
		}
		return nil
	})
}
