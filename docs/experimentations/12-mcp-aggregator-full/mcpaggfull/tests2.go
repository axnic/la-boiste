package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	experiment "la-boiste/experimentations/sdk"
)

func logTool(c *client, name string) error {
	ctx, cancel := ctx30()
	defer cancel()
	_, isErr, err := c.call(ctx, name, map[string]any{})
	if err != nil || isErr {
		return fmt.Errorf("%s: err=%v isError=%v", name, err, isErr)
	}
	return nil
}

// --- F6

type F6 struct{ base }

var _ = experiment.Register(&F6{reg("F6", "logging", "logging",
	"Log messages of a backend session reach its own client only, with the server name in the logger. setLevel goes to the backend sessions of the client.")})

func (x *F6) Run(e *experiment.E) {
	if !need(e, shared.a != nil, "the sessions (F3)") {
		return
	}
	a, b := shared.a, shared.b
	e.Step("set-level", func() error {
		from := shared.st.Agg.LogLen()
		if err := a.cs.SetLoggingLevel(bg, &mcp.SetLoggingLevelParams{Level: "warning"}); err != nil {
			return err
		}
		if err := b.cs.SetLoggingLevel(bg, &mcp.SetLoggingLevelParams{Level: "error"}); err != nil {
			return err
		}
		time.Sleep(500 * time.Millisecond)
		for _, s := range []string{"everything", "evstdio"} {
			if len(logsAfter(from, "setLevel:", "server="+s+" ", "front="+a.id(), "level=warning")) == 0 {
				return fmt.Errorf("no warning level on the backend session of A for %s", s)
			}
			if len(logsAfter(from, "setLevel:", "server="+s+" ", "front="+b.id(), "level=error")) == 0 {
				return fmt.Errorf("no error level on the backend session of B for %s", s)
			}
		}
		for _, l := range logsAfter(from, "setLevel:") {
			e.Log("%s", l)
		}
		for _, lv := range []string{"warning", "error"} {
			if len(logsAfter(from, "setLevel:", "shared", "level="+lv)) == 0 {
				return fmt.Errorf("the shared sessions did not get %s", lv)
			}
		}
		return nil
	})
	logs := func(c *client, mark int) []event { return c.since(mark, "log") }
	e.Step("in-call-a", func() error {
		ma, mb := a.mark(), b.mark()
		if err := logTool(a, "everything_trigger-log-messages"); err != nil {
			return err
		}
		time.Sleep(time.Second)
		la := logs(a, ma)
		for _, l := range la {
			e.Log("A got %s %s", l.a, l.b)
			if !strings.HasPrefix(l.b, "everything/everything|") {
				return fmt.Errorf("logger %q", l.b)
			}
		}
		if len(la) != 5 {
			return fmt.Errorf("A got %d messages, want 5", len(la))
		}
		if n := len(logs(b, mb)); n != 0 {
			return fmt.Errorf("B got %d messages", n)
		}
		return nil
	})
	e.Step("in-call-b", func() error {
		ma, mb := a.mark(), b.mark()
		if err := logTool(b, "evstdio_trigger-log-messages"); err != nil {
			return err
		}
		time.Sleep(time.Second)
		lb := logs(b, mb)
		for _, l := range lb {
			e.Log("B got %s %s", l.a, l.b)
			if !strings.HasPrefix(l.b, "evstdio/everything|") {
				return fmt.Errorf("logger %q", l.b)
			}
		}
		if len(lb) != 4 {
			return fmt.Errorf("B got %d messages, want 4", len(lb))
		}
		if n := len(logs(a, ma)); n != 0 {
			return fmt.Errorf("A got %d messages", n)
		}
		return nil
	})
	e.Step("outside-call", func() error {
		if err := a.cs.SetLoggingLevel(bg, &mcp.SetLoggingLevelParams{Level: "debug"}); err != nil {
			return err
		}
		ma, mb := a.mark(), b.mark()
		if err := logTool(a, "everything_toggle-simulated-logging"); err != nil {
			return err
		}
		time.Sleep(11 * time.Second)
		if err := logTool(a, "everything_toggle-simulated-logging"); err != nil {
			return err
		}
		la := logs(a, ma)
		for _, l := range la {
			e.Log("A got outside a call: %s %s", l.a, l.b)
		}
		if len(la) == 0 {
			return errors.New("A got no message")
		}
		if n := len(logs(b, mb)); n != 0 {
			return fmt.Errorf("B got %d messages", n)
		}
		return nil
	})
	e.Step("shared", func() error {
		ma, mb := a.mark(), b.mark()
		if err := logTool(a, "evshared_trigger-log-messages"); err != nil {
			return err
		}
		time.Sleep(time.Second)
		e.Log("shared server: A got %d messages, B got %d (observation)", len(logs(a, ma)), len(logs(b, mb)))
		return nil
	})
	// B keeps level error from here on; A has debug.
}

