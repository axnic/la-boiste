package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"la-boiste/experimentations/mcpaggfull/internal/stack"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	experiment "la-boiste/experimentations/sdk"
)

func ctx30() (context.Context, context.CancelFunc) { return context.WithTimeout(bg, 30*time.Second) }

var needCaps = []string{"get-roots-list", "trigger-sampling-request", "trigger-elicitation-request", "trigger-multi-step-elicitation"}

func directURL() string { return fmt.Sprintf("http://127.0.0.1:%d/mcp", shared.st.HTTPPort) }

// --- F1

type F1 struct{ base }

var _ = experiment.Register(&F1{reg("F1", "direct-features", "direct",
	"Direct sessions on server-everything with and without client capabilities: the tools, prompts and resources are the reference of the series.")})

func (x *F1) Run(e *experiment.E) {
	if e.Step("start-vms", func() error {
		st, err := stack.Up(bg, logger{e})
		if err != nil {
			st.Down(bg)
			return err
		}
		shared.st = st
		st.SetLog(e.Log)
		stop, err := st.DirectHTTP(bg)
		if err != nil {
			return err
		}
		shared.stopHTTP = stop
		return nil
	}) != nil {
		return
	}
	var wc, nc *client
	if e.Step("connect", func() (err error) {
		if wc, err = connect(bg, "d-caps", directURL(), true, "2025-11-25"); err != nil {
			return err
		}
		if nc, err = connect(bg, "d-none", directURL(), false, "2025-11-25"); err != nil {
			return err
		}
		e.Log("protocol: with caps=%s, without=%s", wc.protocol(), nc.protocol())
		return nil
	}) != nil {
		return
	}
	defer wc.close()
	defer nc.close()
	e.Step("tools", func() error {
		var err error
		if shared.toolsCaps, err = wc.tools(bg); err != nil {
			return err
		}
		if shared.toolsNone, err = nc.tools(bg); err != nil {
			return err
		}
		e.Log("tools with capabilities (%d): %v", len(shared.toolsCaps), shared.toolsCaps)
		e.Log("tools without capability (%d): %v", len(shared.toolsNone), shared.toolsNone)
		for _, n := range needCaps {
			if !slices.Contains(shared.toolsCaps, n) {
				return fmt.Errorf("client with capabilities lacks %s", n)
			}
			if slices.Contains(shared.toolsNone, n) {
				return fmt.Errorf("client without capability has %s", n)
			}
		}
		if slices.Contains(shared.toolsCaps, "trigger-url-elicitation") {
			return errors.New("trigger-url-elicitation is listed")
		}
		for _, n := range []string{"echo", "get-sum", "trigger-log-messages", "trigger-long-running-operation", "trigger-resource-update", "trigger-list-changed", "toggle-simulated-logging", "toggle-subscriber-updates"} {
			if !slices.Contains(shared.toolsNone, n) {
				return fmt.Errorf("client without capability lacks %s", n)
			}
		}
		return nil
	})
	e.Step("prompts", func() error {
		ps, err := wc.prompts(bg)
		if err != nil {
			return err
		}
		shared.promptNames = promptNames(ps)
		e.Log("prompts: %v", shared.promptNames)
		for _, n := range []string{"simple-prompt", "args-prompt", "completable-prompt", "resource-prompt"} {
			if !slices.Contains(shared.promptNames, n) {
				return fmt.Errorf("missing prompt %s", n)
			}
		}
		for _, p := range ps {
			if p.Name == "args-prompt" {
				for _, a := range p.Arguments {
					shared.argsPromptArgs += fmt.Sprintf("%s(required=%v) ", a.Name, a.Required)
				}
			}
		}
		e.Log("args-prompt arguments: %s", shared.argsPromptArgs)
		t, err := wc.prompt(bg, "args-prompt", map[string]string{"city": "lb-af-city", "state": "lb-af-state"})
		if err != nil {
			return err
		}
		if t != "What's weather in lb-af-city, lb-af-state?" {
			return fmt.Errorf("prompt text %q", t)
		}
		shared.argsPromptText = t
		return nil
	})
	e.Step("resources", func() (err error) {
		if shared.res, shared.tpl, err = wc.resources(bg); err != nil {
			return err
		}
		e.Log("resources=%d templates=%d", len(shared.res), len(shared.tpl))
		return nil
	})
}

