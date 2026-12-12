package cli

// `boiste registry refresh|status`: the tokens zot uses to read the registries. Never prints a token. Which hosts
// get one is decided by core; this command only drives the modules. A static token is stored by `registry add --creds static`.

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/axnic/boiste/internal/clirun"
	"github.com/axnic/boiste/internal/exec"
	"github.com/axnic/boiste/internal/i18n"
	"github.com/axnic/boiste/internal/registry"
	"github.com/axnic/boiste/internal/ui"
)

// tokenModules are the modules of this build, bound to the app's paths; the tests replace it.
var tokenModules = func(app *clirun.App) map[string]registry.Module {
	return map[string]registry.Module{"gcr": gcrModule(app), "gh": ghModule(app), "static": registry.Static(app.P, app.Paths.CredsDir)}
}

// toolDirs is where gcloud and gh are looked for when GCLOUD_BIN or GH_BIN is not set. PATH is not consulted.
var toolDirs = []string{homebrewBin, usrLocalBin, usrBin, "/bin"}

// gcrModule is the gcr module with the absolute path of gcloud. A gcloud that is not found is the reason each gcr
// host reports, not a failure of the whole command.
func gcrModule(app *clirun.App) registry.Module {
	bin := app.Env.Getenv("GCLOUD_BIN")
	if bin == "" {
		var err error
		if bin, err = exec.Resolve("gcloud", toolDirs); err != nil {
			err = i18n.Wrap(app.P.Sprintf("gcloud not found (GCLOUD_BIN for another path): %v", err), err)
			return func(string) (registry.Entry, error) { return registry.Entry{}, err }
		}
	}

	return registry.GCR(app.P, bin)
}

// ghModule is the gh module with the absolute path of gh, looked up as gcloud is. A gh that is not found is the reason
// the ghcr host reports.
func ghModule(app *clirun.App) registry.Module {
	bin := app.Env.Getenv("GH_BIN")
	if bin == "" {
		var err error
		if bin, err = exec.Resolve("gh", toolDirs); err != nil {
			err = i18n.Wrap(app.P.Sprintf("gh not found (GH_BIN for another path): %v", err), err)
			return func(string) (registry.Entry, error) { return registry.Entry{}, err }
		}
	}

	return registry.GH(app.P, bin)
}

// RegistryRefresh is `boiste registry refresh [PREFIX]`: it asks the modules for new tokens now, and writes credentials.json.
// A failure keeps the previous token.
type RegistryRefresh struct {
	Prefix string
}

// Run refreshes the tokens, or only the one of the host of Prefix.
func (c *RegistryRefresh) Run(app *clirun.App) error {
	clirun.Enter(app, app.P.Sprintf("Tokens"), app.P.Sprintf("of the registries"))

	stop := func(l ui.Line) error {
		app.UI.Line(l)
		app.UI.Fail(app.P.Sprintf("No token refreshed."))

		return ui.ExitError{Code: 1}
	}

	cfg, err := loadRegistryConfig(app)
	if err != nil {
		return stop(ui.Line{State: ui.KO, Text: configReadFailed, Detail: err.Error()})
	}

	var sc registry.Scope
	if c.Prefix != "" {
		host, _, _ := strings.Cut(c.Prefix, "/")
		if findRegistry(cfg, host) == nil {
			return stop(ui.Line{State: ui.KO, Text: app.P.Sprintf("host not declared: %s", host), Hint: "boiste registry list"})
		}

		sc.Host = host
	}

	rep, err := registry.Refresh(app.P, cfg, tokenDirs(app), tokenModules(app), sc, tokenProgress(app))
	if err != nil {
		return stop(ui.Line{State: ui.KO, Text: err.Error()})
	}

	// No recreation here: zot reloads credentials.json by its mtime. Only a change of config.json recreates the registry.
	return reportRefresh(app, rep, app.P.Sprintf("%d token(s) written.", len(rep.Written)))
}

// RegistryStatus is `boiste registry status`: per host, the module, the health and the date of the token. It never prints the token.
type RegistryStatus struct{}

