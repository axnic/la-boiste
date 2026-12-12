package cli

// `boiste registry list|add|remove|refresh|status`: the OCI registries the agent-sandbox reads through zot. The list is
// the `registries` section of config.json; which host gets a token is decided by core, not here (registry_tokens.go).

import (
	"errors"
	"fmt"
	"github.com/axnic/boiste/internal/clirun"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/axnic/boiste/internal/registry"
	"github.com/axnic/boiste/internal/rpc"
	"github.com/axnic/boiste/internal/supervisor/client"
	"github.com/axnic/boiste/internal/ui"
)

// knownModules are the credentials modules of this build. Keep in step with tokenModules.
var knownModules = map[string]bool{"gcr": true, "static": true, "gh": true}

const zotReload = "le superviseur recrée le registre, à la fermeture des sessions si une est ouverte."

// Registry is `boiste registry`.
type Registry struct {
	List    RegistryList    `cmd:"" help:"registres déclarés (section registries de config.json)"`
	Add     RegistryAdd     `cmd:"" help:"ajoute un préfixe"`
	Remove  RegistryRemove  `cmd:"" help:"retire un préfixe"`
	Refresh RegistryRefresh `cmd:"" help:"redemande les tokens maintenant (tous, ou ceux d'un hôte), écrit credentials.json ; un échec garde l'ancien token"`
	Status  RegistryStatus  `cmd:"" help:"par hôte : module, token obtenu ou non, date du token ; jamais la valeur"`
	Token   RegistryToken   `cmd:"" help:"remplace le PAT d'un hôte déclaré avec --creds static (lu sur stdin, jamais en argument)"`
}

// RegistryList is `boiste registry list`: the registries declared in the registries section of config.json.
type RegistryList struct{}

// Run prints the declared registries.
func (c *RegistryList) Run(app *clirun.App) error {
	clirun.Enter(app, "Registres OCI", "lus par zot")

	cfg, err := loadRegistryConfig(app)
	if err != nil {
		app.UI.Line(ui.Line{State: ui.KO, Text: configReadFailed, Detail: err.Error()})
		app.UI.Fail("Registres illisibles.")

		return ui.ExitError{Code: 1}
	}

	type row struct{ spec, mode string }

	var rows []row

	width := 0

	for _, r := range cfg.Registries {
		for _, p := range r.Prefixes {
			spec := r.Host + "/" + p
			rows = append(rows, row{spec, registryLabel(r)})
			width = max(width, len(spec))
		}
	}

	if len(rows) == 0 {
		app.UI.Line(ui.Line{State: ui.Info, Text: "Aucun registre : zot ne sert rien"})
	}

	for _, x := range rows {
		app.UI.Line(ui.Line{State: ui.Info, Text: x.spec + strings.Repeat(" ", width-len(x.spec)+2) + "[" + x.mode + "]"})
	}

	app.UI.Done(fmt.Sprintf("%d préfixe(s) déclaré(s).", len(rows)))

	return nil
}

// RegistryAdd is `boiste registry add SPEC`: it adds a prefix to the declared registries.
type RegistryAdd struct {
	Spec  string `arg:"" help:"hôte/préfixe, ex. ghcr.io/org/depot"`
	Creds string `help:"module de tokens : gcr (GCR, Artifact Registry), gh (ghcr.io, gh auth token) ou static (PAT lu sur stdin à la première déclaration, puis réutilisé ; jamais en argument) ; défaut : gcr pour un hôte GCR, sinon anonyme"`
}

// Run adds Spec to the declared registries. With --creds static, the token is read on stdin first: nothing is written when
// it is refused.
func (c *RegistryAdd) Run(app *clirun.App) error {
	clirun.Enter(app, "Registres OCI", "lus par zot")

	token, err := readPAT(app, c.Creds, c.Spec)
	if err != nil {
		app.UI.Line(ui.Line{State: ui.KO, Text: "Ajout de " + c.Spec + " : " + err.Error()})
		app.UI.Fail("Registre non ajouté.")

		return ui.ExitError{Code: 1}
	}

	cfg, err := loadRegistryConfig(app)
	if err != nil {
		app.UI.Line(ui.Line{State: ui.KO, Text: configReadFailed, Detail: err.Error()})
		app.UI.Fail("Registre non ajouté.")

		return ui.ExitError{Code: 1}
	}

	next, change, err := registry.Add(cfg, c.Spec, c.Creds, knownModules)
	if err == nil && change.Changed {
		err = applyRegistry(app, next)
	}

	if err != nil {
		// registry.Add puts the spec in front of its reason: the line shows it once.
		app.UI.Line(ui.Line{State: ui.KO, Text: "Ajout de " + c.Spec + " : " + strings.TrimPrefix(err.Error(), c.Spec+" : ")})
		app.UI.Fail("Registre non ajouté.")

		return ui.ExitError{Code: 1}
	}

	host, prefix, _ := registry.ParseRegistry(c.Spec) // valid: Add parsed it
	if !change.Changed {
		if change.Covered == prefix {
			app.UI.Line(ui.Line{State: ui.Info, Text: host + "/" + prefix + " : déjà présent"})
		} else {
			app.UI.Line(ui.Line{State: ui.Info, Text: host + "/" + prefix + " : déjà couvert par " + host + "/" + change.Covered})
		}

		if token != nil {
			return storePAT(app, next, host, token, "Token de "+host+" enregistré.")
		}

		app.UI.Done("Rien à écrire.")

		return nil
	}

	r := *findRegistry(next, host)

	how := "token " + r.Creds
	if r.Creds == "" {
		how = "accès anonyme"
	}

	app.UI.Line(ui.Line{State: ui.OK, Text: "Ajout de " + host + "/" + prefix + " : ajouté, " + how, Hint: zotReload})

	if token != nil {
		return storePAT(app, next, host, token, "Registre ajouté, token enregistré.")
	}

	app.UI.Done("Registre ajouté.")

	return nil
}

