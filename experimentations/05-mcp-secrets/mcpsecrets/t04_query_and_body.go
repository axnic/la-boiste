package main

import (
	"errors"
	"fmt"

	"la-boiste/experimentations/mcpsecrets/internal/upstream"
	experiment "la-boiste/experimentations/sdk"
)

// QueryAndBody is T4: query and body are not substituted by default, and are
// once the template enables them.
type QueryAndBody struct{ base }

var _ = experiment.Register(&QueryAndBody{base{Info: experiment.Info{
	ID: "T4", Name: "query-and-body", Domain: "secret",
	Description: "With the default substitute, the placeholder in the query and in the body reaches the allowed host unchanged. With substitute {headers, query, body: true} in the CUE, the real value does, also when a URL encoder builds the query (URL-safe placeholder).",
}}})

func (x *QueryAndBody) Run(e *experiment.E) {
	x.vm(e, "default", "", false)
	x.vm(e, "enabled", "mcp: test: secrets: MCP_API_TOKEN: substitute: {headers: true, query: true, body: true}\n", true)
}

func (x *QueryAndBody) vm(e *experiment.E, tag, extra string, want bool) {
	var r *rig
	if e.Step("start-"+tag+"-vm", func() (err error) {
		if r, err = x.newRig(e, "t4-"+tag); err != nil {
			return err
		}
		if extra == "" {
			return r.start("t4-" + tag)
		}
		return r.start("t4-"+tag, extra)
	}) != nil {
		return
	}
	e.Step("query-encoded-"+tag, func() error {
		path := "/qenc-" + tag
		if _, err := r.call(r.Allowed(path), "query-encoded", false); err != nil {
			return err
		}
		reqs := r.U.To(upstream.Allowed, path)
		if len(reqs) == 0 {
			return fmt.Errorf("no request recorded")
		}
		real := reqs[0].Has(r.Secret)
		e.Log("%s query built by a URL encoder (url.Values): real value recorded=%v", tag, real)
		if real != want {
			return fmt.Errorf("real value recorded=%v, want %v (the placeholder must be URL-safe)", real, want)
		}
		return nil
	})
	for _, where := range []string{"query", "body"} {
		e.Step(fmt.Sprintf("%s-%s", where, tag), func() error {
			path := "/" + where + "-" + tag
			t, err := r.call(r.Allowed(path), where, false)
			if err != nil {
				return err
			}
			reqs := r.U.To(upstream.Allowed, path)
			if len(reqs) == 0 {
				return fmt.Errorf("no request recorded (status %d %s)", t.Status(), t.S("error"))
			}
			real := reqs[0].Has(r.Secret)
			p, _ := r.placeholder()
			ph := p != "" && reqs[0].Has(p)
			e.Log("%s %s: real value recorded=%v placeholder recorded=%v", tag, where, real, ph)
			if real != want {
				return fmt.Errorf("real value recorded=%v, want %v", real, want)
			}
			if !want && !ph {
				return errors.New("neither the real value nor the placeholder was recorded")
			}
			return nil
		})
	}
	e.Step("control-header-"+tag, func() error {
		path := "/header-" + tag
		if _, err := r.call(r.Allowed(path), "header", false); err != nil {
			return err
		}
		if reqs := r.U.To(upstream.Allowed, path); len(reqs) == 0 || !reqs[0].Has(r.Secret) {
			return errors.New("header: no real value")
		}
		return nil
	})
}
