package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"la-boiste/experimentations/mcpagg/internal/aggregator"
	"la-boiste/experimentations/mcpagg/internal/stack"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	experiment "la-boiste/experimentations/sdk"
)

func ctx30() (context.Context, context.CancelFunc) { return context.WithTimeout(bg, 30*time.Second) }

// --- A1: stdio through the msb SDK.

type A1 struct{ base }

var _ = experiment.Register(&A1{reg("A1", "stdio-via-sdk", "stdio",
	"Start mcp-server-memory with ExecStream of the msb SDK and speak MCP on its pipes. The image has no socat.")})

func (x *A1) Run(e *experiment.E) {
	if e.Step("start-vms", func() error { return ensureStack(e) }) != nil {
		return
	}
	v := shared.st.Stdio
	e.Step("no-socat", func() error {
		r, err := v.Exec(bg, "which socat", time.Minute)
		if err != nil {
			return err
		}
		if r.Code == 0 {
			return errors.New("socat is in the image")
		}
		c, err := v.Exec(bg, "which node", time.Minute)
		if err != nil || c.Code != 0 {
			return errors.New("control failed: which node does not work")
		}
		return nil
	})
	var p aggregator.StdioProc
	var cs *mcp.ClientSession
	e.Step("start-and-initialize", func() (err error) {
		cs, err = p.Start(bg, e.Log, v.Sandbox(), "mcp-server-memory")
		if err != nil {
			return err
		}
		r := cs.InitializeResult()
		e.Log("server=%s version=%s protocol=%s pid=%d", r.ServerInfo.Name, r.ServerInfo.Version, r.ProtocolVersion, p.PID())
		return nil
	})
	if cs == nil {
		return
	}
	e.Step("tools-list", func() error {
		c := &client{cs: cs}
		names, err := c.tools(bg)
		if err != nil {
			return err
		}
		e.Log("tools=%d names=%v", len(names), names)
		if len(names) == 0 {
			return errors.New("empty list")
		}
		shared.nMemory = len(names)
		return nil
	})
	e.Step("stop", func() error { cs.Close(); p.Stop(); return nil })
}

// --- A2: HTTP server in its VM.

type A2 struct{ base }

var _ = experiment.Register(&A2{reg("A2", "http-backend", "http",
	"Start mcp-server-everything streamableHttp in its VM and speak MCP on the published port.")})

func (x *A2) Run(e *experiment.E) {
	if !need(e, shared.st != nil, "the VMs (A1)") {
		return
	}
	cmd, args := stack.HTTPServerCmd()
	b := aggregator.NewHTTP(e.Log, "everything", shared.st.HTTP.Sandbox(), shared.st.HTTPPort, cmd, args...)
	var cs *mcp.ClientSession
	e.Step("start-and-initialize", func() (err error) {
		var waited time.Duration
		cs, err = b.StartTimed(bg, &waited)
		if err != nil {
			return err
		}
		r := cs.InitializeResult()
		e.Log("server=%s version=%s protocol=%s wait_ms=%d pid=%d", r.ServerInfo.Name, r.ServerInfo.Version, r.ProtocolVersion, waited.Milliseconds(), b.PID())
		return nil
	})
	if cs == nil {
		return
	}
	e.Step("tools-list", func() error {
		names, err := (&client{cs: cs}).tools(bg)
		if err != nil {
			return err
		}
		e.Log("tools=%d names=%v", len(names), names)
		if len(names) == 0 {
			return errors.New("empty list")
		}
		shared.nEverything = len(names)
		return nil
	})
	e.Step("stop", func() error { cs.Close(); b.Stop(); time.Sleep(time.Second); return nil })
}

// --- A3: one URL.

type A3 struct{ base }

var _ = experiment.Register(&A3{reg("A3", "one-url", "agg",
	"The aggregator serves both servers on one URL. A client lists the tools: each name has its prefix, no duplicate, count equals A1 plus A2.")})

