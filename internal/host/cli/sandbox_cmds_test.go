package cli

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/axnic/boiste/internal/clirun"
	"golang.org/x/text/message"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/axnic/boiste/internal/rpc"
	"github.com/axnic/boiste/internal/stack"
	"github.com/axnic/boiste/internal/store"
	"github.com/axnic/boiste/internal/supervisor/client"
	"github.com/axnic/boiste/internal/ui"
)

func must(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}
}

// boxApp is an App on the host, or in the agent-sandbox when inside, with temporary paths: a repo root, and a
// state dir. Nothing of the real ~/.local/state/boiste or ~/.toolhive is named.
func sandboxApp(t *testing.T, inside bool) (*clirun.App, *bytes.Buffer) {
	t.Helper()
	root, state := t.TempDir(), t.TempDir()

	vars, host := map[string]string(nil), "mac.local"
	if inside {
		vars, host = map[string]string{"BOISTE_INSIDE": "1"}, "boiste"
	}

	env, out, _ := fakeEnv(vars, host)
	app := &clirun.App{P: testP(), Env: env, UI: ui.Plain(out, false), Paths: store.Paths{
		Root: root, State: state,
		VMCPYaml:  filepath.Join(state, "vmcp.yaml"),
		ZotDir:    filepath.Join(root, "config", "zot"),
		RegConfig: filepath.Join(root, "config", "config.json"),
	}}

	return app, out
}

// fakeSandbox replaces boxConfig with a stack.Config over the app's paths. Its Run records each command as one line and
// fails the command containing failOn ("" for none). Kill must never be reached: the supervisor is not in the temp state.
func fakeSandbox(t *testing.T, app *clirun.App, failOn string) *[]string {
	t.Helper()

	var calls []string

	prev := sandboxConfig
	sandboxConfig = func(*clirun.App) (stack.Config, error) {
		return stack.Config{
			Root:    app.Paths.Root,
			State:   app.Paths.State,
			Compose: stack.Compose{Bin: "/fake/docker", File: "/fake/compose.yaml"},
			Run: func(name string, args ...string) error {
				line := strings.Join(append([]string{name}, args...), " ")

				calls = append(calls, line)
				if failOn != "" && strings.Contains(line, failOn) {
					return errors.New("boom")
				}

				return nil
			},
		}, nil
	}

	t.Cleanup(func() { sandboxConfig = prev })

	return &calls
}

// fakeSupervisor replaces supervisorEnsure and supervisorRefresh: no supervisor starts, and the refreshes it gets come back as
// "vmcp", "registry" or "sandbox upgrade=<b> force=<b>". Each refresh fails with refreshErr (nil for none).
func fakeSupervisor(t *testing.T, refreshErr error) *[]string {
	t.Helper()

	var got []string

	swapVar(t, &supervisorEnsure, func(client.EnsureConfig) error { return nil })
	swapVar(t, &supervisorRefresh, func(_ *message.Printer, _ string, req *rpc.RefreshRequest) error {
		switch req.GetTarget() {
		case rpc.Target_TARGET_VMCP:
			got = append(got, "vmcp")
		case rpc.Target_TARGET_REGISTRY:
			got = append(got, "registry")
		case rpc.Target_TARGET_SANDBOX:
			got = append(got, fmt.Sprintf("sandbox upgrade=%v force=%v", req.GetUpgrade(), req.GetForce()))
		}

		return refreshErr
	})

	return &got
}

// withSandboxConfig replaces sandboxConfig for one test, and restores it after.
func withSandboxConfig(t *testing.T, fn func(*clirun.App) (stack.Config, error)) {
	t.Helper()

	prev := sandboxConfig
	sandboxConfig = fn

	t.Cleanup(func() { sandboxConfig = prev })
}

// head is the header of an envelope, with the rail line that follows it (ux.md §2): the logo and the title on two lines.
func head(title1, title2 string) []string {
	return []string{
		"   ⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀   │ " + title1,
		"   ⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭   │ " + title2,
		"┌" + strings.Repeat("─", 21) + "┘",
		"│",
	}
}

// screen is the text of a whole envelope: its header, then the body lines, one per line.
func screen(head []string, body ...string) string {
	return strings.Join(append(head, body...), "\n") + "\n"
}

// exitCode is the code of an envelope that ended itself (ui.ExitError), or -1 for any other error.
func exitCode(err error) int {
	if ex, ok := errors.AsType[ui.ExitError](err); ok {
		return ex.Code
	}

	return -1
}