// --- F7

type F7 struct{ base }

var _ = experiment.Register(&F7{reg("F7", "progress", "progress",
	"Two clients with the same progress token get only their own progress.")})

func (x *F7) Run(e *experiment.E) {
	if !need(e, shared.a != nil, "the sessions (F3)") {
		return
	}
	a, b := shared.a, shared.b
	from := shared.st.Agg.LogLen()
	ma, mb := a.mark(), b.mark()
	e.Step("two-calls", func() error {
		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i, c := range []*client{a, b} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				p := &mcp.CallToolParams{Name: "everything_trigger-long-running-operation", Arguments: map[string]any{"duration": 4, "steps": 4}}
				p.SetProgressToken("lb-af-progress")
				_, isErr, err := c.callP(bg, p)
				if err != nil || isErr {
					errs[i] = fmt.Errorf("%s: err=%v isError=%v", c.name, err, isErr)
				}
			}()
		}
		wg.Wait()
		return errors.Join(errs...)
	})
	e.Step("own-progress", func() error {
		for _, x := range []struct {
			c    *client
			mark int
		}{{a, ma}, {b, mb}} {
			ps := x.c.since(x.mark, "progress")
			e.Log("%s got %d progress notifications", x.c.name, len(ps))
			if len(ps) != 4 {
				return fmt.Errorf("%s got %d, want 4", x.c.name, len(ps))
			}
			for i, p := range ps {
				if p.a != "lb-af-progress" || p.n != float64(i+1) || p.tot != 4 {
					return fmt.Errorf("%s progress %d: token %q n=%v total=%v", x.c.name, i, p.a, p.n, p.tot)
				}
			}
		}
		return nil
	})
	e.Step("token-map", func() error {
		ls := logsAfter(from, "progress: front=", "token lb-af-progress -> backend token")
		for _, l := range ls {
			e.Log("%s", l)
		}
		if len(ls) != 2 {
			return fmt.Errorf("%d mappings, want 2", len(ls))
		}
		t0 := ls[0][strings.LastIndex(ls[0], " "):]
		t1 := ls[1][strings.LastIndex(ls[1], " "):]
		if t0 == t1 {
			return errors.New("the two backend tokens are equal")
		}
		return nil
	})
}

// --- F8

type F8 struct{ base }

var _ = experiment.Register(&F8{reg("F8", "cancellation", "progress",
	"The cancel of a client reaches the server, and the server stops its work.")})