func (x *A3) Run(e *experiment.E) {
	if !need(e, shared.nMemory > 0 && shared.nEverything > 0, "A1 and A2") {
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
		ctx, cancel := ctx30()
		defer cancel()
		shared.cli, err = connectURL(ctx, shared.st.URL)
		if err != nil {
			return err
		}
		shared.sessionID = shared.cli.id()
		e.Log("session id=%s", shared.sessionID)
		return nil
	}) != nil {
		return
	}
	e.Step("list", func() error {
		names, err := shared.cli.tools(bg)
		if err != nil {
			return err
		}
		shared.allNamesA3 = names
		mem, ev := withPrefix(names, "memory_"), withPrefix(names, "everything_")
		e.Log("tools=%d memory=%d everything=%d", len(names), len(mem), len(ev))
		for _, n := range names {
			if !strings.HasPrefix(n, "memory_") && !strings.HasPrefix(n, "everything_") {
				return fmt.Errorf("name without prefix: %s", n)
			}
		}
		if len(slices.Compact(slices.Clone(names))) != len(names) {
			return errors.New("duplicate name")
		}
		if len(mem) != shared.nMemory || len(ev) != shared.nEverything {
			return fmt.Errorf("counts: memory %d want %d, everything %d want %d", len(mem), shared.nMemory, len(ev), shared.nEverything)
		}
		return nil
	})
}

// --- A4: one call to each server.

type A4 struct{ base }

var _ = experiment.Register(&A4{reg("A4", "call-each", "agg",
	"Call one tool of each server through the aggregator. Both results are correct.")})

func (x *A4) Run(e *experiment.E) {
	if !need(e, shared.cli != nil, "the client (A3)") {
		return
	}
	e.Step("memory-write", func() error {
		t, isErr, err := shared.cli.call(bg, "memory_create_entities", map[string]any{"entities": []map[string]any{
			{"name": "lb-ag-entity", "entityType": "test", "observations": []string{"lb-ag-obs"}}}})
		if err != nil || isErr {
			return fmt.Errorf("err=%v isError=%v %s", err, isErr, trunc(t, 200))
		}
		return nil
	})
	e.Step("memory-read", func() error {
		t, isErr, err := shared.cli.call(bg, "memory_read_graph", map[string]any{})
		if err != nil || isErr {
			return fmt.Errorf("err=%v isError=%v %s", err, isErr, trunc(t, 200))
		}
		if !strings.Contains(t, "lb-ag-entity") || !strings.Contains(t, "lb-ag-obs") {
			return fmt.Errorf("graph without the entity: %s", trunc(t, 200))
		}
		return nil
	})
	e.Step("echo", func() error {
		msg := "lb-ag-echo-" + randHex(4)
		t, isErr, err := shared.cli.call(bg, "everything_echo", map[string]any{"message": msg})
		if err != nil || isErr || !strings.Contains(t, msg) {
			return fmt.Errorf("err=%v isError=%v %s", err, isErr, trunc(t, 200))
		}
		return nil
	})
}

// --- A5..A8: kill and restart.

