package main

import (
	"fmt"
	"strings"
	"time"

	"la-boiste/experimentations/hostchannel/internal/fakeup"
	"la-boiste/experimentations/hostchannel/internal/vm"
	experiment "la-boiste/experimentations/sdk"
)

// Concurrency is T16: parallel pulls, and the limit of 256 connections per
// vsock route. Observation for the part above the limit.
type Concurrency struct{ base }

var _ = experiment.Register(&Concurrency{base{Info: experiment.Info{
	ID: "T16", Name: "concurrency", Domain: "performance",
	Description: "20 parallel pulls from a fake registry through the registry route all work. Then 300 vsock connections are opened and held on the route: record how many open, and whether the registry still answers during the hold. After the hold, a new pull works.",
}}})

func (x *Concurrency) Run(e *experiment.E) {
	up := fakeup.New("", "")
	x.onCleanup(up.Close)
	const n = 20
	var v *vm.VM
	if e.Step("start-all", func() (err error) {
		for i := 0; i < n+1; i++ {
			if _, err := up.Push(fmt.Sprintf("p/i%d", i), "v1"); err != nil {
				return err
			}
		}
		h, err := x.newHost(e, "t16", Config{Registry: &RegConf{Port: portRegistry, Registries: []RegEntry{{Host: privateHost, URL: up.URL()}}}})
		if err != nil {
			return err
		}
		v, err = h.up(e)
		return err
	}) != nil {
		return
	}
	e.Step("parallel-pulls-below-limit", func() error {
		var cmd []string
		for i := 0; i < n; i++ {
			cmd = append(cmd, fmt.Sprintf("docker pull -q %s/p/i%d:v1 > /tmp/pull-%d.log 2>&1 &", privateHost, i, i))
		}
		start := time.Now()
		if _, err := x.vmOK(e, v, strings.Join(cmd, " ")+" wait; fails=0; for f in /tmp/pull-*.log; do grep -q sha256 $f || fails=$((fails+1)); done; echo fails=$fails"); err != nil {
			return err
		}
		out, _ := x.vmOK(e, v, fmt.Sprintf("docker images --format '{{.Repository}}' | grep -c '^%s/p/'", privateHost))
		e.Measure("parallel-pulls", float64(time.Since(start).Milliseconds()), "ms")
		if strings.TrimSpace(out) != fmt.Sprint(n) {
			return fmt.Errorf("%s images, want %d", out, n)
		}
		return nil
	})
	e.Step("connections-above-limit", func() error {
		hold := make(chan string, 1)
		go func() {
			r, _ := v.Exec(bg, fmt.Sprintf("%s hold %d 300 15", guestBin, portRegistry), 2*time.Minute)
			hold <- r.Out()
		}()
		time.Sleep(8 * time.Second)
		during := x.probe(e, v, portRegistry)
		res := <-hold
		e.Log("hold 300 connections: %s", strings.ReplaceAll(res, "\n", " | "))
		e.Log("registry route during the hold: %s", strings.ReplaceAll(during, "\n", " | "))
		return nil
	})
	e.Step("recover", func() error {
		_, err := x.vmOK(e, v, fmt.Sprintf("docker pull -q %s/p/i%d:v1", privateHost, n))
		return err
	})
}
