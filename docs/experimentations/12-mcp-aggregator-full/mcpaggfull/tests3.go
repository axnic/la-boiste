package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"la-boiste/experimentations/mcpaggfull/internal/aggregator"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	experiment "la-boiste/experimentations/sdk"
)

// lists is a snapshot of the lists of a client.
type lists struct{ tools, prompts, res, tpl []string }

func snapshot(c *client) (lists, error) {
	var l lists
	var err error
	if l.tools, err = c.tools(bg); err != nil {
		return l, err
	}
	ps, err := c.prompts(bg)
	if err != nil {
		return l, err
	}
	l.prompts = promptNames(ps)
	l.res, l.tpl, err = c.resources(bg)
	return l, err
}

func (l lists) without(p string) lists {
	f := func(in []string, pre string) []string {
		var o []string
		for _, s := range in {
			if !strings.HasPrefix(s, pre) {
				o = append(o, s)
			}
		}
		return o
	}
	return lists{f(l.tools, p+"_"), f(l.prompts, p+"_"), f(l.res, "boiste://"+p+"/"), f(l.tpl, "boiste://"+p+"/")}
}

func (l lists) equal(o lists) bool {
	return slices.Equal(l.tools, o.tools) && slices.Equal(l.prompts, o.prompts) && slices.Equal(l.res, o.res) && slices.Equal(l.tpl, o.tpl)
}

func (l lists) String() string {
	return fmt.Sprintf("tools=%d prompts=%d resources=%d templates=%d", len(l.tools), len(l.prompts), len(l.res), len(l.tpl))
}

// --- F13

type F13 struct{ base }

var _ = experiment.Register(&F13{reg("F13", "server-list-changed", "session",
	"A list_changed of a server reaches only the client of its backend session.")})

func (x *F13) Run(e *experiment.E) {
	if !need(e, shared.a != nil, "the sessions (F3)") {
		return
	}
	a, b := shared.a, shared.b
	before, err := snapshot(a)
	if err != nil {
		e.Step("snapshot", func() error { return err })
		return
	}
	ma, mb := a.mark(), b.mark()
	e.Step("trigger", func() error {
		for _, l := range []string{"tools", "prompts", "resources"} {
			if _, isErr, err := a.call(bg, "everything_trigger-list-changed", map[string]any{"list": l}); err != nil || isErr {
				return fmt.Errorf("%s: err=%v isError=%v", l, err, isErr)
			}
		}
		time.Sleep(2 * time.Second)
		return nil
	})
	e.Step("a-got", func() error {
		for _, k := range []string{"tools_changed", "prompts_changed", "resources_changed"} {
			n := len(a.since(ma, k))
			e.Log("A got %s: %d", k, n)
			if n < 1 {
				return fmt.Errorf("A got no %s", k)
			}
		}
		return nil
	})
	e.Step("b-not", func() error {
		for _, k := range []string{"tools_changed", "prompts_changed", "resources_changed"} {
			if n := len(b.since(mb, k)); n != 0 {
				return fmt.Errorf("B got %d %s", n, k)
			}
		}
		return nil
	})
	e.Step("lists-same", func() error {
		after, err := snapshot(a)
		if err != nil {
			return err
		}
		if !after.equal(before) {
			return fmt.Errorf("lists changed: %v -> %v", before, after)
		}
		return nil
	})
}

// --- F14

type F14 struct{ base }

var _ = experiment.Register(&F14{reg("F14", "memory-isolation", "session",
	"In perClient, a client does not see the entity of another client. In shared, it does.")})

func entity(name string) map[string]any {
	return map[string]any{"entities": []map[string]any{{"name": name, "entityType": "test", "observations": []string{"obs-" + name}}}}
}

