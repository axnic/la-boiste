# La boiste v0.1.0 : ensembles, bibliothèques, builder éphémère, OTEL

> **Pour les agents d'exécution :** utiliser superpowers:executing-plans (ou superpowers:subagent-driven-development). Les étapes utilisent la syntaxe `- [ ]`. Les commits passent par l'agent `git-commit-assistant` (gitsym, trailer `Assisted-by:`, jamais `Co-Authored-By:`). Les pages de `docs/` passent par l'agent `tech-doc-writer` (STE, Diátaxis, un fait en un seul endroit : voir `CLAUDE.local.md`).

**But :** livrer la v0.1.0 : schéma sans listes (fusionnables), bibliothèque CUE découpée en 4 paquets avec helpers par langage et registries paramétrables, builder qui s'arrête seul, télémétrie OTEL.

**Architecture :** deux pistes indépendantes. Piste A (CUE, Go de décodage, docs) : T1 → T2 → T3 → T4. Piste B (Go) : T5 → T6. Chaque piste vit dans son worktree (`using-git-worktrees`), commits locaux, **aucun push sans accord** (règle du projet : l'utilisateur garde la main sur commit/push).

**Stack :** Go (cgo, msb SDK 0.8.5), CUE (`internal/config/schema.cue`, `internal/config/boiste/`), BuildKit, OpenTelemetry Go (déjà en dépendance indirecte, v1.47.0).

**Spec :** la « liste au père Noël » du 2026-12-23 (conversation), plus ce document. Pas d'autre spec.

## Porte de lancement (à passer avant T1)

La revue de la session orca `c2db69c0-2521-4152-b3c4-1f2d929d5317` doit être **terminée et commitée**. Les fichiers suivants sont modifiés par elle : `docs/README.md`, `docs/boiste-library.md`, `docs/cli/how-to-install.md`, `docs/sandbox/how-to-work-on-a-project.md` (et probablement `docs/agent-guide.md`, `llms.txt`, `skills/configure-sandbox/SKILL.md`, non suivis). Ce plan modifie `docs/boiste-library.md` : il faut donc partir de l'état commité.

Critère testable : `git status --porcelain --untracked-files=no` est vide **et** `git rev-parse HEAD` ≠ `882d1f5…`. La session n'est pas retrouvable par `orca search` (l'identifiant n'apparaît que dans cette conversation) : le critère Git fait foi.

## Contraintes globales

- Le schéma `internal/config/schema.cue` reste la source unique. `#Name` est une définition fermée : un champ inconnu est une erreur.
- Aucune dépendance réseau dans le paquet CUE (« Plain CUE: no network, no access to the Host »).
- Vocabulaire fixe : voir `docs/glossary.md` (« managed image », Sandbox, MicroVM, Host, CLI, Daemon, Toolset).
- « did not work in the test » = testé et échoué ; « not known » = non testé. Ne rien écrire comme vérifié sans l'avoir exécuté.
- `mise run lint` et `mise run ci` verts à chaque fin de tâche. Goldens : `go test ./internal/render -run TestGolden -update`.
- Version : 0.0.3 → **0.1.0** (« +1 mineure »). Rupture assumée en 0.x. À noter dans les notes de release.
- Télémétrie **désactivée par défaut** ; aucune valeur de secret, d'argument d'outil MCP ni de résultat n'est exportée par défaut.

## Décisions à confirmer (défaut retenu si pas de réponse)

| # | Question | Défaut retenu |
|---|---|---|
| D1 | Liste → ensemble : accepter aussi l'ancienne forme `[...]` pendant 0.1 ? | **Non.** Une disjonction liste/ensemble casse la fusion, c'est le but de la tâche. `check` affiche une astuce de migration. |
| D2 | « csm » : faute de frappe pour « scm » (source code management) ? | Garder **`csm`** comme écrit, renommage trivial avant release. |
| D3 | Découpage : sous-paquets CUE (`la-boiste.dev/boiste/agentic`) ou fichiers d'un seul paquet ? | **Sous-paquets** : `boiste` (commun), `boiste/agentic`, `boiste/csm`, `boiste/lang`. Les noms restent courts, les `#use` ne se marchent pas dessus. |
| D4 | Comment écrire `.npmrc` / `settings.xml` dans la MicroVM ? | Spike S1 (T3). Piste préférée : champ `files` de `_workload`, écrit au provisionnement, avec secrets par `${VAR}`. |
| D5 | Image du builder | Spike S2 (T5). Piste préférée : image officielle `moby/buildkit` épinglée par digest, au lieu de `apk add buildkit` au démarrage. |

---

## Carte des fichiers

| Fichier | Rôle | Tâches |
|---|---|---|
| `examples/boiste` (lien) | à supprimer | T1 |
| `internal/config/config.go` | embed récursif de `boiste/`, commentaire du lien | T1, T4 |
| `internal/config/schema.cue` | listes → ensembles | T2 |
| `internal/config/spec.go`, `outbound.go`, `commands.go` | type `Set`, décodage, usages de `[]string` | T2 |
| `internal/config/boiste/{boiste,agentic,csm,lang}/*.cue` | bibliothèque découpée | T3, T4 |
| `internal/image/builder.go`, `internal/image/image.go` | arrêt du builder, image réduite | T5 |
| `internal/telemetry/` (nouveau) | init OTEL, helpers de span | T6 |
| `internal/toolset/registry/proxy/*.go`, `internal/toolset/mcp/*.go` | spans et métriques d'exécution | T6 |
| `docs/…`, `examples/…`, `README.md` | mises à jour par `tech-doc-writer` | chaque tâche |

---

## Task 1 : supprimer `examples/boiste`

**Files:**
- Delete: `examples/boiste` (lien symbolique vers `internal/config/boiste`)
- Modify: `internal/config/config.go:19`, `internal/config/boiste/README.md:3`, `docs/boiste-library.md:18`
- Probablement delete: `examples/cue.mod/module.cue` (voir étape 2)

**Interfaces:** Produces : rien. Aucune tâche suivante n'en dépend, mais T4 déplace le dossier embarqué.

- [ ] **Step 1: Test de non-régression.** Lancer `go test ./internal/config ./internal/render` : doit passer **avant** le changement (base).
- [ ] **Step 2: Mesurer l'effet.** `needsEmbedded` (`config.go:70`) renvoie `true` quand `cue.mod` existe mais que `boiste/` est absent : sans le lien, les exemples utilisent déjà l'overlay embarqué. Vérifier avec `go run ./cmd/la-boiste check examples/agents/Boistefile.cue` après `git rm examples/boiste`. Si `examples/cue.mod/module.cue` ne sert qu'aux outils d'édition (`cue vet`), le garder ; sinon le supprimer aussi. Noter la décision dans le message de commit.
- [ ] **Step 3: Retirer les 3 mentions** du lien (commentaire Go, README du paquet, ligne de `docs/boiste-library.md`).
- [ ] **Step 4: Vérifier.** `go test ./...` et `mise run lint` verts ; `rg "examples/boiste"` ne renvoie rien (hors `docs/experimentations/`, en lecture seule).
- [ ] **Step 5: Commit** (`git-commit-assistant`).

---

## Task 2 : schéma sans listes (ensembles fusionnables)

**Pourquoi.** CUE ne fusionne pas deux listes différentes : `["a"] & ["b"]` est une erreur. Le champ `mise.harness` est déjà un ensemble `{[#Harness]: true}` : on généralise le modèle.

**Champs concernés** (relevé dans `schema.cue`) :

| Champ | Avant | Après |
|---|---|---|
| `allowOutbound` (racine, `_workload`, `toolset.mcp`, `#Build`) | `[...#Rule]` | `{[#Rule]: true}` |
| `mise.packages` | `[...#NonEmpty]` | `{[#NonEmpty]: true}` |
| `#RegistryAccess.push` | `[...#NonEmpty]` | `{[#NonEmpty]: true}` |
| `secrets.*.sendTo` | `[#Domain, ...#Domain]` (non vide) | `{[#Domain]: true}` + règle « au moins un » |
| `#SendTo.rules` (interne), `_rootAllow`, `list.Concat` des règles croisées | listes | ensembles (`&`) |

Hors périmètre : `sendTo` non vide reste exigé par une règle `_...Error`, pas par le type. Les valeurs de `tools`, `aliases`, `args`, `env` sont déjà des maps.

**Files:**
- Modify: `internal/config/schema.cue` (types `#Outbound`, `#Mise.packages`, `#RegistryAccess.push`, `#Secrets`, `#SendTo`, règles croisées lignes 67-109)
- Modify: `internal/config/spec.go` (champs `AllowOutbound`, `Packages`, `Push`, `SendTo` lignes 22, 33, 55, 64, 142, 155, 265), `outbound.go`, `commands.go:114,172`
- Modify: tous les `Boistefile.cue` de `examples/`, `internal/config/boiste/*.cue` (`outbounds`), `testdata/`
- Test: `internal/config/spec_test.go`, `internal/config/outbound_test.go`

**Interfaces:**
- Produces : `type Set []string` dans `internal/config` : `UnmarshalJSON` lit `{"a": true}`, renvoie les clés **triées** (comportement de `Harnesses`, `spec.go:171` : renommer `Harnesses` en `Set` et garder l'alias `Harnesses = Set`). Les consommateurs voient toujours un `[]string` trié : `Spec.Allow() []string`, `Spec.AllowMCP(name) []string`, ne changent pas de signature.
- Consumes : rien.

- [ ] **Step 1: Tests qui échouent.** Dans `spec_test.go` : `TestSetDecodesSortedKeys` (entrée `{"b":true,"a":true}` → `Set{"a","b"}`), `TestSetRefusesFalse` (`{"a":false}` → erreur à la validation du schéma). Dans un nouveau `TestMergeAllowOutbound` : deux fragments CUE `allowOutbound: {"a.example.com:443": true}` et `allowOutbound: {"b.example.com:443": true}` s'unifient en 2 règles.
- [ ] **Step 2: Lancer** `go test ./internal/config -run 'Set|MergeAllow'` : échec attendu (`Set` non défini).
- [ ] **Step 3: Implémenter** `Set` (renommer `Harnesses`) et passer `AllowOutbound`, `Packages`, `Push`, `SendTo` à `Set` dans `spec.go`. Réécrire `#Outbound`, `#SendTo.missing` (itérer sur `[for h, _ in s.sendTo …]`) et les trois règles croisées sans `list.Concat` : l'union s'écrit `a & b`. Le tri des règles de `plan` (« last two labels, then rule ») ne change pas.
- [ ] **Step 4: Astuce de migration.** Dans `internal/config/diag.go` : quand l'erreur CUE est « conflicting values … list and struct » sur un champ de la table ci-dessus, `check` ajoute la ligne « ce champ est maintenant un ensemble : écrire `{"x": true}` au lieu de `["x"]` ». Test : `TestDiagnoseOldListForm`.
- [ ] **Step 5: Helpers et exemples.** Les `outbounds` de `internal/config/boiste/*.cue` deviennent des ensembles ; `#OnPort`/`#OnPorts` renvoient un ensemble `{"h:443": true}`. Réécrire `list.Concat([...])` des exemples en `a & b`. `go test ./internal/render -run TestGolden -update`, puis relire le diff des goldens : seul l'ordre ou la forme doit changer, **pas** la liste finale de règles (`la-boiste plan` identique).
- [ ] **Step 6: Version.** Mettre 0.1.0 là où la version est écrite (voir `rg "0\.0\.3"`) ; ajouter la section « Rupture » aux notes de release (`.goreleaser.yml` ou `CHANGELOG`, selon l'existant).
- [ ] **Step 7: Docs** (`tech-doc-writer`) : `docs/configuration.md`, `docs/sandbox/reference.md#builder` (ligne « Several images » : l'astuce `_build` devient `&`), `docs/sandbox/network-reference.md#rules`, `docs/boiste-library.md`, `README.md#quick-start`, tous les exemples cités dans les pages. Un fait en un seul endroit.
- [ ] **Step 8: Vérifier.** `mise run ci` vert ; `la-boiste check` sur chaque `examples/*/Boistefile.cue`.
- [ ] **Step 9: Commit(s)** : un pour le schéma + Go, un pour les exemples et goldens, un pour les docs.

---

## Task 3 : helpers par langage de programmation

**But.** Facilité de mise en place : `lang.node.#use` fait, en un appel, ce qu'on écrit à la main aujourd'hui (outil mise, hôtes du registry, volume de cache).

**Interfaces (cible) :**

```cue
// la-boiste.dev/boiste/lang
node: {
	outbounds: {...}                 // ensemble : registry.npmjs.org:443, nodejs.org:443
	#use: {                          // npm
		#version:  *"lts" | string   // clé de image.from.mise.tools.node
		#install:  *true | bool      // false : image sans mise ou avec dotfiles
		#cache?:   _                 // volume optionnel (~/.npm)
		#registry: *null | #NpmRegistry
		out: {...}
	}
	pnpm: #use: {…}                  // force pnpm : installe pnpm, node, corepack strict
	yarn: #use: {…}
	bun:  #use: {…}
}
python: {#use /* pip */, uv: {#use}, poetry: {#use}}
go:     {#use}
rust:   {#use /* cargo */}
java:   {maven: {#use}, gradle: {#use}}
```

`out` est fusionnable avec un autre `out` (ensembles, T2). La première version couvre **node, python, go, rust, java** ; les autres langages s'ajoutent sur le même patron.

**Contraintes de conception, relevées dans le code :**
- `mise.tools` est une map `nom → version` : deux `#use` qui fixent une même version se fusionnent, deux versions différentes donnent une erreur CUE (voulu).
- `dotfiles` interdit `tools` et `aliases` (`schema.cue:323`). Avec `dotfiles`, le helper doit s'utiliser avec `#install: false` : même convention que `#use` des harnesses.
- Le helper ne contacte rien et n'ouvre aucun hôte tout seul : il expose `outbounds`, l'utilisateur les ajoute (règle de `docs/boiste-library.md` : « `#use` adds no host »). Exception à discuter : `#registry` ajoute l'hôte du registry privé à `allowOutbound` car il le déclare lui-même.

**Registries personnalisés (ex. Artifactory).** Une fonction `#registry` par outil :

| Outil | URL | Authentification | Mécanisme |
|---|---|---|---|
| npm, pnpm, yarn, bun | `NPM_CONFIG_REGISTRY` (env) | jeton | `.npmrc` : voir S1 |
| pip, uv | `PIP_INDEX_URL`, `UV_INDEX_URL` (env) | jeton | env avec secret msb (placeholder), **à vérifier** |
| go | `GOPROXY`, `GOPRIVATE`, `GONOSUMDB` (env) | `.netrc` | S1 |
| cargo | `CARGO_REGISTRIES_<NOM>_INDEX` (env) | `CARGO_REGISTRIES_<NOM>_TOKEN` (env) | env |
| maven, gradle | `settings.xml`, `init.gradle` | jeton | fichier : S1 |

Le jeton ne doit jamais entrer en clair dans la MicroVM : il passe par `secrets` (placeholder, `sendTo` = l'hôte du registry), conformément à `#Secrets`. Conséquence : la règle « sendTo ⊂ allowOutbound » exige l'hôte du registry dans les règles. Le helper l'ajoute.

**Files:**
- Create: `internal/config/boiste/lang/{node,python,go,rust,java}.cue`
- Modify: `internal/config/schema.cue` (si S1 retient le champ `files`), `internal/runtime/sandbox/provision.go` (écriture des fichiers)
- Test: `internal/config/harness_test.go` (modèle) → nouveau `internal/config/lang_test.go`

- [ ] **Step 1 (S1, spike, 1/2 journée) : écrire un fichier de configuration dans la MicroVM.** Question : par quel chemin `.npmrc`, `.netrc`, `settings.xml` arrivent-ils dans la Sandbox sans y mettre le jeton ? Pistes : (a) champ `files` avec contenu en ligne et `${VAR}` ; (b) étape `RUN` du Dockerfile généré (`internal/image/gen.go`), mais l'image est reconstruite à chaque changement de registry ; (c) montage d'un fichier de l'Host (`#File`), qui oblige l'utilisateur à le créer. Livrable : une note de 10 lignes dans ce plan, avec le choix, la commande qui l'a prouvé, et l'état « verified » ou « not known ». **Ne pas continuer les étapes 5-7 sans ce choix.**
- [ ] **Step 2: Test qui échoue (node).** `TestLangNodeUse` : un `Boistefile` qui embarque `(lang.node.#use & {#version: "22"}).out` et vérifie `sandbox.image.from.mise.tools.node == "22"`. `TestLangNodeAndPnpmConflict` : `node.#use & {#version:"22"}` avec `node.pnpm.#use & {#version:"20"}` donne une erreur CUE.
- [ ] **Step 3: Lancer** les tests : échec attendu.
- [ ] **Step 4: Écrire `node.cue`** : `outbounds`, `#use`, puis `pnpm`, `yarn`, `bun`. Pour pnpm : `tools: {node, pnpm}` et `env: {COREPACK_ENABLE_STRICT: "1"}` (« force » : npm refusé par corepack). Vérifier que mise sait installer `pnpm`, `yarn`, `bun` (nom exact d'outil) avec `mise registry` avant d'écrire la liste.
- [ ] **Step 5: Test + implémentation `python`** (`pip` par défaut ; `uv` et `poetry` en sous-champs), puis `go`, `rust`, `java`. Un test par langage, même forme que l'étape 2.
- [ ] **Step 6: `#registry`** : un type `#Registry{url, tokenFrom?: #Source}` commun dans le paquet `boiste` ; chaque langage le traduit en `env`/`files`/`secrets`/hôte. Tests : `TestNodeRegistryAddsSecretAndHost` (le secret a `sendTo` = l'hôte ; `check` ne signale pas d'erreur `sendTo`), `TestRegistryTokenNotInEnv` (le jeton n'est jamais dans `env`).
- [ ] **Step 7: Vérification réelle (MicroVM).** Pour npm, avec un registry de test (Verdaccio local protégé par jeton, ou `registry.npmjs.org` avec jeton fictif) : `npm view <paquet>` depuis la Sandbox passe par le registry configuré. Marquer le résultat « verified » **seulement** si exécuté ; sinon « not known ».
- [ ] **Step 8: Docs** (`tech-doc-writer`) : une page how-to « Utiliser un registry privé » (`docs/sandbox/how-to-use-a-private-registry.md`) et une section « Langages » dans `docs/boiste-library.md`. Index : `docs/README.md`.
- [ ] **Step 9: Commit(s).**

---

## Task 4 : découper la bibliothèque en paquets

**Cible :**

```text
internal/config/boiste/
  boiste.cue            package boiste           #OnPort, #OnPorts, #Registry, utilitaires communs
  agentic/              package agentic          claude, codex, gemini, copilot, qwen, opencode, goose
  csm/                  package csm              github, gitlab, bitbucket, codeberg, azuredevops, sourcehut
  lang/                 package lang             (T3)
  mise.cue              package boiste           hôtes de build de l'image gérée (mise.base/tools/npm)
```

Import côté utilisateur : `import "la-boiste.dev/boiste/agentic"` puis `agentic.claude.#use`. **Rupture** : `boiste.claude` disparaît (annoncé en 0.1.0, mêmes notes que T2). Garder `mise` dans le paquet commun : ce sont des hôtes du build, pas un langage.

**Paramétrage demandé.** Les `#use` d'`agentic` reçoivent aussi un `#registry` (T3) quand le harnais s'installe depuis npm : `agentic.claude.#use & {#registry: …}` configure npm pour l'installation dans l'image (étape de build : hôtes du build, pas du run).

**Files:**
- Move: `internal/config/boiste/{claude,codex,…}.cue` → `agentic/` ; forges → `csm/`
- Modify: `internal/config/config.go:20` (`//go:embed boiste/*.cue` ne suit pas les sous-dossiers : passer à `//go:embed boiste`, et remplir l'overlay par `fs.WalkDir`, lignes 36-40)
- Modify: `needsEmbedded` (`config.go:70`) : il teste `boiste/` ; contrôler qu'il reste juste avec les sous-dossiers
- Test: `internal/config/forges_test.go`, `harness_test.go` (adapter les imports)

**Interfaces:** Consumes : T2 (ensembles), T3 (`lang`). Produces : chemins d'import ci-dessus.

- [ ] **Step 1: Test qui échoue** `TestEmbeddedPackagesLoad` : un Boistefile qui importe `la-boiste.dev/boiste`, `…/agentic`, `…/csm`, `…/lang` se charge sans `cue.mod` voisin et avec un `cue.mod` voisin d'un autre module.
- [ ] **Step 2: Implémenter** l'embed récursif et l'overlay (`fs.WalkDir`), puis déplacer les fichiers (`git mv`, pas de copie : l'historique suit).
- [ ] **Step 3: Adapter** tous les exemples, `testdata/`, `docs/`, `skills/configure-sandbox/SKILL.md` (l'agent de configuration cite les noms de la bibliothèque : **mise à jour obligatoire**, sinon le skill génère des Boistefile faux).
- [ ] **Step 4: Vérifier** `mise run ci`, `check` de chaque exemple, goldens.
- [ ] **Step 5: Docs** (`tech-doc-writer`) : réorganiser `docs/boiste-library.md` par paquet ; `internal/config/boiste/README.md`.
- [ ] **Step 6: Commit(s).**

---

## Task 5 : le builder s'arrête tout seul, et plus petit

**État actuel (relevé).** `lb-builder` : image `alpine:3.21` (tag non épinglé), `apk add buildkit` à chaque création (≈ 1 min, hôtes `cdn.alpinelinux.org`, `dl-cdn.alpinelinux.org` ajoutés d'office, `builder.go:44`), 2 CPU, 4G de mémoire, disque 16G, reste allumé après le build (`docs/sandbox/reference.md#builder`). Recréé si `build.allowOutbound` ou `build.resources` changent (`network.key()`).

**Files:**
- Modify: `internal/image/builder.go` (`ensureBuilder`, `bootBuilder`, `netOf` défauts), `internal/image/image.go` (point d'appel des builds)
- Test: `internal/image/builder_test.go`, `internal/image/vm_test.go`

- [ ] **Step 1 (S2, spike) : le cache survit-il à un arrêt ?** Avec `msb`, lancer un build, `msb stop lb-builder`, relancer : le cache de couches est-il intact (étapes `CACHED`) ? Le temps de redémarrage, sans réinstaller BuildKit, est-il inférieur à la recréation (~1 min) ? Mesurer et noter dans ce plan. **Si le cache est perdu à l'arrêt, cette tâche change** : un arrêt serait équivalent à une suppression, et on chercherait un volume `dir`/`disk` pour `/var/lib/buildkit`.
- [ ] **Step 2 (S2 bis) : image plus petite.** Évaluer `moby/buildkit` (rootless ou non) épinglé par digest à la place d'`alpine` + `apk add` : tailles, présence de `runc`, compatibilité avec `runcWrapper` (le wrapper qui intercepte TLS, `builder.go`). Si viable : supprime `alpineHosts` et l'installation au démarrage, et épingle l'image (corrige la ligne « tag, not pinned » de la doc). Sinon, garder Alpine et réduire les défauts (`Mem` 4G → 2G si la mesure montre que ça tient pour l'image gérée : mesurer le pic avec `docs/sandbox/reference.md#measures`).
- [ ] **Step 3: Test qui échoue** `TestBuildStopsBuilder` : avec le faux runtime de `internal/testutil` (`fakeup`/`testup`), un `Build` réussi appelle `Stop` du builder ; un build en échec aussi (`defer`).
- [ ] **Step 4: Test concurrence** `TestBuilderStaysOnWhileAnotherBuildRuns` : deux builds parallèles ; le premier qui finit ne stoppe pas le builder. Moyen : un verrou partagé `flock` déjà importé (`gofrs/flock`) ; le builder s'arrête seulement si le verrou partagé est obtenu en exclusif (plus aucun autre build ne le tient).
- [ ] **Step 5: Implémenter.** `Build` prend un verrou partagé pendant le build ; à la fin (`defer`), il tente le verrou exclusif sans attendre ; en cas de succès, `msb.Stop(BuilderName)`. Ne **jamais** supprimer la VM (le cache doit rester). Journaliser « builder: stop ».
- [ ] **Step 6: Démarrage à la demande.** `ensureBuilder` redémarre un builder arrêté (`msb` start) avant de retomber sur la recréation ; `reuseBuilder` (`builder.go:149`) ne considère plus « arrêté » comme un échec.
- [ ] **Step 7: Vérification réelle.** `la-boiste build` sur un exemple : (1) builder absent à la fin (`msb ls`), (2) second build rapide et `CACHED`, (3) deux builds simultanés : aucun n'échoue. Noter les temps mesurés.
- [ ] **Step 8: Docs** (`tech-doc-writer`) : `docs/sandbox/reference.md#builder` (cette page possède les faits du builder : lignes « After a build », « Start », « Stop or removal », et l'en-tête « stays on after a build »), `docs/architecture.md` si le cycle de vie y figure, `docs/verification.md` (nouveau résultat).
- [ ] **Step 9: Commit(s).**

---

## Task 6 : OpenTelemetry

**Principes.** Export depuis le processus de l'Host (CLI et Daemon), jamais depuis la MicroVM. Désactivé tant que `OTEL_EXPORTER_OTLP_ENDPOINT` n'est pas défini (variables standard OTEL, pas de champ de schéma en v1 : YAGNI ; en ajouter un si l'on veut un réglage par environnement). Ressource : `service.name=la-boiste`, `service.version`, nom de l'environnement dans `la_boiste.environment`.

**Files:**
- Create: `internal/telemetry/telemetry.go` (`Init(ctx) (shutdown func(context.Context) error, err error)`, `Tracer(name)`, `Meter(name)`), `internal/telemetry/telemetry_test.go`
- Modify: `cmd/la-boiste/main.go` (init + shutdown avec flush), `internal/image/builder.go`, `internal/image/image.go`, `internal/toolset/registry/proxy/*.go`, `internal/toolset/mcp/*.go`, `internal/runtime/daemon/daemon.go`
- Modify: `go.mod` (promouvoir `go.opentelemetry.io/otel`, `…/sdk`, `…/exporters/otlp/otlptrace/otlptracehttp`, `…/otlpmetric/otlpmetrichttp`, `…/contrib/…/otelhttp` de `// indirect` à direct)

**Interfaces:**
- Produces : `telemetry.Init`, `telemetry.Tracer(name string) trace.Tracer`, `telemetry.Meter(name string) metric.Meter`. Sans endpoint, ces appels renvoient les implémentations no-op de l'API OTEL : le code appelant n'a pas de `if`.

### 6a. Fondation

- [ ] **Step 1: Test qui échoue** `TestInitNoopWithoutEndpoint` (aucun endpoint → `Init` réussit, aucun goroutine d'export, `Tracer("x").Start` fonctionne) et `TestInitExportsWithEndpoint` (un `httptest.Server` OTLP/HTTP reçoit au moins 1 span après `shutdown`).
- [ ] **Step 2: Implémenter** `Init` : `otlptracehttp` + `otlpmetrichttp`, lecture des variables standard par le SDK (`OTEL_EXPORTER_OTLP_*`, `OTEL_SERVICE_NAME`, `OTEL_TRACES_SAMPLER`).
- [ ] **Step 3: Brancher** `main.go` : `Init` au démarrage, `shutdown` avec délai de 5 s dans la sortie. Le Daemon fait pareil (processus long : flush périodique par le `BatchSpanProcessor`).

### 6b. Build, lancement (CLI)

- [ ] **Step 4: Test** `TestBuildEmitsSpans` (exporteur mémoire `tracetest.SpanRecorder`) : un build produit les spans `la_boiste.build` (attributs : `image.kind`, `cache.hits`, `cache.misses`) > `builder.ensure` (`builder.action`: `reuse|start|recreate`) > `buildkit.vertex` (un par vertex ; nom du vertex tronqué, **jamais** les valeurs de `--secret` ni des `args`).
- [ ] **Step 5: Implémenter.** Les vertex viennent du flux `SolveStatus` de BuildKit (`client.SolveStatus.Vertexes` : `Started`, `Completed`, `Cached`, `Error`) : un span par vertex avec ses horodatages réels (`trace.WithTimestamp`). Ajouter les spans de cycle de vie des VM (`msb.create`, `msb.start`, `msb.stop`) et des commandes (`up`, `down`, `build`, `rebuild`) dans `internal/cli`.
- [ ] **Step 6: Métriques** : `la_boiste.build.duration` (histogramme), `la_boiste.build.cache_hit_ratio`, `la_boiste.vm.boot.duration`.

### 6c. Exécution : proxy registry et MCP

- [ ] **Step 7: Spike S3 : conventions sémantiques.** Vérifier ce qui existe pour MCP dans les conventions OTEL (`mcp.method.name`, `mcp.session.id`, `gen_ai.tool.name`, propagation de `traceparent` dans `_meta`) et la version du paquet `semconv` du module `go.opentelemetry.io/otel`. Utiliser les noms standard s'ils existent ; sinon préfixe `la_boiste.mcp.`. Noter les noms retenus ici.
- [ ] **Step 8: Test** `TestRegistryProxyEmitsSpanPerRequest` : une requête vers le proxy produit un span `registry.request` avec `registry.host`, `registry.repository` (si lisible), `http.request.method`, `http.response.status_code`, `la_boiste.registry.decision` (`allowed|denied`), `http.response.body.size`. Aucun en-tête `Authorization` n'apparaît (test explicite sur les attributs).
- [ ] **Step 9: Implémenter** dans `internal/toolset/registry/proxy` (middleware `otelhttp` + attributs ci-dessus) et compteurs `la_boiste.registry.requests`, `…bytes`.
- [ ] **Step 10: Test** `TestMCPCallEmitsSpan` : un appel d'outil via l'agrégateur produit un span `mcp.request` (méthode, nom du serveur, nom de l'outil, durée, `error.type` en cas d'échec), et couvre aussi `resources/*`, `prompts/*` (décision du 2026-12-20 : l'agrégateur gère **toutes** les fonctions MCP, pas seulement les outils). `TestMCPSpanOmitsArguments` : ni arguments ni résultat par défaut.
- [ ] **Step 11: Implémenter** dans `internal/toolset/mcp` (`front.go`, `forward.go`, `aggregator.go`) : span côté front (client → agrégateur) lié par propagation au span côté serveur (agrégateur → serveur MCP) ; session perClient/shared en attribut.
- [ ] **Step 12 (optionnel, décider avec l'utilisateur) : contenu.** `OTEL`-opt-in `LA_BOISTE_OTEL_CAPTURE_CONTENT=1` pour joindre arguments et résultats. Défaut : off, car ils peuvent contenir des secrets. Ne pas faire sans demande.
- [ ] **Step 13: Vérification réelle.** Lancer un collecteur local (par exemple `otel-tui` ou `grafana/otel-lgtm`) ; exécuter un build, un `up`, un appel MCP et un `docker pull` via le proxy ; vérifier les traces. Capture dans `docs/verification.md` seulement si réellement faite.
- [ ] **Step 14: Docs** (`tech-doc-writer`) : how-to « Observer la boiste avec OpenTelemetry » (`docs/cli/how-to-observe-with-otel.md`), tableau des spans, attributs et métriques dans `docs/cli/reference` (ou `docs/daemon/reference.md` pour la partie Daemon), mention dans `docs/security-model.md` : la télémétrie sort de l'Host vers un endpoint choisi par l'utilisateur, ne contient pas de secret, off par défaut.
- [ ] **Step 15: Commit(s).**

---

## Ordre d'exécution et parallélisme

```text
Porte ─┬─ Piste A : T1 → T2 → T4 → T3
       └─ Piste B : T5 (S2 d'abord) → T6a → T6b → T6c
Fin : revue d'ensemble (code-review), docs/README.md (index), `mise run ci`, goldens, notes de release 0.1.0.
```

Points de contact entre les pistes : `docs/sandbox/reference.md` (T2, T5) et `docs/verification.md` (T3, T5, T6). Fusionner la piste A avant B, puis rebaser B. T4 passe avant T3 (les helpers de langage naissent déjà dans `lang/`), même si le texte les présente dans l'ordre inverse.

## Revue : modes de défaillance probables

| Entrée ou condition | Comportement attendu | Test |
|---|---|---|
| Boistefile existant en forme liste (`allowOutbound: ["x"]`) | `check` échoue avec l'astuce de migration, pas une erreur CUE brute | T2 step 4 |
| Deux `#use` de langages avec versions d'un même outil en conflit | Erreur CUE claire sur `tools.<nom>` | T3 step 2 |
| `#use` avec `dotfiles` sans `#install: false` | Erreur « dotfiles et tools »  existante, message inchangé | T3 (test de non-régression) |
| Jeton de registry privé | Absent de `env`, de `plan`, des spans et des journaux | T3 step 6, T6 step 8 |
| Deux builds en parallèle, un seul finit | Le builder reste allumé tant qu'un build tourne | T5 step 4 |
| Build qui échoue ou interruption (Ctrl-C) | Le builder est quand même arrêté, le cache reste | T5 step 3 |
| Endpoint OTEL injoignable | Aucun blocage ni échec de commande ; au pire un avertissement ; `shutdown` borné à 5 s | T6 step 1 (ajouter `TestInitUnreachableEndpointDoesNotBlock`) |
| `examples/boiste` supprimé, exemple ouvert dans un éditeur CUE | Les exemples passent toujours `check` (overlay embarqué) | T1 step 2 |

## Auto-relecture

- Couverture : les 6 points de la liste sont couverts (T1 à T6) ; « +1 mineure » en T2 step 6 ; « paramétrable / registry npm custom » en T3 (étapes 1, 6, 7) et T4 (agentic) ; « un build plus petit » en T5 step 2.
- Incertitudes assumées, donc des spikes avec livrable : S1 (écriture de fichiers de config), S2 (cache après arrêt, image du builder), S3 (conventions MCP OTEL). Aucune étape dépendante ne doit démarrer sans le résultat.
- Cohérence des noms : `Set` (T2) est utilisé par T3/T4 ; `lang`, `agentic`, `csm` (T4) ; `telemetry.Init/Tracer/Meter` (T6).