// TestUpAsksSupervisorToRecreate: up runs no docker itself: the supervisor gets one refresh, without build or upgrade.
func TestUpAsksSupervisorToRecreate(t *testing.T) {
	app, _ := sandboxApp(t, false)
	calls := fakeSandbox(t, app, "")
	refreshes := fakeSupervisor(t, nil)
	must(t, Up{}.Run(app))

	if len(*calls) != 0 {
		t.Errorf("up ran docker itself: %q", *calls)
	}

	if want := []string{"sandbox upgrade=false force=false"}; !slices.Equal(*refreshes, want) {
		t.Errorf("refreshes = %q, want %q", *refreshes, want)
	}
}

// TestUpForceAndUpgradeReachTheSupervisor: --force and --upgrade are passed on; up runs no build itself (mise builds the binaries).
func TestUpForceAndUpgradeReachTheSupervisor(t *testing.T) {
	app, _ := sandboxApp(t, false)
	calls := fakeSandbox(t, app, "")
	refreshes := fakeSupervisor(t, nil)
	must(t, Up{Upgrade: true, Force: true}.Run(app))

	if len(*calls) != 0 {
		t.Errorf("up ran commands itself: %q", *calls)
	}

	if want := []string{"sandbox upgrade=true force=true"}; !slices.Equal(*refreshes, want) {
		t.Errorf("refreshes = %q, want %q", *refreshes, want)
	}
}

// TestSandboxServicesWithVMCP: the vMCP is recreated with the agent-sandbox and the registry only when vmcp.yaml exists.
func TestSandboxServicesWithVMCP(t *testing.T) {
	app, _ := sandboxApp(t, false)

	if got, want := sandboxServices(app), []string{"guard", "agent-sandbox", "registry", "buildkit", "docker", "docker-guard"}; !slices.Equal(got, want) {
		t.Errorf("without vmcp.yaml: %q, want %q", got, want)
	}

	must(t, os.WriteFile(app.Paths.VMCPYaml, []byte("backends: []\n"), 0o600))

	if got, want := sandboxServices(app), []string{"guard", "agent-sandbox", "registry", "buildkit", "docker", "docker-guard", "vmcp"}; !slices.Equal(got, want) {
		t.Errorf("with vmcp.yaml: %q, want %q", got, want)
	}
}

// TestUpSuccessScreen: the keys, the registry files and the start, then the summary with its next step.
func TestUpSuccessScreen(t *testing.T) {
	app, out := sandboxApp(t, false)
	fakeSandbox(t, app, "")
	fakeSupervisor(t, nil)
	must(t, Up{}.Run(app))

	want := screen(head("Démarrage de", "l'agent-sandbox"),
		"✓  Préparation des fichiers du registre : prêts",
		"✓  Démarrage de l'agent-sandbox : en marche",
		"│",
		"└─ Pour vérifier : boiste status.")
	if out.String() != want {
		t.Errorf("output:\n%s\nwant:\n%s", out, want)
	}
}