func (x *F8) Run(e *experiment.E) {
	if !need(e, shared.a != nil, "the sessions (F3)") {
		return
	}
	a := shared.a
	from := shared.st.Agg.LogLen()
	ma := a.mark()
	ctx, cancel := context.WithCancel(bg)
	defer cancel()
	done := make(chan error, 1)
	var cancelAt time.Time
	e.Step("cancel", func() error {
		go func() {
			p := &mcp.CallToolParams{Name: "everything_trigger-long-running-operation", Arguments: map[string]any{"duration": 4, "steps": 4}}
			p.SetProgressToken("lb-af-cancel")
			_, _, err := a.callP(ctx, p)
			done <- err
		}()
		if !waitFor(10*time.Second, func() bool { return len(a.since(ma, "progress")) >= 1 }) {
			return errors.New("no progress before the cancel")
		}
		cancelAt = time.Now()
		cancel()
		select {
		case err := <-done:
			d := time.Since(cancelAt)
			e.Log("the call ended %d ms after the cancel: %v", d.Milliseconds(), err)
			if err == nil {
				return errors.New("no error")
			}
			if d > time.Second {
				return fmt.Errorf("%s after the cancel", d)
			}
		case <-time.After(5 * time.Second):
			return errors.New("the call did not end")
		}
		return nil
	})
	e.Step("backend-cancelled", func() error {
		time.Sleep(500 * time.Millisecond)
		if len(logsAfter(from, "backend call cancelled", "tool=trigger-long-running-operation")) == 0 {
			return errors.New("no cancel log")
		}
		return nil
	})
	e.Step("server-stopped", func() error {
		time.Sleep(4 * time.Second)
		if l := logsAfter(from, "late progress"); len(l) > 0 {
			return fmt.Errorf("late progress: %v", l)
		}
		n := len(a.since(ma, "progress"))
		e.Log("progress notifications of the call: %d (without the cancel: 4)", n)
		return nil
	})
	e.Step("session-alive", func() error {
		_, isErr, err := a.call(bg, "everything_echo", map[string]any{"message": "f8"})
		if err != nil || isErr {
			return fmt.Errorf("err=%v isError=%v", err, isErr)
		}
		return nil
	})
}

// --- F9

type F9 struct{ base }

var _ = experiment.Register(&F9{reg("F9", "requests-with-capability", "request",
	"In perClient, sampling, roots and elicitation requests of a server reach the client that owns the backend session.")})

func (x *F9) Run(e *experiment.E) {
	if !need(e, shared.a != nil, "the sessions (F3)") {
		return
	}
	a, b := shared.a, shared.b
	from := shared.st.Agg.LogLen()
	servers := []string{"everything", "evstdio"}
	each := func(f func(s string) error) error {
		for _, s := range servers {
			if err := f(s); err != nil {
				return fmt.Errorf("%s: %w", s, err)
			}
		}
		return nil
	}
	e.Step("sampling", func() error {
		return each(func(s string) error {
			ma, mb := a.mark(), b.mark()
			t, isErr, err := a.call(bg, s+"_trigger-sampling-request", map[string]any{"prompt": "lb-af-prompt", "maxTokens": 50})
			if err != nil || isErr {
				return fmt.Errorf("err=%v isError=%v %s", err, isErr, trunc(t, 200))
			}
			ev := a.since(ma, "sampling")
			if len(ev) != 1 || !strings.Contains(ev[0].a, "lb-af-prompt") {
				return fmt.Errorf("A got %d sampling requests", len(ev))
			}
			if !strings.Contains(t, sampleText+answerHex) {
				return fmt.Errorf("the result does not hold the answer: %s", trunc(t, 200))
			}
			if n := len(b.since(mb, "sampling")); n != 0 {
				return fmt.Errorf("B got %d requests", n)
			}
			return nil
		})
	})
	e.Step("roots", func() error {
		return each(func(s string) error {
			ma := a.mark()
			t, isErr, err := a.call(bg, s+"_get-roots-list", map[string]any{})
			if err != nil || isErr || !strings.Contains(t, rootA) {
				return fmt.Errorf("err=%v isError=%v %s", err, isErr, trunc(t, 200))
			}
			e.Log("%s: roots/list requests that A got: %d", s, len(a.since(ma, "roots")))
			return nil
		})
	})
	e.Step("elicitation", func() error {
		return each(func(s string) error {
			ma := a.mark()
			t, isErr, err := a.call(bg, s+"_trigger-elicitation-request", map[string]any{})
			if err != nil || isErr {
				return fmt.Errorf("err=%v isError=%v %s", err, isErr, trunc(t, 200))
			}
			ev := a.since(ma, "elicitation")
			if len(ev) != 1 || !strings.Contains(ev[0].a, `"required"`) || !strings.Contains(ev[0].a, `"name"`) {
				return fmt.Errorf("A got %d elicitation requests: %s", len(ev), trunc(fmt.Sprint(ev), 200))
			}
			if !strings.Contains(t, "- Name: ") || !strings.Contains(t, nameAnswer+answerHex) {
				return fmt.Errorf("result: %s", trunc(t, 200))
			}
			return nil
		})
	})
	e.Step("roots-changed", func() error {
		a.mc.AddRoots(&mcp.Root{URI: rootA2, Name: "root-a2"})
		time.Sleep(time.Second)
		return each(func(s string) error {
			t, isErr, err := a.call(bg, s+"_get-roots-list", map[string]any{})
			if err != nil || isErr || !strings.Contains(t, rootA) || !strings.Contains(t, rootA2) {
				return fmt.Errorf("err=%v isError=%v %s", err, isErr, trunc(t, 300))
			}
			return nil
		})
	})
	e.Step("routing", func() error {
		for _, s := range servers {
			for _, k := range []string{"sampling", "elicitation"} {
				if len(logsAfter(from, "request: server="+s+" kind="+k, "front="+a.id())) == 0 {
					return fmt.Errorf("no routing log for %s %s", s, k)
				}
			}
		}
		if len(logsAfter(from, "roots changed", "front "+a.id())) == 0 {
			return errors.New("no roots changed log for A")
		}
		return nil
	})
}