// killAndSee is the common part of A5 and A7.
func killAndSee(e *experiment.E, dead, other, deadTool, otherTool string, otherArgs map[string]any, kill func() error) {
	agg := shared.st.Agg
	agg.Hold(dead)
	t0 := time.Now()
	if e.Step("kill", kill) != nil {
		return
	}
	var changed bool
	e.Step("see-dead", func() error {
		end := time.Now().Add(10 * time.Second)
		for agg.State(dead) != "dead" {
			if time.Now().After(end) {
				return errors.New("the aggregator did not see the death in 10 s")
			}
			time.Sleep(50 * time.Millisecond)
		}
		e.Log("dead seen after %d ms", time.Since(t0).Milliseconds())
		var t time.Time
		if t, changed = shared.cli.waitChange(t0, 2*time.Second); changed {
			e.Log("list_changed after %d ms", t.Sub(t0).Milliseconds())
		} else {
			e.Log("no list_changed received in 2 s")
		}
		return nil
	})
	e.Step("list", func() error {
		names, err := shared.cli.tools(bg)
		if err != nil {
			return err
		}
		if len(withPrefix(names, dead+"_")) != 0 {
			return fmt.Errorf("%d tools of the dead server stay", len(withPrefix(names, dead+"_")))
		}
		if len(withPrefix(names, other+"_")) != len(withPrefix(shared.allNamesA3, other+"_")) {
			return errors.New("tools of the other server are missing")
		}
		return nil
	})
	e.Step("call-dead", func() error {
		t, isErr, err := shared.cli.call(bg, deadTool, map[string]any{"message": "x"})
		kind := "tool error"
		text := t
		if err != nil {
			kind, text = "protocol error", err.Error()
		} else if !isErr {
			kind = "ok"
		}
		e.Log("call to the dead server: %s: %s", kind, trunc(text, 200))
		if kind == "ok" || !strings.Contains(strings.TrimPrefix(text, deadTool), dead) {
			return fmt.Errorf("answer does not name the server: %s %s", kind, trunc(text, 100))
		}
		return nil
	})
	e.Step("other-works", func() error {
		t, isErr, err := shared.cli.call(bg, otherTool, otherArgs)
		if err != nil || isErr {
			return fmt.Errorf("err=%v isError=%v %s", err, isErr, trunc(t, 100))
		}
		return nil
	})
	e.Step("aggregator-alive", func() error {
		if shared.cli.id() != shared.sessionID {
			return errors.New("session changed")
		}
		return nil
	})
	if !changed {
		e.Partial("list-changed", "the client got no list_changed notification after the death")
	}
}

// restartAndSee is the common part of A6 and A8.
func restartAndSee(e *experiment.E, name string, call func() error) {
	agg := shared.st.Agg
	t0 := time.Now()
	agg.Release(name)
	want := len(withPrefix(shared.allNamesA3, name+"_"))
	e.Step("tools-back", func() error {
		end := time.Now().Add(30 * time.Second)
		for {
			names, err := shared.cli.tools(bg)
			if err == nil && len(withPrefix(names, name+"_")) == want {
				break
			}
			if time.Now().After(end) {
				return errors.New("the tools did not come back in 30 s")
			}
			time.Sleep(200 * time.Millisecond)
		}
		e.Log("tools back after %d ms", time.Since(t0).Milliseconds())
		if t, ok := shared.cli.waitChange(t0, 2*time.Second); ok {
			e.Log("list_changed after %d ms", t.Sub(t0).Milliseconds())
		} else {
			e.Log("no list_changed in 2 s after the restart")
			e.Partial("list-changed", "no list_changed notification after the restart")
		}
		return nil
	})
	e.Step("same-session", func() error {
		if shared.cli.id() != shared.sessionID {
			return errors.New("session changed")
		}
		return nil
	})
	e.Step("call-works", call)
}

type A5 struct{ base }

var _ = experiment.Register(&A5{reg("A5", "kill-stdio", "agg",
	"Kill the stdio server in its VM. The aggregator lives, its tools leave the list, a call names the server, the other server works.")})

func (x *A5) Run(e *experiment.E) {
	if !need(e, shared.cli != nil, "the client (A3)") {
		return
	}
	killAndSee(e, "memory", "everything", "memory_read_graph", "everything_echo", map[string]any{"message": "a5"}, func() error {
		pid := shared.st.Agg.PID("memory")
		shared.memoryPID = pid
		v := shared.st.Stdio
		if r, err := v.Exec(bg, fmt.Sprintf("kill -0 %d", pid), time.Minute); err != nil || r.Code != 0 {
			return fmt.Errorf("control: process %d is not alive before the kill", pid)
		}
		if _, err := v.Exec(bg, fmt.Sprintf("kill -9 %d", pid), time.Minute); err != nil {
			return err
		}
		time.Sleep(300 * time.Millisecond)
		if r, err := v.Exec(bg, fmt.Sprintf("kill -0 %d", pid), time.Minute); err != nil || r.Code == 0 {
			return fmt.Errorf("process %d is still alive after the kill", pid)
		}
		return nil
	})
}