func (x *F14) Run(e *experiment.E) {
	if !need(e, shared.a != nil, "the sessions (F3)") {
		return
	}
	a, b := shared.a, shared.b
	e.Step("per-client", func() error {
		if _, isErr, err := a.call(bg, "memory_create_entities", entity("lb-af-entity-a")); err != nil || isErr {
			return fmt.Errorf("create: err=%v isError=%v", err, isErr)
		}
		ta, _, err := a.call(bg, "memory_read_graph", map[string]any{})
		if err != nil || !strings.Contains(ta, "lb-af-entity-a") {
			return fmt.Errorf("control: A does not see its entity: %v %s", err, trunc(ta, 100))
		}
		tb, _, err := b.call(bg, "memory_read_graph", map[string]any{})
		if err != nil {
			return err
		}
		if strings.Contains(tb, "lb-af-entity-a") {
			return errors.New("B sees the entity of A")
		}
		return nil
	})
	e.Step("shared", func() error {
		if _, isErr, err := a.call(bg, "memshared_create_entities", entity("lb-af-entity-s")); err != nil || isErr {
			return fmt.Errorf("create: err=%v isError=%v", err, isErr)
		}
		tb, _, err := b.call(bg, "memshared_read_graph", map[string]any{})
		if err != nil || !strings.Contains(tb, "lb-af-entity-s") {
			return fmt.Errorf("B does not see the shared entity: %v %s", err, trunc(tb, 100))
		}
		return nil
	})
	e.Step("default-file", func() error {
		c1, stop1, err := shared.st.OpenStdio(bg, "mcp-server-memory")
		if err != nil {
			return err
		}
		defer stop1()
		c2, stop2, err := shared.st.OpenStdio(bg, "mcp-server-memory")
		if err != nil {
			return err
		}
		defer stop2()
		d1, d2 := &client{cs: c1}, &client{cs: c2}
		if _, isErr, err := d1.call(bg, "create_entities", entity("lb-af-entity-d")); err != nil || isErr {
			return fmt.Errorf("create: err=%v isError=%v", err, isErr)
		}
		t, _, err := d2.call(bg, "read_graph", map[string]any{})
		if err != nil {
			return err
		}
		e.Log("two processes with the default file: the second sees the entity of the first: %v (observation)", strings.Contains(t, "lb-af-entity-d"))
		return nil
	})
}

// --- F15

type F15 struct{ base }

var _ = experiment.Register(&F15{reg("F15", "end-of-session", "session",
	"The end of a client session ends its backend sessions and kills its stdio processes. The other clients still work.")})

func (x *F15) Run(e *experiment.E) {
	if !need(e, shared.a != nil && shared.procMem > 0, "the sessions and counts (F3)") {
		return
	}
	agg := shared.st.Agg
	before := agg.BackendCount()
	var c *client
	var pids [2]uint32
	if e.Step("connect", func() (err error) {
		if c, err = connect(bg, "C", shared.st.URL, false, ""); err != nil {
			return err
		}
		if _, ok := waitFull(c); !ok {
			return errors.New("no full tool list")
		}
		pids = [2]uint32{agg.PID(c.id(), "memory"), agg.PID(c.id(), "evstdio")}
		e.Log("pids of C: memory=%d evstdio=%d", pids[0], pids[1])
		for _, p := range pids {
			if p == 0 || !pidAlive(p) {
				return fmt.Errorf("process %d is not alive", p)
			}
		}
		nm, _ := stdioCount(patMem)
		ne, _ := stdioCount(patEv)
		e.Log("counts: memory=%d (was %d) everything-stdio=%d (was %d)", nm, shared.procMem, ne, shared.procEv)
		if nm != shared.procMem+1 || ne != shared.procEv+1 {
			return errors.New("the counts did not grow by 1")
		}
		return nil
	}) != nil {
		return
	}
	from := agg.LogLen()
	t0 := time.Now()
	c.close()
	e.Step("processes-end", func() error {
		ok := waitFor(5*time.Second, func() bool { return !pidAlive(pids[0]) && !pidAlive(pids[1]) })
		e.Log("processes ended after %d ms", time.Since(t0).Milliseconds())
		if !ok {
			return errors.New("a process lives 5 s after the close")
		}
		nm, _ := stdioCount(patMem)
		ne, _ := stdioCount(patEv)
		if nm != shared.procMem || ne != shared.procEv {
			return fmt.Errorf("counts memory=%d everything-stdio=%d", nm, ne)
		}
		return nil
	})
	e.Step("backend-sessions-end", func() error {
		if !waitFor(5*time.Second, func() bool { return agg.BackendCount() == before }) {
			return fmt.Errorf("backend sessions: %d, want %d", agg.BackendCount(), before)
		}
		ls := logsAfter(from, "backend session end:", "front="+c.id())
		for _, l := range ls {
			e.Log("%s", l)
		}
		if len(ls) != 3 {
			return fmt.Errorf("%d end logs, want 3 (everything, evstdio, memory)", len(ls))
		}
		return nil
	})
	e.Step("others-work", func() error {
		ida, idb := shared.a.id(), shared.b.id()
		for _, t := range []string{"memory_read_graph", "everything_echo"} {
			if _, isErr, err := shared.a.call(bg, t, map[string]any{"message": "f15"}); err != nil || isErr {
				return fmt.Errorf("%s: err=%v isError=%v", t, err, isErr)
			}
		}
		if shared.a.id() != ida || shared.b.id() != idb {
			return errors.New("session IDs changed")
		}
		return nil
	})
}

