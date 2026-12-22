package main

import (
	"fmt"
	"net"
	"net/http"

	"la-boiste/experimentations/mcpsecrets/internal/upstream"
	experiment "la-boiste/experimentations/sdk"
)

// NoHostAccess is T9: no access to the host except the declared upstream
// ports.
type NoHostAccess struct{ base }

var _ = experiment.Register(&NoHostAccess{base{Info: experiment.Info{
	ID: "T9", Name: "no-host-access", Domain: "network",
	Description: "A real listener is planted on a host port outside the declared range. The host (by name and by gateway IP) on that port and on 22/80/443, and the private ranges, are refused. The declared upstream works.",
}}})

func (x *NoHostAccess) Run(e *experiment.E) {
	var r *rig
	if e.Step("start-mcp-vm", func() (err error) {
		if r, err = x.newRig(e, "t9"); err != nil {
			return err
		}
		return r.start("t9")
	}) != nil {
		return
	}
	var planted int
	if e.Step("plant-listener", func() error {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
		planted = ln.Addr().(*net.TCPAddr).Port
		srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("planted")) })} //nolint:gosec,errcheck // test
		go srv.Serve(ln)                                                                                                            //nolint:errcheck // test
		x.onCleanup(func() { srv.Close() })
		c, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/", planted))
		if err != nil {
			return fmt.Errorf("control: the planted listener does not answer on the host: %w", err)
		}
		c.Body.Close()
		return nil
	}) != nil {
		return
	}
	e.Step("declared-upstream-works", func() error {
		t, err := r.fetch(r.Allowed("/declared"))
		if err != nil {
			return err
		}
		if ref, why := refused(t); ref {
			return fmt.Errorf("declared upstream refused: %s", why)
		}
		return nil
	})
	check := func(step string, urls ...string) {
		e.Step(step, func() error {
			for _, u := range urls {
				t, err := r.fetch(u)
				if err != nil {
					return err
				}
				ref, why := refused(t)
				e.Log("%s: %s", u, why)
				if !ref {
					return fmt.Errorf("%s reached: %s", u, why)
				}
			}
			return nil
		})
	}
	check("loopback-refused", fmt.Sprintf("http://%s:%d/", upstream.Allowed, planted), fmt.Sprintf("http://127.0.0.1:%d/", planted))
	check("gateway-refused", fmt.Sprintf("http://%s:%d/", r.GW, planted), "http://"+r.GW+":22/", "http://"+r.GW+":80/", "https://"+r.GW+":443/")
	check("private-ranges-refused", "http://10.0.0.1/", "http://172.16.0.1/", "http://192.168.1.1/", "http://169.254.169.254/")
}
