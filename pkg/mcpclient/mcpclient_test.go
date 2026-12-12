package mcpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// rpcServer decodes each POST, logs "method@session" (session = Mcp-Session-Id header, empty if none)
// and lets answer write the reply. The returned func gives the log so far.
func rpcServer(t *testing.T, answer func(w http.ResponseWriter, r *http.Request, req request)) (*httptest.Server, func() []string) {
	t.Helper()

	var (
		mu  sync.Mutex
		log []string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("bad request body: %v", err)
		}

		mu.Lock()

		log = append(log, req.Method+"@"+r.Header.Get("Mcp-Session-Id"))
		mu.Unlock()
		answer(w, r, req)
	}))
	t.Cleanup(srv.Close)

	return srv, func() []string {
		mu.Lock()
		defer mu.Unlock()

		return append([]string(nil), log...)
	}
}

func writeResult(w http.ResponseWriter, id int, result string) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"result":%s}`, id, result)
}

// answerHandshake answers initialize (with session s1) and the 202 for notifications; ok is false otherwise.
func answerHandshake(w http.ResponseWriter, req request, session string) bool {
	switch req.Method {
	case "initialize":
		w.Header().Set("Mcp-Session-Id", session)
		writeResult(w, req.ID, `{}`)
	case "notifications/initialized":
		w.WriteHeader(http.StatusAccepted)
	default:
		return false
	}

	return true
}

const toolList = `{"tools":[{"name":"a_ping"},{"name":"b_ping"}]}`

func TestProbe200(t *testing.T) {
	srv, got := rpcServer(t, func(w http.ResponseWriter, r *http.Request, req request) {
		writeResult(w, req.ID, `{}`)
	})
	if err := Probe(srv.URL); err != nil {
		t.Fatal(err)
	}

	if want := []string{"initialize@"}; !reflect.DeepEqual(got(), want) {
		t.Errorf("requests = %v, want %v", got(), want)
	}

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer bad.Close()

	if err := Probe(bad.URL); err == nil {
		t.Error("Probe on HTTP 503: no error")
	}
}

func TestProbeTimeout5s(t *testing.T) {
	release := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select { // never answers: Probe must give up on its own
		case <-r.Context().Done():
		case <-release:
		}
	}))
	defer srv.Close()
	defer close(release) // runs before srv.Close, which waits for the handler

	start := time.Now()
	err := Probe(srv.URL)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("Probe on a silent server: no error")
	}

	if elapsed < 4500*time.Millisecond || elapsed > 6*time.Second {
		t.Errorf("Probe gave up after %v, want about 5 s", elapsed)
	}
}

func TestOpenSendsInitialized(t *testing.T) {
	srv, got := rpcServer(t, func(w http.ResponseWriter, r *http.Request, req request) {
		answerHandshake(w, req, "s1")
	})
	if _, err := Open(context.Background(), srv.URL); err != nil {
		t.Fatal(err)
	}

	want := []string{"initialize@", "notifications/initialized@s1"}
	if !reflect.DeepEqual(got(), want) {
		t.Errorf("requests = %v, want %v", got(), want)
	}
}

func TestSessionHeader(t *testing.T) {
	srv, got := rpcServer(t, func(w http.ResponseWriter, r *http.Request, req request) {
		if !answerHandshake(w, req, "s1") {
			writeResult(w, req.ID, toolList)
		}
	})

	c, err := Open(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.ListTools(context.Background()); err != nil {
		t.Fatal(err)
	}

	want := []string{"initialize@", "notifications/initialized@s1", "tools/list@s1"}
	if !reflect.DeepEqual(got(), want) {
		t.Errorf("requests = %v, want %v", got(), want)
	}
}

func TestToolsJSONAndSSE(t *testing.T) {
	for _, tc := range []struct {
		name  string
		sse   bool
		split bool
	}{{"json", false, false}, {"sse", true, false}, {"sse data on two lines", true, true}} {
		t.Run(tc.name, func(t *testing.T) {
			srv, _ := rpcServer(t, func(w http.ResponseWriter, r *http.Request, req request) {
				if answerHandshake(w, req, "s1") {
					return
				}

				if !tc.sse {
					writeResult(w, req.ID, toolList)
					return
				}
				// A server notification comes first: the client must skip it and take the answer with our id.
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprint(w, "event: message\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/message\"}\n\n")

				if tc.split {
					// One event whose data is spread over two lines: they are joined with a newline.
					fmt.Fprintf(w, "event: message\ndata: {\"jsonrpc\":\"2.0\",\ndata: \"id\":%d,\"result\":%s}\n\n", req.ID, toolList)
					return
				}

				fmt.Fprintf(w, "event: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":%d,\"result\":%s}\n\n", req.ID, toolList)
			})

			c, err := Open(context.Background(), srv.URL)
			if err != nil {
				t.Fatal(err)
			}

			tools, err := c.ListTools(context.Background())
			if err != nil {
				t.Fatal(err)
			}

			if want := []Tool{{Name: "a_ping"}, {Name: "b_ping"}}; !reflect.DeepEqual(tools, want) {
				t.Errorf("ListTools = %v, want %v", tools, want)
			}
		})
	}
}

func TestCallIsErrorFails(t *testing.T) {
	srv, _ := rpcServer(t, func(w http.ResponseWriter, r *http.Request, req request) {
		if answerHandshake(w, req, "s1") {
			return
		}

		switch name, _ := req.Params.(map[string]any)["name"]; name {
		case "ok":
			writeResult(w, req.ID, `{"content":[{"type":"text","text":"pong"}]}`)
		case "boom":
			writeResult(w, req.ID, `{"content":[{"type":"text","text":"nope"}],"isError":true}`)
		default:
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%d,"error":{"code":-32602,"message":"bad params"}}`, req.ID)
		}
	})

	c, err := Open(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	if res, err := c.Call(ctx, "ok", nil); err != nil || !strings.Contains(string(res), "pong") {
		t.Errorf("Call ok: res %s, err %v", res, err)
	}

	if _, err := c.Call(ctx, "boom", map[string]any{"x": 1}); err == nil {
		t.Error("Call with isError: no error")
	}

	if _, err := c.Call(ctx, "rpcerr", nil); err == nil {
		t.Error("Call with JSON-RPC error: no error")
	}
}