// --- F16

type F16 struct{ base }

var _ = experiment.Register(&F16{reg("F16", "n-sessions", "session",
	"With N client sessions, each perClient stdio server has N more processes. The counts go back at the end.")})

func (x *F16) Run(e *experiment.E) {
	if !need(e, shared.a != nil && shared.procMem > 0, "the sessions and counts (F3)") {
		return
	}
	const n = 5
	readMem := func(tag string) {
		runtime.GC()
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		r, _ := shared.st.Stdio.Exec(bg, "free -m | head -2 | tail -1", time.Minute)
		e.Log("%s: heap_inuse_kb=%d goroutines=%d vm: %s", tag, ms.HeapInuse/1024, runtime.NumGoroutine(), strings.Join(strings.Fields(r.Stdout), " "))
	}
	e.Step("baseline", func() error {
		readMem("baseline")
		return nil
	})
	var cs []*client
	e.Step("open", func() error {
		for i := 1; i <= n; i++ {
			c, err := connect(bg, fmt.Sprintf("N%d", i), shared.st.URL, false, "")
			if err != nil {
				return err
			}
			cs = append(cs, c)
			d, ok := waitFull(c)
			if !ok {
				return fmt.Errorf("session %d: no full tool list", i)
			}
			nm, _ := stdioCount(patMem)
			ne, _ := stdioCount(patEv)
			e.Log("session %d: full tool list after %d ms, memory=%d everything-stdio=%d", i, d.Milliseconds(), nm, ne)
			if nm != shared.procMem+i || ne != shared.procEv+i {
				return fmt.Errorf("session %d: counts memory=%d everything-stdio=%d", i, nm, ne)
			}
		}
		readMem("open")
		return nil
	})
	e.Step("close", func() error {
		t := time.Now()
		for _, c := range cs {
			c.close()
		}
		ok := waitFor(10*time.Second, func() bool {
			nm, _ := stdioCount(patMem)
			ne, _ := stdioCount(patEv)
			return nm == shared.procMem && ne == shared.procEv
		})
		e.Log("counts back after %d ms", time.Since(t).Milliseconds())
		if !ok {
			return errors.New("the counts did not come back in 10 s")
		}
		return nil
	})
	e.Step("after", func() error { readMem("after"); return nil })
	e.Step("others-work", func() error {
		_, isErr, err := shared.a.call(bg, "evstdio_echo", map[string]any{"message": "f16"})
		if err != nil || isErr {
			return fmt.Errorf("err=%v isError=%v", err, isErr)
		}
		return nil
	})
}

