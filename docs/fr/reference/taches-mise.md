# Référence : tâches mise

Cette page décrit les tâches mise : celles de `.mise.toml` (qualité et build) et celles de `.mise/tasks/` (hôte). Pour chacune, ce qu'elle lit, écrit et suppose.

mise est l'outil qui installe les outils du dépôt et lance ses tâches (`mise run <tâche>`). Les tâches préparent l'hôte et construisent le projet. Tout le reste passe par la commande `la-boiste` ([CLI utilisateur](cli-utilisateur.md)).

Pages liées : [variables d'environnement](variables-d-environnement.md), [fichiers lus et écrits](fichiers-d-etat.md), [premier démarrage](../tutorial/premier-demarrage.md), [mettre à jour la-boiste](../how-to/mettre-a-jour.md), [dotfiles](../how-to/dotfiles.md).

## Inventaire

| Tâche                                           | Rôle                                                                        |
| ----------------------------------------------- | --------------------------------------------------------------------------- |
| [`build`](#build)                               | Compile `bin/la-boiste` et `bin/la-boiste-agent`.                                 |
| [`test`](#test)                                 | `go vet` et tests unitaires.                                                |
| [`lint`](#lint)                                 | Échoue si un fichier Go n'est pas formaté (`gofmt`). `lint:fix` le réécrit. |
| [`test:integration`](#testintegration-teste2e)  | Tests d'intégration Go (Docker requis).                                     |
| [`test:e2e`](#testintegration-teste2e)          | Suite de bout en bout (Docker requis).                                      |
| [`security:audit`](#security)                   | `govulncheck` (réseau requis), après `security:secrets`.                    |
| [`security:secrets`](#security)                 | `gitleaks` sur l'historique git, résultats caviardés.                       |
| [`upgrade`](#upgrade)                           | `build:host` et `build:agent`, puis `la-boiste up --upgrade`, puis `runtimes:clean`.                                        |
| [`install`](#install)                           | Prépare l'hôte (appelle cinq tâches, puis `image:build`). |
| [`setup:dirs`](#setupdirs)                      | Dossiers d'état et `mcp.json` vide.                                         |
| [`grpc:ca`](#grpcca)                            | CA du lien gRPC.                                                            |
| [`ssh:ca`](#sshca)                              | CA SSH de l'hôte.                                                           |
| [`ssh:certificate:renew`](#sshcertificaterenew) | Clé et certificat SSH de l'utilisateur.                                     |
| [`ssh:config`](#sshconfig)                      | Bloc ssh `la-boiste` et `la-boiste-direct`.                                       |
| [`runtimes:clean`](#runtimesclean)              | Supprime le volume des runtimes et relance l'agent-sandbox depuis l'image.
| [`image:build`](#imagebuild)                    | Construit les images de la pile (`docker compose build`), vMCP compris.     |
| [`uninstall`](#uninstall)                       | Supprime la pile, l'état, la config et le bloc ssh.                         |
| [`dotfiles:set`](#dotfilesset)                  | Enregistre le dépôt de dotfiles et reconstruit l'image.                     |
| [`dotfiles:unset`](#dotfilesunset)              | Retire le dépôt de dotfiles et reconstruit l'image.                         |

Les outils épinglés dans `[tools]` : `go`, `node` et `npm:@commitlint/cli` (`ci:commitlint`), `gitleaks` (`security:secrets`), `bats` (suite e2e) et `step` (smallstep, pour `grpc:ca`). `mise install` les installe.

Dans cette page, `<état>` vaut `BOISTE_STATE`, sinon `$XDG_STATE_HOME/boiste`, sinon `~/.local/state/boiste`. `<config>` vaut `$XDG_CONFIG_HOME/boiste`, sinon `~/.config/boiste`.

## build

Compile les paquets Go, puis `bin/la-boiste` (`./cmd/la-boiste`) et `bin/la-boiste-agent` (`./cmd/la-boiste-agent`), avec `-trimpath`. Doit se lancer avant tout le reste : `bin/la-boiste` est le programme que le `ProxyCommand` ssh exécute. Relançable sans risque.

## test

`go vet ./... && go test ./...`.

## lint

`lint` lance `gofmt -l` sur `cmd`, `internal`, `pkg` et `tests` : il échoue et liste les fichiers mal formatés. `lint:fix` lance `gofmt -w` sur les mêmes dossiers. `ci:lint` est le même contrôle que `lint`.

## `test:integration`, `test:e2e`

| Tâche              | Commande                          | Prérequis                                                                                                                                       |
| ------------------ | --------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| `test:integration` | `go test -tags integration ./...` | Docker                                                                                                                                          |
| `test:e2e`         | `tests/e2e/run.sh`                | Docker. La suite utilise son propre projet compose, son port ssh et ses dossiers, à côté d'une installation réelle. Voir `tests/e2e/README.md`. |

## security

`security:secrets` lance `gitleaks git --redact` sur l'historique. `security:audit` lance `govulncheck` (réseau), après `security:secrets`.

## upgrade

Dépend de `build`, puis lance `<dépôt>/bin/la-boiste up --upgrade` : les images sont reconstruites avec `--pull` et les services recréés. Aucun `git pull`. Sans `--force`, `up` est refusé tant qu'une session ssh est ouverte.

## install

Point d'entrée unique pour préparer l'hôte. Chaque tâche appelée peut se relancer sans risque.

| Moment                 | Tâches                                                                   |
| ---------------------- | ------------------------------------------------------------------------ |
| Avant (dépendances)    | `build:host`, `setup:dirs`, `grpc:ca`, `ssh:ca`, `ssh:certificate:renew`, `ssh:config` |
| Après (`depends_post`) | `image:build`                                                            |

Contraintes d'ordre : `ssh:certificate:renew` dépend de `ssh:ca`. `image:build` passe en dernier (`depends_post`). Le script ne fixe aucun autre ordre entre les tâches de la première ligne.

`install` construit d'abord le binaire hôte (`build:host`), puis les images (`image:build`, qui dépend de `build:agent`). Il n'appelle pas `up`. Son dernier message est : `Installation done. Next: bin/la-boiste up`.

## `image:build`

Dépend de `build:agent`. Lance `docker compose build` : toutes les images de la pile sont construites, celle du vMCP comprise. `mcp add` valide `vmcp.yaml` avec cette image, donc `mcp add` marche après `install`, avant le premier `up`.

## uninstall

Liste les volumes `boiste*` qui vont disparaître (dont `agent-work`, le travail de l'agent), puis demande de taper `yes`. Sans cette réponse, la tâche s'arrête (« Cancelled. »). `mise run uninstall -- --yes` saute la question, pour un script. Elle supprime ensuite les conteneurs, les volumes et les images locales (`docker compose down --volumes --remove-orphans --rmi local`), l'état, la config, `~/.ssh/config.d/la-boiste`, le socket `~/.ssh/la-boiste.ctl`, et l'entrée `[127.0.0.1]:<port>` de `~/.ssh/known_hosts` (sinon la réinstallation refuse la nouvelle clé d'hôte). Le lien `~/.local/bin/la-boiste` part s'il pointe sur ce dépôt. Le dépôt et `.env` restent. Elle refuse un chemin d'état ou de config suspect.

## `setup:dirs`

| Lit                                                                      | Écrit                                                                     |
| ------------------------------------------------------------------------ | ------------------------------------------------------------------------- |
| `BOISTE_STATE`, `XDG_STATE_HOME`, `BOISTE_MCP_CONFIG`, `XDG_CONFIG_HOME` | `<état>/share/` (0755), `<état>/vmcp/` (0700), `<config>/mcp.json` (0600) |

`mcp.json` est créé avec `{"mcpServers": {}}` seulement s'il manque. Un fichier existant n'est pas touché.

## `grpc:ca`

Crée la CA du lien gRPC avec `step certificate create "la-boiste gRPC CA" ... --profile root-ca --no-password --insecure --not-after 87600h` (10 ans).

| Écrit                              | Mode                 |
| ---------------------------------- | -------------------- |
| `<état>/run/` et `<état>/run/pki/` | 0700                 |
| `<état>/run/pki/ca.crt`            | par défaut de `step` |
| `<état>/run/pki/ca.key`            | 0600                 |

Si `ca.key` existe déjà, la tâche ne fait rien : elle affiche `gRPC CA already present`. Prérequis : l'outil `step`.

## `ssh:ca`

Crée la CA SSH de l'hôte.

| Écrit                                                                             | Mode |
| --------------------------------------------------------------------------------- | ---- |
| `<état>/secrets/` et `<état>/ssh/`                                                | 0700 |
| `<état>/secrets/ssh-ca` (clé ed25519, sans mot de passe, commentaire `boiste-ca`) | 0600 |
| `<état>/ssh/ca.pub`                                                               | 0644 |

Une CA existante est gardée. `ca.pub` est recalculé seulement s'il manque. La clé privée ne quitte jamais l'hôte.

## `ssh:certificate:renew`

Dépend de `ssh:ca`. Crée la clé utilisateur `<état>/ssh/boiste` (ed25519, sans mot de passe) si elle manque, puis la garde.

Le certificat `<état>/ssh/boiste-cert.pub` est signé seulement s'il manque ou s'il lui reste moins de 30 jours. Sinon la tâche affiche `SSH certificate still valid until <date>: nothing to do`.

Signature : `ssh-keygen -s <état>/secrets/ssh-ca -I boiste-user -n agent -V +365d -O clear -O permit-pty -O permit-agent-forwarding -O permit-port-forwarding`. Le certificat dure 365 jours, son principal est `agent`, et il ne porte aucune autre option.

`la-boiste ssh` refuse un certificat qui a moins de 30 jours : relancer cette tâche règle l'erreur.

## `ssh:config`

Écrit `~/.ssh/config.d/la-boiste` (0644) en l'écrasant à chaque passe, sans copie `.bak`. Contenu : voir [fichiers-d-etat.md](fichiers-d-etat.md#bloc-ssh). Le port est `BOISTE_SSH_PORT`, sinon `2222`. Le `ProxyCommand` pointe vers `<dépôt>/bin/la-boiste`.

Ensuite la tâche regarde `~/.ssh/config`. S'il ne contient aucune ligne `Include ...config.d...`, elle ajoute `Include config.d/*` en tête du fichier (ou crée le fichier en 0600). Le reste du fichier n'est pas modifié. Si `bin/la-boiste` n'existe pas, un avertissement le dit sur stderr : lancer `mise run build`.

## `dotfiles:set`

`mise run dotfiles:set <url>`.

1. Refuse une URL qui contient un espace ou un guillemet, sans rien écrire.
2. Écrit `DOTFILES_REPO="<url>"` dans `<dépôt>/.env` (0600), en remplaçant l'ancienne ligne.
3. Lance `docker compose -f <dépôt>/compose.yaml build agent-sandbox` avec `DOTFILES_STAMP` égal à l'heure courante. L'image importe le dépôt à la construction (`mise bootstrap --from`, table `[dotfiles]` seulement).

La tâche ne recrée pas le conteneur. Il faut ensuite `la-boiste up`. Un dépôt privé en ssh demande un agent SSH actif sur l'hôte pendant la construction, et son hôte doit figurer dans `GIT_KNOWN_HOSTS`. Un échec de l'import fait échouer la construction.

## `dotfiles:unset`

Retire la ligne `DOTFILES_REPO` du `.env`, puis reconstruit l'image de la même façon, sans dépôt.

## Variables lues

`BOISTE_STATE`, `XDG_STATE_HOME`, `BOISTE_MCP_CONFIG`, `XDG_CONFIG_HOME`, `BOISTE_SSH_PORT`, `HOME`. Détail : [variables-d-environnement.md](variables-d-environnement.md).