type A6 struct{ base }

var _ = experiment.Register(&A6{reg("A6", "restart-stdio", "agg",
	"The aggregator restarts the stdio server. The tools come back in the same client session.")})

func (x *A6) Run(e *experiment.E) {
	if !need(e, shared.memoryPID != 0, "A5") {
		return
	}
	restartAndSee(e, "memory", func() error {
		t, isErr, err := shared.cli.call(bg, "memory_read_graph", map[string]any{})
		if err != nil || isErr {
			return fmt.Errorf("err=%v isError=%v %s", err, isErr, trunc(t, 100))
		}
		e.Log("new pid=%d old pid=%d; graph still holds the entity: %v", shared.st.Agg.PID("memory"), shared.memoryPID, strings.Contains(t, "lb-ag-entity"))
		if shared.st.Agg.PID("memory") == shared.memoryPID {
			return errors.New("same PID: no new process")
		}
		return nil
	})
}

type A7 struct{ base }

var _ = experiment.Register(&A7{reg("A7", "kill-http", "agg",
	"Kill the HTTP server in its VM. Same checks as A5, with the roles swapped.")})

func (x *A7) Run(e *experiment.E) {
	if !need(e, shared.cli != nil && shared.st.Agg.State("memory") == "up", "a client and a live memory server (A6)") {
		return
	}
	killAndSee(e, "everything", "memory", "everything_echo", "memory_read_graph", map[string]any{}, func() error {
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
	})
}

type A8 struct{ base }

var _ = experiment.Register(&A8{reg("A8", "restart-http", "agg",
	"The aggregator restarts the HTTP server. The tools come back in the same client session.")})

func (x *A8) Run(e *experiment.E) {
	if !need(e, shared.cli != nil && shared.st.Agg.State("everything") == "dead", "A7") {
		return
	}
	restartAndSee(e, "everything", func() error {
		msg := "lb-ag-echo-" + randHex(4)
		t, isErr, err := shared.cli.call(bg, "everything_echo", map[string]any{"message": msg})
		if err != nil || isErr || !strings.Contains(t, msg) {
			return fmt.Errorf("err=%v isError=%v %s", err, isErr, trunc(t, 100))
		}
		return nil
	})
}

// --- A9: secret to a stdio process.

type A9 struct{ base }

var _ = experiment.Register(&A9{reg("A9", "secret-to-stdio-process", "secret",
	"A process that the msb SDK starts with ExecStream gets the placeholder of a sandbox secret. The VM holds no real value.")})