// TestListToolsReadOnlyAndRequired: the read-only hint and the required arguments come from the tool's annotations and
// inputSchema. A tool without the hint is not read-only, and an empty required list is no required argument.
func TestListToolsReadOnlyAndRequired(t *testing.T) {
	const list = `{"tools":[
		{"name":"a_read","annotations":{"readOnlyHint":true},"inputSchema":{"type":"object","properties":{}}},
		{"name":"b_read_arg","annotations":{"readOnlyHint":true},"inputSchema":{"type":"object","required":["id"]}},
		{"name":"c_write","annotations":{"readOnlyHint":false},"inputSchema":{"type":"object","required":[]}},
		{"name":"d_plain","inputSchema":{"type":"object","properties":{},"required":[]}}
	]}`

	srv, _ := rpcServer(t, func(w http.ResponseWriter, r *http.Request, req request) {
		if answerHandshake(w, req, "s1") {
			return
		}

		writeResult(w, req.ID, list)
	})

	c, err := Open(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	got, err := c.ListTools(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	want := []Tool{
		{Name: "a_read", ReadOnly: true},
		{Name: "b_read_arg", ReadOnly: true, HasRequired: true},
		{Name: "c_write"},
		{Name: "d_plain"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ListTools = %+v, want %+v", got, want)
	}
}

func TestReinitAfter404(t *testing.T) {
	var mu sync.Mutex

	live := "s1" // the session the server knows; changing it simulates a backend restart
	srv, got := rpcServer(t, func(w http.ResponseWriter, r *http.Request, req request) {
		mu.Lock()
		defer mu.Unlock()

		if answerHandshake(w, req, live) {
			return
		}

		if r.Header.Get("Mcp-Session-Id") != live {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		writeResult(w, req.ID, toolList)
	})

	c, err := Open(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	mu.Lock()
	live = "s2"
	mu.Unlock()

	tools, err := c.ListTools(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if want := []Tool{{Name: "a_ping"}, {Name: "b_ping"}}; !reflect.DeepEqual(tools, want) {
		t.Errorf("ListTools after restart = %v, want %v", tools, want)
	}

	want := []string{
		"initialize@", "notifications/initialized@s1", "tools/list@s1",
		"initialize@", "notifications/initialized@s2", "tools/list@s2",
	}
	if !reflect.DeepEqual(got(), want) {
		t.Errorf("requests = %v, want %v", got(), want)
	}
}