// RegistryRemove is `boiste registry remove SPEC`: it removes a prefix from the declared registries.
type RegistryRemove struct {
	Spec string `arg:"" help:"hôte/préfixe à retirer"`
}

// dropToken removes the personal token of a host that no prefix uses any more: nothing reads it then.
func dropToken(app *clirun.App, next registry.Config, spec string) error {
	host, _, err := registry.ParseRegistry(spec)
	if err != nil {
		return err
	}

	for _, r := range next.Registries {
		if r.Host == host {
			return nil
		}
	}

	if err := os.Remove(filepath.Join(app.Paths.CredsDir, host)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	return nil
}

// Run removes Spec from the declared registries.
func (c *RegistryRemove) Run(app *clirun.App) error {
	clirun.Enter(app, "Registres OCI", "lus par zot")

	cfg, err := loadRegistryConfig(app)
	if err != nil {
		app.UI.Line(ui.Line{State: ui.KO, Text: configReadFailed, Detail: err.Error()})
		app.UI.Fail("Registre non retiré.")

		return ui.ExitError{Code: 1}
	}

	next, change, err := registry.Remove(cfg, c.Spec)
	if err == nil && change.Changed {
		err = applyRegistry(app, next)
	}

	if err == nil && change.Changed {
		err = dropToken(app, next, c.Spec)
	}

	if err != nil {
		// registry.Remove puts the spec in front of its reason: the line shows it once.
		app.UI.Line(ui.Line{State: ui.KO, Text: "Retrait de " + c.Spec + " : " + strings.TrimPrefix(err.Error(), c.Spec+" : ")})
		app.UI.Fail("Registre non retiré.")

		return ui.ExitError{Code: 1}
	}

	if !change.Changed {
		app.UI.Line(ui.Line{State: ui.Info, Text: c.Spec + " : absent"})
		app.UI.Done("Rien à retirer.")

		return nil
	}

	app.UI.Line(ui.Line{State: ui.OK, Text: "Retrait de " + c.Spec + " : retiré", Hint: zotReload})
	app.UI.Done("Registre retiré.")

	return nil
}

// loadRegistryConfig reads the registries of config.json.
func loadRegistryConfig(app *clirun.App) (registry.Config, error) {
	return registry.Load(app.Paths.RegConfig)
}

// ensureZotFiles writes the zot files when one of them is missing (the htpasswd included): up and wake start the registry, and zot
// refuses to start without its config. Later changes go through `registry add|remove`, which rewrite them.
func ensureZotFiles(app *clirun.App) error {
	_, errConf := os.Stat(filepath.Join(app.Paths.ZotDir, "config.json"))

	_, errPass := os.Stat(filepath.Join(app.Paths.ZotDir, "htpasswd"))
	if errConf == nil && errPass == nil {
		return nil
	}

	cfg, err := loadRegistryConfig(app)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(app.Paths.ZotDir, 0o700); err != nil {
		return err
	}

	return registry.WriteZotFiles(app.Paths.ZotDir, cfg, "")
}

// applyRegistry writes the zot files, then config.json, then asks the supervisor to recreate the registry. A glob, or a module
// that refuses its host, fails in WriteZotFiles before anything is saved.
func applyRegistry(app *clirun.App, cfg registry.Config) error {
	if err := registry.WriteBuildKitFile(app.Paths.BuildKitDir, cfg); err != nil {
		return err
	}

	if err := registry.WriteZotFiles(app.Paths.ZotDir, cfg, ""); err != nil {
		return err
	}

	if err := registry.Save(app.Paths.RegConfig, cfg); err != nil {
		return err
	}

	return recreateRegistry(app)
}

// recreateRegistry asks the supervisor to recreate the registry, when one runs: the change waits for the open sessions.
func recreateRegistry(app *clirun.App) error {
	err := supervisorRefresh(app.Paths.State, &rpc.RefreshRequest{Target: rpc.Target_TARGET_REGISTRY})
	if errors.Is(err, client.ErrNotRunning) {
		return nil
	}

	return err
}

// registryLabel is the module of an entry, as the owner sees it. The token itself is never shown.
func registryLabel(r registry.Registry) string {
	if r.Creds == "" {
		return "anonyme"
	}

	return "token " + r.Creds
}

func findRegistry(cfg registry.Config, host string) *registry.Registry {
	for i := range cfg.Registries {
		if cfg.Registries[i].Host == host {
			return &cfg.Registries[i]
		}
	}

	return nil
}