// Run prints the status of the token of each host.
func (c *RegistryStatus) Run(app *clirun.App) error {
	clirun.Enter(app, app.P.Sprintf("Tokens"), app.P.Sprintf("of the registries"))

	stop := func(l ui.Line) error {
		app.UI.Line(l)
		app.UI.Fail(app.P.Sprintf("Tokens state unreadable."))

		return ui.ExitError{Code: 1}
	}

	cfg, err := loadRegistryConfig(app)
	if err != nil {
		return stop(ui.Line{State: ui.KO, Text: configReadFailed, Detail: err.Error()})
	}

	rows, err := registry.Status(app.P, cfg, tokenDirs(app), tokenModules(app))
	if err != nil {
		return stop(ui.Line{State: ui.KO, Text: err.Error()})
	}

	if len(rows) == 0 {
		app.UI.Line(ui.Line{State: ui.Info, Text: app.P.Sprintf("No host with token: the registries are read without authentication")})
		app.UI.Done(app.P.Sprintf("0 host(s) with token."))

		return nil
	}

	bad := 0

	for _, r := range rows {
		state, text := ui.OK, app.P.Sprintf("[%s] token obtained", r.Module)
		if !r.OK {
			state, text = ui.KO, app.P.Sprintf("[%s] no token (%s)", r.Module, r.Reason)
			bad++
		}

		if !r.TokenDate.IsZero() {
			text += " " + app.P.Sprintf("— token of %s", r.TokenDate.Format("2006-01-02"))
		}

		if r.InCredentialsFile {
			text += " " + app.P.Sprintf("— credentials.json of %s", r.CredentialsDate.Format("2006-01-02 15:04"))
		} else {
			text += " " + app.P.Sprintf("— absent from credentials.json: run registry refresh")
		}

		app.UI.Line(ui.Line{State: state, Label: r.Host, Text: text})
	}

	if bad > 0 {
		app.UI.Fail(app.P.Sprintf("%d host(s) without token.", bad))
		return ui.ExitError{Code: 1}
	}

	app.UI.Done(app.P.Sprintf("%d host(s) with token.", len(rows)))

	return nil
}

// storePAT keeps the token of host outside the repo (mode 600), then refreshes the token of host so that zot reads it.
// The token is never printed. ok is the summary when it all went through.
func storePAT(app *clirun.App, cfg registry.Config, host string, token []byte, ok string) error {
	what := app.P.Sprintf("Token of %s", host)

	stop := func(l ui.Line) error {
		app.UI.Line(l)
		app.UI.Fail(app.P.Sprintf("No token saved."))

		return ui.ExitError{Code: 1}
	}

	dirs := tokenDirs(app)
	if err := registry.Set(app.P, cfg, dirs, host, bytes.NewReader(token)); err != nil {
		return stop(ui.Line{State: ui.KO, Text: app.P.Sprintf("%s: %s", what, err.Error())})
	}

	app.UI.Line(ui.Line{State: ui.OK, Text: app.P.Sprintf("%s: saved outside the repository (mode 600)", what)})

	rep, err := registry.Refresh(app.P, cfg, dirs, tokenModules(app), registry.Scope{Host: host}, tokenProgress(app))
	if err != nil {
		return stop(ui.Line{State: ui.KO, Text: app.P.Sprintf("%s: %s", what, err.Error())})
	}

	return reportRefresh(app, rep, ok)
}

// readPAT reads the personal access token of a static host on stdin, the first time only: a host that already has its
// token keeps it, so a second prefix of the host reads nothing. Any other module reads nothing and gets nil.
func readPAT(app *clirun.App, creds, spec string) ([]byte, error) {
	if creds != "static" {
		return nil, nil
	}

	host, _, err := registry.ParseRegistry(app.P, spec)
	if err != nil {
		return nil, nil // registry.Add reports the spec
	}

	if present, _, _ := registry.Presence(app.P, filepath.Join(app.Paths.CredsDir, host)); present {
		return nil, nil
	}

	return readStdinToken(app, app.P.Sprintf("boiste registry add %s --creds static < file", spec))
}

// RegistryToken is `boiste registry token HOST`: it replaces the personal access token of a host declared with
// --creds static. The token is read on stdin, never taken as an argument.
type RegistryToken struct {
	Host string
}