// --- F2

type F2 struct{ base }

var _ = experiment.Register(&F2{reg("F2", "direct-2026-era", "direct",
	"Observation of server-everything in protocol 2026-07-28 for a client with no capability. No aggregator.")})

func (x *F2) Run(e *experiment.E) {
	if !need(e, shared.stopHTTP != nil, "the HTTP process (F1)") {
		return
	}
	defer func() { shared.stopHTTP(); shared.stopHTTP = nil; time.Sleep(time.Second) }()
	var c *client
	if e.Step("connect", func() (err error) {
		if c, err = connect(bg, "d-2026", directURL(), false, ""); err != nil {
			return err
		}
		e.Log("protocol=%s", c.protocol())
		return nil
	}) != nil {
		return
	}
	defer c.close()
	if c.protocol() != "2026-07-28" {
		e.Skip("era", "the session did not negotiate 2026-07-28: "+c.protocol())
		return
	}
	e.Step("tools", func() error {
		names, err := c.tools(bg)
		if err != nil {
			return err
		}
		var extra, missing []string
		for _, n := range names {
			if !slices.Contains(shared.toolsNone, n) {
				extra = append(extra, n)
			}
		}
		for _, n := range shared.toolsNone {
			if !slices.Contains(names, n) {
				missing = append(missing, n)
			}
		}
		e.Log("tools=%d extra vs F1 none=%v missing=%v", len(names), extra, missing)
		return nil
	})
	e.Step("call-sampling", func() error {
		t, isErr, err := c.call(bg, "trigger-sampling-request", map[string]any{"prompt": "lb-af-prompt"})
		kind := "result"
		if err != nil {
			kind, t = "protocol error", err.Error()
		} else if isErr {
			kind = "tool error"
		}
		e.Log("trigger-sampling-request: %s: %s", kind, trunc(t, 300))
		return nil
	})
}

// --- F3

type F3 struct{ base }

var _ = experiment.Register(&F3{reg("F3", "sessions-per-client", "session",
	"Each client session gets its own backend sessions, with the capabilities of that client.")})

var fiveServers = []string{"everything", "evstdio", "evshared", "memory", "memshared"}

func hasAllServers(names []string) bool {
	for _, s := range fiveServers {
		if len(withPrefix(names, s+"_")) == 0 {
			return false
		}
	}
	return true
}

func waitFull(c *client) (time.Duration, bool) {
	t := time.Now()
	ok := waitFor(30*time.Second, func() bool {
		n, err := c.tools(bg)
		return err == nil && hasAllServers(n)
	})
	return time.Since(t), ok
}