func (x *A9) Run(e *experiment.E) {
	if !need(e, shared.st != nil && shared.st.Agg != nil && shared.st.Agg.State("memory") == "up", "a live memory server (A6)") {
		return
	}
	st := shared.st
	e.Step("vm-holds-placeholder", func() error {
		if st.Placeholder == "" || st.Placeholder == shared.secret {
			return fmt.Errorf("placeholder %q", mask(st.Placeholder))
		}
		e.Log("placeholder: %s", st.Placeholder)
		return nil
	})
	e.Step("get-env", func() error {
		var p aggregator.StdioProc
		cs, err := p.Start(bg, e.Log, st.Stdio.Sandbox(), "env", "GET_ENV_INCLUDE_SECRETS=1", "mcp-server-everything", "stdio")
		if err != nil {
			return err
		}
		defer func() { cs.Close(); p.Stop() }()
		c := &client{cs: cs}
		t, isErr, err := c.call(bg, "get-env", map[string]any{})
		if err != nil || isErr {
			return fmt.Errorf("get-env: err=%v isError=%v %s", err, isErr, mask(trunc(t, 200)))
		}
		if !strings.Contains(t, `"GET_ENV_INCLUDE_SECRETS": "1"`) && !strings.Contains(t, `"GET_ENV_INCLUDE_SECRETS":"1"`) {
			return errors.New("control failed: GET_ENV_INCLUDE_SECRETS is not 1 in the result")
		}
		if strings.Contains(t, shared.secret) {
			return errors.New("the process holds the real value")
		}
		if !strings.Contains(t, st.Placeholder) {
			return fmt.Errorf("API_TOKEN is not the placeholder in: %s", mask(trunc(t, 300)))
		}
		return nil
	})
	e.Step("memory-process-env", func() error {
		pid := st.Agg.PID("memory")
		r, err := st.Stdio.Exec(bg, fmt.Sprintf("tr '\\0' '\\n' < /proc/%d/environ | grep '^%s='", pid, stack.SecretVar), time.Minute)
		if err != nil {
			return err
		}
		got := strings.TrimPrefix(strings.TrimSpace(r.Stdout), stack.SecretVar+"=")
		e.Log("value in the env of the memory process: %s", mask(got))
		if got != st.Placeholder {
			return errors.New("the memory process does not hold the placeholder")
		}
		return nil
	})
	e.Step("no-real-value-in-env", func() error {
		found, err := scanProcesses(e, st.Stdio, shared.secret, base64.StdEncoding.EncodeToString([]byte(shared.secret)))
		if err != nil {
			return err
		}
		for n, f := range found {
			if f {
				return fmt.Errorf("a process holds a form of the real value (%d chars)", len(n))
			}
		}
		return nil
	})
}

// --- A10: call limit.

type A10 struct{ base }

var _ = experiment.Register(&A10{reg("A10", "call-limit", "agg",
	"A call longer than the aggregator limit gives an error that names the server. The session stays alive.")})

func (x *A10) Run(e *experiment.E) {
	if !need(e, shared.cli != nil && shared.st.Agg.State("everything") == "up", "a live everything server (A8)") {
		return
	}
	e.Step("long-call", func() error {
		t0 := time.Now()
		t, isErr, err := shared.cli.call(bg, "everything_trigger-long-running-operation", map[string]any{"duration": 10, "steps": 5})
		d := time.Since(t0)
		text := t
		if err != nil {
			text = err.Error()
		}
		e.Log("answer after %d ms: isError=%v err=%v text=%s", d.Milliseconds(), isErr, err != nil, trunc(text, 200))
		if err == nil && !isErr {
			return errors.New("the call succeeded: no limit")
		}
		if !strings.Contains(text, "everything") {
			return errors.New("the error does not name the server")
		}
		if d >= 10*time.Second {
			return fmt.Errorf("the limit did not apply: %s", d)
		}
		return nil
	})
	e.Step("session-alive", func() error {
		t, isErr, err := shared.cli.call(bg, "everything_echo", map[string]any{"message": "a10"})
		if err != nil || isErr {
			return fmt.Errorf("err=%v isError=%v %s", err, isErr, trunc(t, 100))
		}
		if shared.cli.id() != shared.sessionID {
			return errors.New("session changed")
		}
		return nil
	})
}

// --- A11..A14: resources.

const evPrefix = "boiste://everything/"

func directClient(ctx context.Context) (*client, error) {
	return connectURL(ctx, fmt.Sprintf("http://127.0.0.1:%d/mcp", shared.st.HTTPPort))
}

type A11 struct{ base }

var _ = experiment.Register(&A11{reg("A11", "resources-list", "res",
	"The aggregator lists the resources and the templates of the server that has them, with the prefix boiste://<server>/. The lists equal the lists of a direct session.")})