// Run stores the token read on stdin for Host, and refreshes it for zot.
func (c *RegistryToken) Run(app *clirun.App) error {
	clirun.Enter(app, app.P.Sprintf("Tokens"), app.P.Sprintf("of the registries"))

	cfg, err := loadRegistryConfig(app)
	if err != nil {
		app.UI.Line(ui.Line{State: ui.KO, Text: configReadFailed, Detail: err.Error()})
		app.UI.Fail(app.P.Sprintf("No token saved."))

		return ui.ExitError{Code: 1}
	}

	token, err := readStdinToken(app, app.P.Sprintf("boiste registry token %s < file", c.Host))
	if err != nil {
		app.UI.Line(ui.Line{State: ui.KO, Text: app.P.Sprintf("Token of %s: %s", c.Host, err.Error())})
		app.UI.Fail(app.P.Sprintf("No token saved."))

		return ui.ExitError{Code: 1}
	}

	return storePAT(app, cfg, c.Host, token, app.P.Sprintf("Token of %s replaced.", c.Host))
}

// readStdinToken reads a token from stdin. A terminal is refused: what is typed there would be echoed. hint is the
// command that shows how to pass the token.
func readStdinToken(app *clirun.App, hint string) ([]byte, error) {
	if app.Env.Stdin == nil || stdinIsTerminal(app.Env.Stdin) {
		return nil, fmt.Errorf("%s", app.P.Sprintf("the token is read on stdin, not in a terminal (%s)", hint))
	}

	b, err := io.ReadAll(app.Env.Stdin)
	if err != nil {
		return nil, err
	}

	token := bytes.TrimSpace(b)
	if len(token) == 0 {
		return nil, errors.New(app.P.Sprintf("empty token, nothing written"))
	}

	return token, nil
}

// tokenDirs are the directories of the token files: static tokens and zot's files.
func tokenDirs(app *clirun.App) registry.Dirs {
	return registry.Dirs{Creds: app.Paths.CredsDir, Zot: app.Paths.ZotDir}
}

// tokenProgress gives each host asked for its token a spinner (ux.md §6): "Token de <host>" while the module runs, then
// the outcome on the same line. A failed host that kept its token gets two lines, ▲ then ✗
// with the module, in that order.
func tokenProgress(app *clirun.App) registry.Progress {
	var cur *ui.Spinner

	return func(host, module string, done bool, o registry.Outcome, reason string) {
		if !done {
			cur = app.UI.Spin(app.P.Sprintf("Token of %s", host))
			return
		}

		switch o {
		case registry.Written:
			cur.Stop(ui.OK, app.P.Sprintf("written"), "")
		case registry.Kept:
			cur.Stop(ui.Warn, app.P.Sprintf("previous token kept"), "")
			app.UI.Line(ui.Line{State: ui.KO, Text: app.P.Sprintf("Token of %s (%s): %s", host, module, reason)})
		case registry.Failed:
			cur.StopAs(app.P.Sprintf("Token of %s (%s)", host, module), ui.KO, reason, "")
		}
	}
}

// reportRefresh ends the envelope of a refresh: ok when every host got its token. The spinners have shown the hosts
// asked; a kept token of a host not asked is listed here. A host that failed keeps its old token and makes the command
// fail (exit 1).
func reportRefresh(app *clirun.App, rep registry.Report, ok string) error {
	if len(rep.Written)+len(rep.Kept)+len(rep.Failed) == 0 {
		app.UI.Line(ui.Line{State: ui.Info, Text: app.P.Sprintf("No host with token: the registries are read without authentication")})
	}

	for _, h := range rep.Kept {
		if !slices.ContainsFunc(rep.Failed, func(f registry.Failure) bool { return f.Host == h }) {
			app.UI.Line(ui.Line{State: ui.Warn, Text: app.P.Sprintf("Token of %s: previous token kept", h)})
		}
	}

	if len(rep.Failed) > 0 {
		app.UI.Fail(app.P.Sprintf("%d host(s) without refreshed token.", len(rep.Failed)))
		return ui.ExitError{Code: 1}
	}

	app.UI.Done(ok)

	return nil
}

// stdinIsTerminal: a token typed at a terminal would be echoed, so the command refuses it (no dependency for a prompt).
func stdinIsTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}

	fi, err := f.Stat()

	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