// TestUpPrerequisiteFailures: a prerequisite that fails before any step starts ends the envelope with its message.
func TestUpPrerequisiteFailures(t *testing.T) {
	cases := []struct {
		name    string
		fail    error  // the docker lookup fails with it
		state   string // the state dir, when not the temp one
		message string
	}{
		{
			"docker not found", errors.New("exec: docker introuvable dans [/usr/local/bin]"), "",
			"exec: docker introuvable dans [/usr/local/bin]",
		},
		{"state dir not absolute", nil, "state", `dossier d'état absolu requis, reçu "state"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app, out := sandboxApp(t, false)
			calls := fakeSandbox(t, app, "")
			base, err := sandboxConfig(app)
			must(t, err)

			if tc.state != "" {
				base.State = tc.state
			}

			withSandboxConfig(t, func(*clirun.App) (stack.Config, error) {
				if tc.fail != nil {
					return stack.Config{}, tc.fail
				}

				return base, nil
			})

			err = (Up{}).Run(app)

			want := screen(head("Démarrage de", "l'agent-sandbox"),
				"✗  "+tc.message,
				"│",
				"└─ ✗ up a échoué : voir ci-dessus.")
			if exitCode(err) != 1 || out.String() != want || len(*calls) != 0 {
				t.Errorf("err = %v, calls = %q, output:\n%s\nwant:\n%s", err, *calls, out, want)
			}
		})
	}
}

// TestDownStopsEveryServiceWithoutComposeDown: down is compose stop of the whole stack, never compose down.
func TestDownStopsEveryServiceWithoutComposeDown(t *testing.T) {
	app, _ := sandboxApp(t, false)
	calls := fakeSandbox(t, app, "")
	must(t, Down{}.Run(app))

	want := []string{"/fake/docker compose -f /fake/compose.yaml stop agent-sandbox guard registry buildkit docker docker-guard"}
	if !slices.Equal(*calls, want) {
		t.Errorf("commands = %q, want %q", *calls, want)
	}
}

// TestDownStopFailureShown: a failed stop ends down in its envelope, and the supervisor is not touched.
func TestDownStopFailureShown(t *testing.T) {
	app, out := sandboxApp(t, false)
	calls := fakeSandbox(t, app, "stop")
	err := (Down{}).Run(app)

	want := screen(head("Arrêt de", "la pile"),
		"✗  Arrêt des conteneurs : échec",
		"│    boom",
		"│",
		"└─ ✗ down a échoué : voir ci-dessus.")
	if exitCode(err) != 1 || out.String() != want {
		t.Errorf("down = %v, output:\n%s\nwant:\n%s", err, out, want)
	}

	if len(*calls) != 1 {
		t.Errorf("commands = %q, want the stop only", *calls)
	}
}

// TestUpgradeScreen: up --upgrade ends in "Mise à jour terminée" once the supervisor has recreated the agent-sandbox.
func TestUpgradeScreen(t *testing.T) {
	app, out := sandboxApp(t, false)
	fakeSandbox(t, app, "")
	refreshes := fakeSupervisor(t, nil)
	must(t, Up{Upgrade: true}.Run(app))

	if want := []string{"sandbox upgrade=true force=false"}; !slices.Equal(*refreshes, want) {
		t.Errorf("refreshes = %q, want %q", *refreshes, want)
	}

	want := screen(head("Mise à jour de", "l'agent-sandbox"),
		"✓  Préparation des fichiers du registre : prêts",
		"✓  Démarrage de l'agent-sandbox : en marche",
		"│",
		"└─ Mise à jour terminée.")
	if out.String() != want {
		t.Errorf("output:\n%s\nwant:\n%s", out, want)
	}
}

// TestUpgradeStopsAtFirstFailure: a failed supervisor refresh ends the upgrade in its envelope: its line in ✗, the end
// of its output under it.
func TestUpgradeStopsAtFirstFailure(t *testing.T) {
	app, out := sandboxApp(t, false)
	fakeSandbox(t, app, "")
	fakeSupervisor(t, errors.New("boom"))
	err := (Up{Upgrade: true}).Run(app)

	want := screen(head("Mise à jour de", "l'agent-sandbox"),
		"✓  Préparation des fichiers du registre : prêts",
		"✗  Démarrage de l'agent-sandbox : échoué",
		"│    boom",
		"│",
		"└─ ✗ up a échoué : voir ci-dessus.")
	if exitCode(err) != 1 || out.String() != want {
		t.Errorf("up --upgrade = %v, output:\n%s\nwant:\n%s", err, out, want)
	}
}

// TestRunCmdFailureIsTyped: a command that exits non-zero is a cmdError with its code and the end of its output.
func TestRunCmdFailureIsTyped(t *testing.T) {
	var ce *cmdError

	err := runOne("/bin/sh", "-c", "echo boom >&2; exit 3")
	if !errors.As(err, &ce) || ce.code != 3 || ce.output != "boom" {
		t.Errorf("runOne = %#v, want a cmdError with code 3 and output boom", err)
	}
}

// TestFailureText: the result under a failed step: the word and the command with its code, or the ceiling it passed.
func TestFailureText(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		word       string
		wantResult string
		wantDetail string
	}{
		{
			"exit code", &cmdError{name: "docker", code: 1, output: "Error response"}, "échouée",
			"échouée (docker, code 1)", "Error response",
		},
		{
			"ceiling", &cmdError{name: "docker", code: -1, timeout: 2 * time.Minute}, "échec",
			"délai de 2 min dépassé", "",
		},
		{"other error", errors.New("boom"), "échoué", "échoué", "boom"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, detail := failure(testP(), ui.Plain(io.Discard, false), tc.err, tc.word)
			if result != tc.wantResult || detail != tc.wantDetail {
				t.Errorf("failure = (%q, %q), want (%q, %q)", result, detail, tc.wantResult, tc.wantDetail)
			}
		})
	}
}

// A supervisor that did not start: its reason, then the last lines of its log, each with its date in brackets.
func TestNotStartedShowsTheLogTail(t *testing.T) {
	log := filepath.Join(t.TempDir(), "supervisor.log")

	var lines string
	for i := range 10 {
		lines += fmt.Sprintf("2026-12-11T21:28:%02d+01:00 ligne %d\n", i, i)
	}

	if err := os.WriteFile(log, []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}

	_, detail := failure(testP(), ui.Plain(io.Discard, false), client.NotStartedError{Timeout: 5 * time.Second, Log: log}, "échoué")

	got := strings.Split(detail, "\n")
	if len(got) != 1+supervisorLogTail || got[0] != "le superviseur n'a pas démarré dans le délai de 5s" {
		t.Fatalf("detail = %q, want the reason and %d log lines", detail, supervisorLogTail)
	}

	if got[1] != "[2026-12-11 21:28:02] ligne 2" {
		t.Errorf("first log line = %q", got[1])
	}
}