func (x *A11) Run(e *experiment.E) {
	if !need(e, shared.cli != nil && shared.st.Agg.State("everything") == "up", "a client and a live everything server (A8)") {
		return
	}
	e.Step("capabilities", func() error {
		e.Log("both backends are expected to declare resources: memory has memory://knowledge-graph")
		return nil
	})
	var direct *client
	var dres, dtpl []string
	e.Step("list", func() error {
		res, tpl, err := shared.cli.resources(bg)
		if err != nil {
			return err
		}
		e.Log("through the URL: resources=%d templates=%d", len(res), len(tpl))
		e.Log("resources: %v", res)
		e.Log("templates: %v", tpl)
		for _, u := range append(slices.Clone(res), tpl...) {
			if !strings.HasPrefix(u, evPrefix) && !strings.HasPrefix(u, "boiste://memory/") {
				return fmt.Errorf("URI without the prefix: %s", u)
			}
		}
		if !slices.Contains(res, "boiste://memory/memory://knowledge-graph") {
			return errors.New("the resource of the memory server is missing")
		}
		if len(slices.Compact(slices.Clone(res))) != len(res) {
			return errors.New("duplicate URI")
		}
		shared.resA11, shared.tplA11 = res, tpl
		for _, u := range res {
			if strings.HasPrefix(u, evPrefix+"demo://resource/static/document/") && shared.staticURI == "" {
				shared.staticURI = u
			}
		}
		if shared.staticURI == "" {
			return errors.New("no static document resource")
		}
		return nil
	})
	e.Step("direct-list", func() (err error) {
		if direct, err = directClient(bg); err != nil {
			return err
		}
		defer direct.cs.Close()
		if dres, dtpl, err = direct.resources(bg); err != nil {
			return err
		}
		e.Log("direct session: resources=%d templates=%d", len(dres), len(dtpl))
		strip := func(l []string) []string {
			var o []string
			for _, u := range l {
				if strings.HasPrefix(u, evPrefix) {
					o = append(o, strings.TrimPrefix(u, evPrefix))
				}
			}
			slices.Sort(o)
			return o
		}
		if !slices.Equal(strip(shared.resA11), dres) || !slices.Equal(strip(shared.tplA11), dtpl) {
			return errors.New("the lists through the URL differ from the direct lists")
		}
		return nil
	})
}

type A12 struct{ base }

var _ = experiment.Register(&A12{reg("A12", "resources-read", "res",
	"A read through a prefixed URI gives the content of the original resource, with the prefixed URI in the answer.")})

func (x *A12) Run(e *experiment.E) {
	if !need(e, shared.staticURI != "", "the resource list (A11)") {
		return
	}
	var direct *client
	if e.Step("open-direct", func() (err error) { direct, err = directClient(bg); return }) != nil {
		return
	}
	defer direct.cs.Close()
	check := func(uri string) error {
		t, uris, err := shared.cli.read(bg, uri)
		if err != nil {
			return err
		}
		dt, _, err := direct.read(bg, strings.TrimPrefix(uri, evPrefix))
		if err != nil {
			return fmt.Errorf("direct read: %w", err)
		}
		e.Log("read %s: %d chars", uri, len(t))
		if uri == shared.staticURI {
			shared.staticText = t
		}
		if t == "" || t != dt {
			return errors.New("text empty or different from the direct read")
		}
		for _, u := range uris {
			if u != uri {
				return fmt.Errorf("contents uri %q is not %q", u, uri)
			}
		}
		return nil
	}
	e.Step("read-static", func() error { return check(shared.staticURI) })
	e.Step("read-template", func() error { return check(evPrefix + "demo://resource/dynamic/text/7") })
	e.Step("read-unknown", func() error {
		_, _, err := shared.cli.read(bg, evPrefix+"demo://resource/static/document/lb-ag-none.md")
		if err == nil {
			return errors.New("no error for an unknown resource")
		}
		e.Log("unknown resource: %v", err)
		return nil
	})
}

type A13 struct{ base }

var _ = experiment.Register(&A13{reg("A13", "resources-subscribe", "res",
	"One client subscribes to a prefixed URI, another does not. An update of the backend reaches only the subscriber, with the prefixed URI.")})

