package cli

import (
	"bytes"
	"context"
	"errors"
	"github.com/axnic/boiste/internal/clirun"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/axnic/boiste/internal/pki/pkitest"
	"github.com/axnic/boiste/internal/store"
	"github.com/axnic/boiste/internal/supervisor"
	"github.com/axnic/boiste/internal/ui"

	"github.com/alecthomas/kong"
)

// testCLI mirrors the root CLI for the commands of this package: Kong parses them and calls Run(app *App).
type testCLI struct {
	Supervisor Supervisor `cmd:""`
	Wake       Wake       `cmd:""`
	Ssh        Ssh        `cmd:""`
}

// swapVar sets *p to v until the test ends.
func swapVar[T any](t *testing.T, p *T, v T) {
	t.Helper()

	old := *p
	*p = v

	t.Cleanup(func() { *p = old })
}

// fakeSeams replaces docker and the executable path, so no real binary is looked for. The supervisor and wake seams
// are swapped by each test.
func fakeSeams(t *testing.T) {
	t.Helper()
	swapVar(t, &dockerLocate, func() (string, error) { return "/fake/docker", nil })
	swapVar(t, &executable, func() (string, error) { return "/opt/boiste/boiste", nil })
}

// hubTestApp is an App with its state, root and mcp.json in a temp dir. host is the hostname the fake Env reports.
func supervisorTestApp(t *testing.T, vars map[string]string, host string) (*clirun.App, *bytes.Buffer) {
	t.Helper()

	env, _, errw := fakeEnv(vars, host)
	env.Stdin = strings.NewReader("")
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	pkitest.WriteCA(t, state)
	app := &clirun.App{Env: env, UI: ui.New(env.Stdout), Paths: store.Paths{
		Root:   dir,
		State:  state,
		MCP:    filepath.Join(dir, "mcp.json"),
		CACert: filepath.Join(store.PKIDir(state), "ca.crt"),
		CAKey:  filepath.Join(store.PKIDir(state), "ca.key"),
	}}

	return app, errw
}

// runWithKong parses args with the test CLI, then runs the selected command with app, as the root will.
func runWithKong(t *testing.T, app *clirun.App, args ...string) error {
	t.Helper()

	var cli testCLI

	parser, err := kong.New(&cli, kong.Name("boiste"))
	if err != nil {
		t.Fatal(err)
	}

	ctx, err := parser.Parse(args)
	if err != nil {
		t.Fatalf("parse %v: %v", args, err)
	}

	return ctx.Run(app)
}

func TestSupervisorRunExitStatus(t *testing.T) {
	fakeSeams(t)
	app, errw := supervisorTestApp(t, nil, "laptop.local")

	swapVar(t, &supervisorRun, func(supervisor.Config) (int, error) { return supervisor.ExitIdle, nil })

	var st clirun.ExitStatusError
	if err := (&SupervisorRun{}).Run(app); !errors.As(err, &st) || st.Code != supervisor.ExitIdle {
		t.Fatalf("idle stop: err = %v, want clirun.ExitStatusError{%d}", err, supervisor.ExitIdle)
	}

	if errw.Len() != 0 {
		t.Errorf("idle stop printed %q, want nothing", errw.String())
	}

	swapVar(t, &supervisorRun, func(supervisor.Config) (int, error) { return 0, nil })

	if err := (&SupervisorRun{}).Run(app); err != nil {
		t.Errorf("clean exit: err = %v, want nil", err)
	}

	// A failure is one timestamped line on stderr, and the exit code 1 without a message.
	boom := errors.New("boom")

	swapVar(t, &supervisorRun, func(supervisor.Config) (int, error) { return 0, boom })

	if err := (&SupervisorRun{}).Run(app); !errors.As(err, &st) || st.Code != 1 {
		t.Errorf("failure: err = %v, want clirun.ExitStatusError{1}", err)
	}

	line, rest, _ := strings.Cut(errw.String(), " ")
	if _, err := time.Parse("2006-01-02T15:04:05-07:00", line); err != nil || rest != "boom\n" {
		t.Errorf("failure line = %q, want a timestamp then boom", errw.String())
	}
}