// --- F17, F18

func listChanges(c *client, mark int) string {
	return fmt.Sprintf("tools=%d prompts=%d resources=%d", len(c.since(mark, "tools_changed")), len(c.since(mark, "prompts_changed")), len(c.since(mark, "resources_changed")))
}

func gotAllChanges(c *client, mark int) bool {
	return len(c.since(mark, "tools_changed")) > 0 && len(c.since(mark, "prompts_changed")) > 0 && len(c.since(mark, "resources_changed")) > 0
}

// killRestart is the common part of F17 and F18.
func killRestart(e *experiment.E, dead, other, deadTool, otherTool string, kill func() error, dead2 func(c *client) string, back func() error) {
	a, b := shared.a, shared.b
	agg := shared.st.Agg
	la, err := snapshot(a)
	if err != nil {
		e.Step("snapshot", func() error { return err })
		return
	}
	lb, _ := snapshot(b)
	agg.Hold(dead)
	defer agg.Release(dead)
	ma, mb := a.mark(), b.mark()
	if e.Step("kill", kill) != nil {
		return
	}
	complete := true
	e.Step("see-dead", func() error {
		end := time.Now().Add(10 * time.Second)
		for dead2(a) != "dead" || dead2(b) != "dead" {
			if time.Now().After(end) {
				return errors.New("death not seen in 10 s")
			}
			time.Sleep(100 * time.Millisecond)
		}
		time.Sleep(2 * time.Second)
		e.Log("list_changed after the death: A %s; B %s", listChanges(a, ma), listChanges(b, mb))
		if !gotAllChanges(a, ma) || !gotAllChanges(b, mb) {
			complete = false
		}
		return nil
	})
	e.Step("lists", func() error {
		for _, p := range []struct {
			c      *client
			before lists
		}{{a, la}, {b, lb}} {
			now, err := snapshot(p.c)
			if err != nil {
				return err
			}
			if !now.equal(p.before.without(dead)) {
				return fmt.Errorf("%s: lists %v, want %v", p.c.name, now, p.before.without(dead))
			}
		}
		return nil
	})
	e.Step("call-dead", func() error {
		check := func(what, text string) error {
			e.Log("%s: %s", what, trunc(text, 160))
			if !strings.Contains(text, dead) {
				return fmt.Errorf("%s: the error does not name the server", what)
			}
			return nil
		}
		t, isErr, err := a.call(bg, deadTool, map[string]any{"message": "x"})
		if err == nil && !isErr {
			return errors.New("the tool call worked")
		}
		if err != nil {
			t = err.Error()
		}
		if e := check("tool", t); e != nil {
			return e
		}
		_, err = a.prompt(bg, dead+"_args-prompt", map[string]string{"city": "x"})
		if err == nil {
			return errors.New("the prompt worked")
		}
		if e := check("prompt", err.Error()); e != nil {
			return e
		}
		_, err = a.cs.Complete(bg, &mcp.CompleteParams{Ref: &mcp.CompleteReference{Type: "ref/prompt", Name: dead + "_completable-prompt"}, Argument: mcp.CompleteParamsArgument{Name: "department", Value: "E"}})
		if err == nil {
			return errors.New("the completion worked")
		}
		return check("completion", err.Error())
	})
	e.Step("other-works", func() error {
		_, isErr, err := a.call(bg, otherTool, map[string]any{"message": "other"})
		if err != nil || isErr {
			return fmt.Errorf("err=%v isError=%v", err, isErr)
		}
		return nil
	})
	ma, mb = a.mark(), b.mark()
	agg.Release(dead)
	t1 := time.Now()
	e.Step("back", func() error {
		ok := waitFor(30*time.Second, func() bool {
			na, err1 := snapshot(a)
			nb, err2 := snapshot(b)
			return err1 == nil && err2 == nil && na.equal(la) && nb.equal(lb)
		})
		if !ok {
			return errors.New("the lists did not come back in 30 s")
		}
		e.Log("lists back after %d ms", time.Since(t1).Milliseconds())
		time.Sleep(2 * time.Second)
		e.Log("list_changed after the restart: A %s; B %s", listChanges(a, ma), listChanges(b, mb))
		if !gotAllChanges(a, ma) || !gotAllChanges(b, mb) {
			complete = false
		}
		return back()
	})
	e.Step("same-sessions", func() error {
		_, isErr, err := a.call(bg, deadTool, map[string]any{"message": "again"})
		if err != nil || isErr {
			return fmt.Errorf("err=%v isError=%v", err, isErr)
		}
		return nil
	})
	if !complete {
		e.Partial("list-changed", "a client did not get the three list_changed notifications at the death or at the restart")
	}
}