func (x *A13) Run(e *experiment.E) {
	if !need(e, shared.staticURI != "", "the resource list (A11)") {
		return
	}
	var b *client
	e.Step("protocol", func() (err error) {
		if b, err = connectURL(bg, shared.st.URL); err != nil {
			return err
		}
		e.Log("protocol: client A=%s client B=%s", shared.cli.protocol(), b.protocol())
		return nil
	})
	if b == nil {
		return
	}
	defer b.cs.Close()
	t0 := time.Now()
	if err := func() error {
		ctx, cancel := ctx30()
		defer cancel()
		return shared.cli.cs.Subscribe(ctx, &mcp.SubscribeParams{URI: shared.staticURI})
	}(); err != nil {
		e.Log("subscribe error: %v", err)
		e.Partial("subscribe", "the subscription was refused: "+err.Error())
		return
	}
	shared.subscribed = true
	e.Log("subscribed %s", shared.staticURI)
	e.Step("trigger", func() error {
		t, isErr, err := shared.cli.call(bg, "everything_trigger-resource-update", map[string]any{"uri": strings.TrimPrefix(shared.staticURI, evPrefix)})
		if err != nil || isErr {
			return fmt.Errorf("err=%v isError=%v %s", err, isErr, trunc(t, 200))
		}
		return nil
	})
	time.Sleep(3 * time.Second)
	ua, ub := shared.cli.updatesAfter(t0), b.updatesAfter(t0)
	for _, u := range ua {
		e.Log("A got resources/updated after %d ms: %s", u.at.Sub(t0).Milliseconds(), u.uri)
	}
	for _, u := range ub {
		e.Log("B got resources/updated after %d ms: %s", u.at.Sub(t0).Milliseconds(), u.uri)
	}
	e.Step("updated", func() error {
		if len(ub) > 0 {
			return errors.New("B got an update, and it did not subscribe")
		}
		for _, u := range ua {
			if !strings.HasPrefix(u.uri, evPrefix) {
				return fmt.Errorf("A got a URI with no prefix: %s", u.uri)
			}
		}
		return nil
	})
	if len(ua) == 0 {
		e.Partial("update-delivery", "client A got no resources/updated after the trigger (protocol "+shared.cli.protocol()+")")
	}
}

type A14 struct{ base }

var _ = experiment.Register(&A14{reg("A14", "resources-restart", "res",
	"The resources of a dead server leave the list and a read names the server. They come back after the restart.")})