func TestSupervisorRunWiresTheSupervisor(t *testing.T) {
	fakeSeams(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			w.WriteHeader(http.StatusOK)
			return
		}

		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	app, _ := supervisorTestApp(t, nil, "laptop.local")

	mcp := `{"mcpServers": {
		"time": {"type": "http", "url": "` + srv.URL + `/ok"},
		"docs": {"type": "http", "url": "` + srv.URL + `/ko"},
		"stdio": {"command": "npx"},
		"bad.name": {"type": "http", "url": "` + srv.URL + `/ok"}
	}}`
	if err := os.WriteFile(app.Paths.MCP, []byte(mcp), 0o600); err != nil {
		t.Fatal(err)
	}

	var got supervisor.Config

	swapVar(t, &supervisorRun, func(cfg supervisor.Config) (int, error) { got = cfg; return 0, nil })

	if err := (&SupervisorRun{}).Run(app); err != nil {
		t.Fatal(err)
	}

	if got.State != app.Paths.State || got.IdleMinutes != 30 {
		t.Errorf("State, IdleMinutes = %q, %d; want %q, 30", got.State, got.IdleMinutes, app.Paths.State)
	}

	if got.Logf == nil || got.Forward == nil || got.Start == nil || got.Stop == nil || got.Restart == nil ||
		got.PS == nil || got.InSandbox == nil || got.Probe == nil {
		t.Fatal("a Config function is nil")
	}

	names, err := got.Backends()
	if err != nil || !slices.Equal(names, []string{"docs", "time"}) {
		t.Fatalf("backends = %v, %v; want docs and time, sorted, stdio and bad names dropped", names, err)
	}
}

func TestSupervisorRunIdleMinutes(t *testing.T) {
	fakeSeams(t)

	cases := []struct {
		name string
		env  string
		want int
		bad  bool
	}{
		{"unset means 30", "", 30, false},
		{"5", "5", 5, false},
		{"0 never stops", "0", 0, false},
		{"negative is refused", "-1", 0, true},
		{"text is refused", "abc", 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app, _ := supervisorTestApp(t, map[string]string{"BOISTE_IDLE_MINUTES": c.env}, "laptop.local")
			called := false

			var got supervisor.Config

			swapVar(t, &supervisorRun, func(cfg supervisor.Config) (int, error) { called = true; got = cfg; return 0, nil })

			err := (&SupervisorRun{}).Run(app)
			if c.bad {
				if err == nil || called {
					t.Fatalf("err = %v, called = %v: want a refusal before the supervisor runs", err, called)
				}

				return
			}

			if err != nil || got.IdleMinutes != c.want {
				t.Fatalf("err = %v, IdleMinutes = %d; want %d", err, got.IdleMinutes, c.want)
			}
		})
	}
}

func TestSupervisorRunParsesWithKong(t *testing.T) {
	fakeSeams(t)
	app, _ := supervisorTestApp(t, nil, "laptop.local")
	swapVar(t, &supervisorRun, func(supervisor.Config) (int, error) { return supervisor.ExitIdle, nil })

	var st clirun.ExitStatusError
	if err := runWithKong(t, app, "supervisor", "run"); !errors.As(err, &st) || st.Code != supervisor.ExitIdle {
		t.Fatalf("supervisor run: err = %v, want clirun.ExitStatusError{%d}", err, supervisor.ExitIdle)
	}

}

// TestSupervisorTLSWithoutCA: no CA in the state dir yet (install has not run): the error names the file and the task to run.
func TestSupervisorTLSWithoutCA(t *testing.T) {
	state := t.TempDir()
	p := store.Paths{State: state, CACert: filepath.Join(store.PKIDir(state), "ca.crt"), CAKey: filepath.Join(store.PKIDir(state), "ca.key")}

	_, err := supervisorTLS(context.Background(), p)
	if err == nil {
		t.Fatal("no CA: want an error")
	}

	for _, want := range []string{p.CACert, "mise run install", "mise run grpc:ca"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %q", err, want)
		}
	}
}