type F17 struct{ base }

var _ = experiment.Register(&F17{reg("F17", "kill-restart-http", "failure",
	"Kill and restart of the HTTP server: its items leave and come back in each client session, with list_changed.")})

func (x *F17) Run(e *experiment.E) {
	if !need(e, shared.a != nil, "the sessions (F3)") {
		return
	}
	agg := shared.st.Agg
	killRestart(e, "everything", "evstdio", "everything_echo", "evstdio_echo",
		func() error {
			v := shared.st.HTTP
			if r, err := v.Exec(bg, "pgrep -f mcp-server-everything", time.Minute); err != nil || r.Code != 0 {
				return errors.New("control: no server process before the kill")
			}
			if _, err := v.Exec(bg, "pkill -9 -f mcp-server-everything", time.Minute); err != nil {
				return err
			}
			time.Sleep(300 * time.Millisecond)
			if r, err := v.Exec(bg, "pgrep -f mcp-server-everything", time.Minute); err != nil || r.Code == 0 {
				return errors.New("a server process is still alive after the kill")
			}
			return nil
		},
		func(*client) string { return agg.ServerState("", "everything") },
		func() error { return nil })
}

type F18 struct{ base }

var _ = experiment.Register(&F18{reg("F18", "kill-restart-stdio", "failure",
	"Kill and restart of the stdio processes of a server: each client session gets its own restart.")})

func (x *F18) Run(e *experiment.E) {
	if !need(e, shared.a != nil && shared.st.Agg.ServerState("", "everything") == "up", "the sessions and a live everything server (F17)") {
		return
	}
	agg := shared.st.Agg
	var old [2]uint32
	killRestart(e, "evstdio", "everything", "evstdio_echo", "everything_echo",
		func() error {
			for i, c := range []*client{shared.a, shared.b} {
				old[i] = agg.PID(c.id(), "evstdio")
				if old[i] == 0 || !pidAlive(old[i]) {
					return fmt.Errorf("control: process %d of %s is not alive", old[i], c.name)
				}
			}
			shared.st.Stdio.Exec(bg, fmt.Sprintf("kill -9 %d %d", old[0], old[1]), time.Minute) //nolint:errcheck // checked below
			time.Sleep(300 * time.Millisecond)
			if pidAlive(old[0]) || pidAlive(old[1]) {
				return errors.New("a process is alive after the kill")
			}
			if p := agg.PID("", "evshared"); p == 0 || !pidAlive(p) {
				return errors.New("the evshared process died")
			}
			return nil
		},
		func(c *client) string { return agg.ServerState(c.id(), "evstdio") },
		func() error {
			for i, c := range []*client{shared.a, shared.b} {
				p := agg.PID(c.id(), "evstdio")
				if p == 0 || p == old[i] {
					return fmt.Errorf("%s: pid %d, old %d", c.name, p, old[i])
				}
			}
			ne, _ := stdioCount(patEv)
			if ne != shared.procEv {
				return fmt.Errorf("everything-stdio count %d, want %d", ne, shared.procEv)
			}
			return nil
		})
}

// --- F19

type F19 struct{ base }