func (x *A14) Run(e *experiment.E) {
	if !need(e, shared.staticURI != "" && shared.st.Agg.State("everything") == "up", "a live everything server and the resource list") {
		return
	}
	agg := shared.st.Agg
	agg.Hold("everything")
	t0 := time.Now()
	v := shared.st.HTTP
	if e.Step("kill", func() error {
		if r, err := v.Exec(bg, "pgrep -f mcp-server-everything", time.Minute); err != nil || r.Code != 0 {
			return errors.New("control: no server process before the kill")
		}
		if _, err := v.Exec(bg, "pkill -9 -f mcp-server-everything", time.Minute); err != nil {
			return err
		}
		end := time.Now().Add(10 * time.Second)
		for agg.State("everything") != "dead" {
			if time.Now().After(end) {
				return errors.New("the death was not seen in 10 s")
			}
			time.Sleep(50 * time.Millisecond)
		}
		return nil
	}) != nil {
		agg.Release("everything")
		return
	}
	e.Step("resources-gone", func() error {
		res, tpl, err := shared.cli.resources(bg)
		if err != nil {
			return err
		}
		for _, u := range append(res, tpl...) {
			if strings.HasPrefix(u, evPrefix) {
				return fmt.Errorf("%s stays in the list", u)
			}
		}
		if t, ok := shared.cli.waitResChange(t0, 2*time.Second); ok {
			e.Log("resources list_changed after %d ms", t.Sub(t0).Milliseconds())
		} else {
			e.Log("no resources list_changed in 2 s")
		}
		return nil
	})
	e.Step("read-dead", func() error {
		_, _, err := shared.cli.read(bg, shared.staticURI)
		if err == nil {
			return errors.New("the read worked")
		}
		e.Log("read of a dead server: %v", err)
		if !strings.Contains(strings.ReplaceAll(err.Error(), shared.staticURI, ""), "everything") {
			return errors.New("the error does not name the server")
		}
		return nil
	})
	t1 := time.Now()
	agg.Release("everything")
	e.Step("resources-back", func() error {
		end := time.Now().Add(30 * time.Second)
		for {
			res, tpl, err := shared.cli.resources(bg)
			if err == nil && len(res) == len(shared.resA11) && len(tpl) == len(shared.tplA11) {
				break
			}
			if time.Now().After(end) {
				return errors.New("the resources did not come back in 30 s")
			}
			time.Sleep(200 * time.Millisecond)
		}
		e.Log("resources back after %d ms", time.Since(t1).Milliseconds())
		if t, ok := shared.cli.waitResChange(t1, 2*time.Second); ok {
			e.Log("resources list_changed after %d ms", t.Sub(t1).Milliseconds())
		} else {
			e.Log("no resources list_changed in 2 s after the restart")
		}
		return nil
	})
	e.Step("read-works", func() error {
		t, _, err := shared.cli.read(bg, shared.staticURI)
		if err != nil || t == "" {
			return fmt.Errorf("read: %v", err)
		}
		if t != shared.staticText {
			return errors.New("the text differs from the text of A12")
		}
		return nil
	})
	if shared.subscribed {
		t2 := time.Now()
		_, _, err := shared.cli.call(bg, "everything_trigger-resource-update", map[string]any{"uri": strings.TrimPrefix(shared.staticURI, evPrefix)})
		time.Sleep(3 * time.Second)
		e.Log("subscription after the restart (observation): trigger err=%v, updates received=%d", err, len(shared.cli.updatesAfter(t2)))
	}
}

// --- A15: no leak in the results. Runs last, and removes everything.

type A15 struct{ base }

var _ = experiment.Register(&A15{reg("A15", "no-leak-in-results", "secret",
	"Scan of the results dir for the real value of the secret and its base64 form. A planted control must be found first.")})

func (x *A15) Teardown(e *experiment.E) {
	if shared.cli != nil {
		shared.cli.cs.Close()
	}
	if shared.st != nil {
		shared.st.Down(bg)
	}
	x.base.Teardown(e)
}

func (x *A15) Run(e *experiment.E) {
	dir := "results"
	for i, a := range os.Args {
		if (a == "--results" || a == "-results") && i+1 < len(os.Args) {
			dir = os.Args[i+1]
		} else if v, ok := strings.CutPrefix(a, "--results="); ok {
			dir = v
		}
	}
	scan := func(needles []string) (hits []string, err error) {
		err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := os.ReadFile(p)
			for _, n := range needles {
				if err == nil && strings.Contains(string(b), n) {
					hits = append(hits, p)
					break
				}
			}
			return err
		})
		return
	}
	e.Step("scan-finds-control", func() error {
		ctl := "lbsec-control-" + randHex(8)
		p := filepath.Join(dir, ".lb-control")
		if err := os.WriteFile(p, []byte(ctl), 0o600); err != nil {
			return err
		}
		defer os.Remove(p)
		if hits, err := scan([]string{ctl}); err != nil || len(hits) == 0 {
			return errors.New("the planted control was not found: the scan is broken")
		}
		return nil
	})
	e.Step("scan-results", func() error {
		var needles []string
		for _, v := range allValues() {
			needles = append(needles, v, base64.StdEncoding.EncodeToString([]byte(v)))
		}
		hits, err := scan(needles)
		if err != nil {
			return err
		}
		if len(hits) > 0 {
			return fmt.Errorf("test value in %d result files", len(hits))
		}
		return nil
	})
}