func (x *F3) Run(e *experiment.E) {
	if !need(e, len(shared.toolsCaps) > 0, "the lists of F1") {
		return
	}
	if e.Step("start-aggregator", func() error {
		if err := shared.st.StartAggregator("127.0.0.1:0"); err != nil {
			return err
		}
		e.Log("aggregator url=%s", shared.st.URL)
		return nil
	}) != nil {
		return
	}
	if e.Step("connect", func() (err error) {
		if shared.a, err = connect(bg, "A", shared.st.URL, true, ""); err != nil {
			return err
		}
		if shared.b, err = connect(bg, "B", shared.st.URL, false, ""); err != nil {
			return err
		}
		e.Log("A id=%s protocol=%s; B id=%s protocol=%s", shared.a.id(), shared.a.protocol(), shared.b.id(), shared.b.protocol())
		for _, c := range []*client{shared.a, shared.b} {
			d, ok := waitFull(c)
			e.Log("%s: full tool list after %d ms", c.name, d.Milliseconds())
			if !ok {
				return fmt.Errorf("%s: no full tool list in 30 s", c.name)
			}
		}
		return nil
	}) != nil {
		return
	}
	e.Step("backend-capabilities", func() error {
		agg := shared.st.Agg
		check := func(c *client, server, want string) error {
			ls := logsAfter(0, "backend session open", "server="+server+" ", "front="+c.id()+" ")
			if len(ls) == 0 {
				return fmt.Errorf("no open log for %s on %s", server, c.name)
			}
			e.Log("%s", ls[0])
			if !strings.Contains(ls[0], "caps="+want) {
				return fmt.Errorf("%s on %s: want caps=%s", server, c.name, want)
			}
			return nil
		}
		for _, s := range []string{"everything", "evstdio", "memory"} {
			if err := check(shared.a, s, "sampling,roots,elicitation"); err != nil {
				return err
			}
			if err := check(shared.b, s, "none"); err != nil {
				return err
			}
		}
		for _, s := range []string{"evshared", "memshared"} {
			ls := logsAfter(0, "backend session open", "server="+s+" ", "shared")
			if len(ls) == 0 || !strings.Contains(ls[0], "caps=sampling,roots,elicitation") {
				return fmt.Errorf("shared %s: %v", s, ls)
			}
			e.Log("%s", ls[0])
		}
		_ = agg
		return nil
	})
	e.Step("tool-lists", func() error {
		ta, err := shared.a.tools(bg)
		if err != nil {
			return err
		}
		tb, err := shared.b.tools(bg)
		if err != nil {
			return err
		}
		shared.nTools = len(ta)
		for _, s := range []string{"everything", "evstdio"} {
			if !slices.Equal(stripPrefix(ta, s+"_"), shared.toolsCaps) {
				return fmt.Errorf("A %s tools differ from F1 with capabilities: %v", s, stripPrefix(ta, s+"_"))
			}
			if !slices.Equal(stripPrefix(tb, s+"_"), shared.toolsNone) {
				return fmt.Errorf("B %s tools differ from F1 without capability: %v", s, stripPrefix(tb, s+"_"))
			}
		}
		for _, s := range []string{"evshared", "memory", "memshared"} {
			if !slices.Equal(stripPrefix(ta, s+"_"), stripPrefix(tb, s+"_")) {
				return fmt.Errorf("A and B differ on %s", s)
			}
		}
		if len(slices.Compact(slices.Clone(ta))) != len(ta) {
			return errors.New("duplicate name")
		}
		return nil
	})
	e.Step("processes", func() error {
		var err error
		if shared.procMem, err = stdioCount(patMem); err != nil {
			return err
		}
		if shared.procEv, err = stdioCount(patEv); err != nil {
			return err
		}
		e.Log("processes: memory=%d everything-stdio=%d", shared.procMem, shared.procEv)
		if shared.procMem != 3 || shared.procEv != 3 {
			return errors.New("each count must be 3")
		}
		for _, id := range []string{shared.a.id(), shared.b.id()} {
			for _, s := range []string{"memory", "evstdio"} {
				if p := shared.st.Agg.PID(id, s); p == 0 || !pidAlive(p) {
					return fmt.Errorf("process of %s on %s is not alive (pid %d)", s, id, p)
				}
			}
		}
		return nil
	})
	e.Step("ping", func() error { return shared.a.cs.Ping(bg, nil) })
}

// --- F4

type F4 struct{ base }

var _ = experiment.Register(&F4{reg("F4", "prompts", "prompt",
	"Prompts have the prefix <server>_ and prompts/get goes to the backend session of the client.")})