var _ = experiment.Register(&F19{reg("F19", "protocol-2026-on-url", "protocol",
	"A client session that asks for protocol 2026-07-28 on the URL of the aggregator.")})

func (x *F19) Run(e *experiment.E) {
	if !need(e, shared.a != nil, "the aggregator (F3)") {
		return
	}
	var d *client
	if e.Step("connect", func() (err error) {
		d, err = connect(bg, "D", shared.st.URL, false, "2026-07-28")
		if err != nil {
			e.Log("connect with 2026-07-28 failed: %v", err)
			return err
		}
		e.Log("protocol of the session: %s", d.protocol())
		return nil
	}) != nil {
		return
	}
	defer d.close()
	e.Step("features", func() error {
		if _, ok := waitFull(d); !ok {
			return errors.New("no full tool list")
		}
		if _, err := d.prompts(bg); err != nil {
			return err
		}
		if _, isErr, err := d.call(bg, "everything_echo", map[string]any{"message": "f19"}); err != nil || isErr {
			return fmt.Errorf("echo: err=%v isError=%v", err, isErr)
		}
		return nil
	})
	if d.protocol() != "2026-07-28" {
		e.Partial("protocol", "the session negotiated "+d.protocol()+", not 2026-07-28 (a stateful Go SDK server cannot serve it)")
		return
	}
	e.Step("subscribe", func() error {
		m := d.mark()
		if err := d.cs.Subscribe(bg, &mcp.SubscribeParams{URI: shared.resA}); err != nil {
			e.Log("subscribe failed: %v", err)
			return nil
		}
		d.call(bg, "everything_trigger-resource-update", map[string]any{"uri": strings.TrimPrefix(shared.resA, "boiste://everything/")}) //nolint:errcheck // observation
		time.Sleep(3 * time.Second)
		e.Log("D got %d resources/updated (observation)", len(d.since(m, "updated")))
		return nil
	})
}

// --- F20

type F20 struct{ base }

var _ = experiment.Register(&F20{reg("F20", "no-leak-in-results", "leak",
	"Scan of the results dir for test values and personal paths. A planted control must be found first.")})

func (x *F20) Teardown(e *experiment.E) {
	for _, c := range []*client{shared.a, shared.b} {
		if c != nil {
			c.close()
		}
	}
	if shared.stopHTTP != nil {
		shared.stopHTTP()
	}
	shared.st.Down(bg)
	x.base.Teardown(e)
}

var _ = aggregator.CallLimit

func (x *F20) Run(e *experiment.E) {
	dir := "results"
	for i, a := range os.Args {
		if (a == "--results" || a == "-results") && i+1 < len(os.Args) {
			dir = os.Args[i+1]
		} else if v, ok := strings.CutPrefix(a, "--results="); ok {
			dir = v
		}
	}
	home, _ := os.UserHomeDir()
	pats := []string{`lbsec-[a-z]+-[0-9a-f]{20}`, `/var/folders/`, `/private/var/folders/`}
	if home != "" {
		pats = append(pats, regexp.QuoteMeta(home)+"/")
	}
	re := regexp.MustCompile(strings.Join(pats, "|"))
	scan := func() (hits []string, err error) {
		err = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := os.ReadFile(p)
			if err == nil && re.Match(b) {
				hits = append(hits, p)
			}
			return err
		})
		return
	}
	e.Step("scan-finds-control", func() error {
		p := filepath.Join(dir, ".lb-control")
		for _, content := range []string{"lbsec-control-" + randHex(10), home + "/x"} {
			if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
				return err
			}
			hits, err := scan()
			os.Remove(p)
			if err != nil || len(hits) == 0 {
				return errors.New("the planted control was not found: the scan is broken")
			}
		}
		return nil
	})
	e.Step("scan-results", func() error {
		hits, err := scan()
		if err != nil {
			return err
		}
		if len(hits) > 0 {
			return fmt.Errorf("test value or personal path in %d result files", len(hits))
		}
		return nil
	})
}