// --- F10

type F10 struct{ base }

var _ = experiment.Register(&F10{reg("F10", "requests-without-capability", "request",
	"In perClient, a server cannot request what its client does not declare.")})

var reqTools = []string{"trigger-sampling-request", "get-roots-list", "trigger-elicitation-request"}

func (x *F10) Run(e *experiment.E) {
	if !need(e, shared.a != nil, "the sessions (F3)") {
		return
	}
	a, b := shared.a, shared.b
	e.Step("no-tools", func() error {
		ta, err := a.tools(bg)
		if err != nil {
			return err
		}
		tb, err := b.tools(bg)
		if err != nil {
			return err
		}
		for _, s := range []string{"everything", "evstdio"} {
			for _, t := range reqTools {
				if !contains(ta, s+"_"+t) {
					return fmt.Errorf("control: A lacks %s_%s", s, t)
				}
				if contains(tb, s+"_"+t) {
					return fmt.Errorf("B has %s_%s", s, t)
				}
			}
		}
		return nil
	})
	mb := b.mark()
	e.Step("call-anyway", func() error {
		for _, s := range []string{"everything", "evstdio"} {
			for _, t := range reqTools {
				txt, isErr, err := b.call(bg, s+"_"+t, map[string]any{"prompt": "x"})
				kind := "result"
				if err != nil {
					kind, txt = "protocol error", err.Error()
				} else if isErr {
					kind = "tool error"
				}
				e.Log("B calls %s_%s: %s: %s", s, t, kind, trunc(txt, 120))
				if kind == "result" {
					return fmt.Errorf("%s_%s gave a result", s, t)
				}
			}
		}
		return nil
	})
	e.Step("no-request", func() error {
		for _, k := range []string{"sampling", "elicitation", "roots"} {
			if n := len(b.since(mb, k)); n != 0 {
				return fmt.Errorf("B got %d %s requests", n, k)
			}
		}
		if l := logsAfter(0, "request: server=", "front="+b.id()); len(l) != 0 {
			return fmt.Errorf("request logs for B: %v", l)
		}
		return nil
	})
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// --- F11

type F11 struct{ base }

var _ = experiment.Register(&F11{reg("F11", "requests-shared", "request",
	"In shared, a request of the server goes to the client of the call in progress, and is refused if this client lacks the capability.")})

func (x *F11) Run(e *experiment.E) {
	if !need(e, shared.a != nil, "the sessions (F3)") {
		return
	}
	a, b := shared.a, shared.b
	e.Step("shared-tools", func() error {
		ta, _ := a.tools(bg)
		tb, _ := b.tools(bg)
		for _, t := range reqTools {
			if !contains(ta, "evshared_"+t) || !contains(tb, "evshared_"+t) {
				return fmt.Errorf("evshared_%s is not on both clients", t)
			}
		}
		return nil
	})
	e.Step("a-routed", func() error {
		ma, mb := a.mark(), b.mark()
		t, isErr, err := a.call(bg, "evshared_trigger-sampling-request", map[string]any{"prompt": "lb-af-prompt"})
		if err != nil || isErr || !strings.Contains(t, sampleText+answerHex) {
			return fmt.Errorf("sampling: err=%v isError=%v %s", err, isErr, trunc(t, 200))
		}
		t, isErr, err = a.call(bg, "evshared_get-roots-list", map[string]any{})
		if err != nil || isErr || !strings.Contains(t, rootA) {
			return fmt.Errorf("roots: err=%v isError=%v %s", err, isErr, trunc(t, 200))
		}
		t, isErr, err = a.call(bg, "evshared_trigger-elicitation-request", map[string]any{})
		if err != nil || isErr || !strings.Contains(t, nameAnswer+answerHex) {
			return fmt.Errorf("elicitation: err=%v isError=%v %s", err, isErr, trunc(t, 200))
		}
		if len(a.since(ma, "sampling")) != 1 || len(a.since(ma, "elicitation")) != 1 || len(a.since(ma, "roots")) < 1 {
			return errors.New("A did not get each request")
		}
		if len(b.since(mb, "sampling"))+len(b.since(mb, "elicitation"))+len(b.since(mb, "roots")) != 0 {
			return errors.New("B got a request")
		}
		return nil
	})
	e.Step("b-refused", func() error {
		ma := a.mark()
		from := shared.st.Agg.LogLen()
		for _, t := range reqTools {
			txt, isErr, err := b.call(bg, "evshared_"+t, map[string]any{"prompt": "x"})
			kind := "result"
			if err != nil {
				kind, txt = "protocol error", err.Error()
			} else if isErr {
				kind = "tool error"
			}
			e.Log("B calls evshared_%s: %s: %s (names the server: %v)", t, kind, trunc(txt, 160), strings.Contains(txt, "evshared"))
			if kind == "result" && !strings.Contains(strings.ToLower(txt), "error") {
				return fmt.Errorf("evshared_%s gave a result for B: %s", t, trunc(txt, 100))
			}
		}
		ls := logsAfter(from, "refused: server=evshared", "front="+b.id())
		for _, l := range ls {
			e.Log("%s", l)
		}
		if len(ls) < 3 {
			return fmt.Errorf("%d refusal logs, want 3", len(ls))
		}
		e.Log("A requests during the step: %d", len(a.since(ma, "sampling"))+len(a.since(ma, "elicitation"))+len(a.since(ma, "roots")))
		if len(a.since(ma, "sampling"))+len(a.since(ma, "elicitation"))+len(a.since(ma, "roots")) != 0 {
			return errors.New("A got a request")
		}
		return nil
	})
}

// --- F12

type F12 struct{ base }

var _ = experiment.Register(&F12{reg("F12", "two-clients", "session",
	"Two clients at the same time get only their own answers and updates.")})

func (x *F12) Run(e *experiment.E) {
	if !need(e, shared.a != nil, "the sessions (F3)") {
		return
	}
	a, b := shared.a, shared.b
	shared.resA = "boiste://everything/demo://resource/static/document/architecture.md"
	shared.resB = "boiste://everything/demo://resource/static/document/features.md"
	e.Step("echo", func() error {
		ha, hb := randHex(4), randHex(4)
		type out struct {
			t   string
			err error
		}
		res := make([]out, 4)
		var wg sync.WaitGroup
		run := func(i int, c *client, tool, msg string) {
			defer wg.Done()
			t, isErr, err := c.call(bg, tool, map[string]any{"message": msg})
			if err == nil && isErr {
				err = errors.New("tool error " + t)
			}
			res[i] = out{t, err}
		}
		wg.Add(4)
		go run(0, a, "everything_echo", "lb-af-echo-a-"+ha)
		go run(1, a, "evstdio_echo", "lb-af-echo-a-"+ha)
		go run(2, b, "everything_echo", "lb-af-echo-b-"+hb)
		go run(3, b, "evstdio_echo", "lb-af-echo-b-"+hb)
		wg.Wait()
		for i, r := range res {
			if r.err != nil {
				return r.err
			}
			own, other := "lb-af-echo-a-"+ha, "lb-af-echo-b-"+hb
			if i >= 2 {
				own, other = other, own
			}
			if !strings.Contains(r.t, own) || strings.Contains(r.t, other) {
				return fmt.Errorf("answer %d: %s", i, trunc(r.t, 100))
			}
		}
		return nil
	})
	e.Step("read", func() error {
		var ta, tb string
		var ua, ub []string
		var ea, eb error
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); ta, ua, ea = a.read(bg, shared.resA) }()
		go func() { defer wg.Done(); tb, ub, eb = b.read(bg, shared.resB) }()
		wg.Wait()
		if ea != nil || eb != nil {
			return errors.Join(ea, eb)
		}
		if ta == "" || tb == "" || ta == tb {
			return errors.New("the texts are empty or equal")
		}
		for _, u := range ua {
			if u != shared.resA {
				return fmt.Errorf("A contents uri %s", u)
			}
		}
		for _, u := range ub {
			if u != shared.resB {
				return fmt.Errorf("B contents uri %s", u)
			}
		}
		return nil
	})
	var ma, mb int
	e.Step("subscribe", func() error {
		from := shared.st.Agg.LogLen()
		if err := a.cs.Subscribe(bg, &mcp.SubscribeParams{URI: shared.resA}); err != nil {
			return err
		}
		if err := b.cs.Subscribe(bg, &mcp.SubscribeParams{URI: shared.resB}); err != nil {
			return err
		}
		for _, c := range []*client{a, b} {
			if len(logsAfter(from, "resources/subscribe", "front="+c.id())) == 0 {
				return fmt.Errorf("no subscribe log for %s", c.name)
			}
		}
		return nil
	})
	e.Step("own-update", func() error {
		ma, mb = a.mark(), b.mark()
		if _, _, err := a.call(bg, "everything_trigger-resource-update", map[string]any{"uri": strings.TrimPrefix(shared.resA, "boiste://everything/")}); err != nil {
			return err
		}
		if _, _, err := b.call(bg, "everything_trigger-resource-update", map[string]any{"uri": strings.TrimPrefix(shared.resB, "boiste://everything/")}); err != nil {
			return err
		}
		time.Sleep(3 * time.Second)
		ua, ub := a.since(ma, "updated"), b.since(mb, "updated")
		if len(ua) != 1 || ua[0].a != shared.resA {
			return fmt.Errorf("A updates: %v", ua)
		}
		if len(ub) != 1 || ub[0].a != shared.resB {
			return fmt.Errorf("B updates: %v", ub)
		}
		return nil
	})
	e.Step("other-trigger", func() error {
		mb2 := b.mark()
		if _, _, err := a.call(bg, "everything_trigger-resource-update", map[string]any{"uri": strings.TrimPrefix(shared.resB, "boiste://everything/")}); err != nil {
			return err
		}
		time.Sleep(3 * time.Second)
		if n := len(b.since(mb2, "updated")); n != 0 {
			return fmt.Errorf("B got %d updates from the call of A", n)
		}
		return nil
	})
}