func (x *F4) Run(e *experiment.E) {
	if !need(e, shared.a != nil && shared.argsPromptText != "", "the sessions (F3) and the prompt text (F1)") {
		return
	}
	a := shared.a
	e.Step("list", func() error {
		ps, err := a.prompts(bg)
		if err != nil {
			return err
		}
		names := promptNames(ps)
		e.Log("prompts: %v", names)
		for _, n := range names {
			if !(strings.HasPrefix(n, "everything_") || strings.HasPrefix(n, "evstdio_") || strings.HasPrefix(n, "evshared_")) {
				return fmt.Errorf("unexpected prompt %s", n)
			}
		}
		if got := stripPrefix(names, "everything_"); !slices.Equal(got, shared.promptNames) {
			return fmt.Errorf("everything prompts %v differ from F1 %v", got, shared.promptNames)
		}
		for _, p := range ps {
			if p.Name == "everything_args-prompt" {
				s := ""
				for _, ar := range p.Arguments {
					s += fmt.Sprintf("%s(required=%v) ", ar.Name, ar.Required)
				}
				e.Log("everything_args-prompt arguments: %s", s)
				if s != shared.argsPromptArgs {
					return errors.New("arguments differ from F1")
				}
			}
		}
		return nil
	})
	e.Step("get-args", func() error {
		for _, p := range []string{"everything_args-prompt", "evstdio_args-prompt"} {
			t, err := a.prompt(bg, p, map[string]string{"city": "lb-af-city", "state": "lb-af-state"})
			if err != nil {
				return err
			}
			if t != shared.argsPromptText {
				return fmt.Errorf("%s: text %q", p, t)
			}
		}
		return nil
	})
	e.Step("get-resource", func() error {
		r, err := a.cs.GetPrompt(bg, &mcp.GetPromptParams{Name: "everything_resource-prompt", Arguments: map[string]string{"resourceType": "Text", "resourceId": "3"}})
		if err != nil {
			return err
		}
		for _, m := range r.Messages {
			if er, ok := m.Content.(*mcp.EmbeddedResource); ok && er.Resource != nil {
				e.Log("embedded resource URI: %s (observation: the URI has no prefix)", er.Resource.URI)
			}
		}
		return nil
	})
	e.Step("unknown", func() error {
		_, err := a.prompt(bg, "everything_lb-af-none", nil)
		if err == nil {
			return errors.New("no error")
		}
		e.Log("unknown prompt: %v", err)
		return nil
	})
}

// --- F5

type F5 struct{ base }

var _ = experiment.Register(&F5{reg("F5", "completions", "completion",
	"Completions are routed by the reference to the right server, with the prefix removed.")})

func (x *F5) Run(e *experiment.E) {
	if !need(e, shared.a != nil, "the sessions (F3)") {
		return
	}
	a := shared.a
	from := shared.st.Agg.LogLen()
	complete := func(ref *mcp.CompleteReference, arg, val string, ctxArgs map[string]string) ([]string, error) {
		p := &mcp.CompleteParams{Ref: ref, Argument: mcp.CompleteParamsArgument{Name: arg, Value: val}}
		if ctxArgs != nil {
			p.Context = &mcp.CompleteContext{Arguments: ctxArgs}
		}
		r, err := a.cs.Complete(bg, p)
		if err != nil {
			return nil, err
		}
		return r.Completion.Values, nil
	}
	e.Step("prompt-arg", func() error {
		v, err := complete(&mcp.CompleteReference{Type: "ref/prompt", Name: "everything_completable-prompt"}, "department", "Eng", nil)
		if err != nil {
			return err
		}
		if !slices.Equal(v, []string{"Engineering"}) {
			return fmt.Errorf("values %v", v)
		}
		return nil
	})
	e.Step("prompt-context", func() error {
		v, err := complete(&mcp.CompleteReference{Type: "ref/prompt", Name: "everything_completable-prompt"}, "name", "", map[string]string{"department": "Sales"})
		if err != nil {
			return err
		}
		s := slices.Clone(v)
		slices.Sort(s)
		if !slices.Equal(s, []string{"David", "Eve", "Frank"}) {
			return fmt.Errorf("values %v", v)
		}
		return nil
	})
	e.Step("template-arg", func() error {
		ref := &mcp.CompleteReference{Type: "ref/resource", URI: "boiste://everything/demo://resource/dynamic/text/{resourceId}"}
		v, err := complete(ref, "resourceId", "7", nil)
		if err != nil {
			return err
		}
		if !slices.Equal(v, []string{"7"}) {
			return fmt.Errorf("values for 7: %v", v)
		}
		v, err = complete(ref, "resourceId", "x", nil)
		if err != nil {
			return err
		}
		if len(v) != 0 {
			return fmt.Errorf("values for x: %v", v)
		}
		return nil
	})
	e.Step("routing", func() error {
		ls := logsAfter(from, "completion server=everything")
		for _, l := range ls {
			e.Log("%s", l)
		}
		if len(ls) < 4 {
			return fmt.Errorf("%d completion log lines, want 4", len(ls))
		}
		return nil
	})
	e.Step("unknown", func() error {
		_, err := complete(&mcp.CompleteReference{Type: "ref/prompt", Name: "lb-af-none_completable-prompt"}, "department", "E", nil)
		if err == nil {
			return errors.New("no error")
		}
		e.Log("unknown reference: %v", err)
		return nil
	})
}
