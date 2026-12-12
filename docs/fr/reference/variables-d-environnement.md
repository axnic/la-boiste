# Référence : variables d'environnement

Cette page liste les variables d'environnement que le code, `compose.yaml`, les tâches mise et les images lisent, avec leur défaut et leur effet.

Colonne « Où » : `hôte` pour ce qui tourne sur la machine du propriétaire, `conteneur` pour l'agent-sandbox, `compose` pour `docker compose`.

Pages liées : [CLI utilisateur](cli-utilisateur.md), [CLI de l'agent-sandbox](cli-agent-sandbox.md), [compose.yaml](compose.md), [tâches mise](taches-mise.md), [fichiers lus et écrits](fichiers-d-etat.md).

## Chemins

| Variable              | Où              | Lue par                                     | Défaut                                                           | Effet                                                                                                         |
| --------------------- | --------------- | ------------------------------------------- | ---------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| `BOISTE_ROOT`         | hôte            | `boiste`                                    | premier dossier au-dessus du binaire qui contient `compose.yaml` | Racine du dépôt. Dans l'agent-sandbox (`BOISTE_INSIDE=1`), son absence n'est pas une erreur.                  |
| `BOISTE_STATE`        | hôte, compose   | `boiste`, superviseur, tâches mise, compose | `$XDG_STATE_HOME/boiste`, sinon `~/.local/state/boiste`          | Dossier d'état. Le superviseur lancé par `boiste` le reçoit toujours. Doit être un chemin absolu.             |
| `BOISTE_MCP_CONFIG`   | hôte            | `boiste`, `setup:dirs`                      | `<config>/mcp.json`                                              | Emplacement de `mcp.json`.                                                                                    |
| `BOISTE_CONFIG`       | hôte            | `boiste`                                    | `<config>/config.json`                                           | Emplacement de `config.json` (registres).                                                                     |
| `BOISTE_BUILDKIT_DIR` | hôte, compose   | `boiste`, compose                           | `$XDG_CONFIG_HOME/boiste/buildkit`                               | Dossier de `buildkitd.toml`, généré par `boiste`, monté en lecture seule sur `/etc/buildkit` dans `buildkit`. |
| `BOISTE_ZOT_DIR`      | hôte, compose   | `boiste`, compose                           | `<config>/zot`                                                   | Dossier des fichiers de zot, monté dans `registry`.                                                           |
| `BOISTE_CREDS_DIR`    | hôte            | `boiste`                                    | `<config>/creds`                                                 | Dossier des tokens `static`.                                                                                  |
| `XDG_STATE_HOME`      | hôte, compose   | `boiste`, tâches mise, compose              | `~/.local/state`                                                 | Base du dossier d'état.                                                                                       |
| `XDG_CONFIG_HOME`     | hôte, compose   | `boiste`, tâches mise, compose              | `~/.config`                                                      | Base de `<config>`.                                                                                           |
| `HOME`                | hôte, conteneur | `boiste`, `motd`, compose                   |                                                                  | Base des chemins par défaut et de `~/.ssh`. Dans le conteneur, base de `~/work` pour la bannière.             |

`<config>` vaut `$XDG_CONFIG_HOME/boiste`, sinon `~/.config/boiste`.

## Comportement de `boiste` et du superviseur

| Variable              | Où              | Lue par                                      | Défaut                                                                 | Effet                                                                                                                                                                                                                            |
| --------------------- | --------------- | -------------------------------------------- | ---------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `BOISTE_IDLE_MINUTES` | hôte            | `supervisor run`                             | `30`                                                                   | Minutes sans session avant l'arrêt de l'agent-sandbox. `0` : jamais. Une valeur non entière ou négative empêche le démarrage. Le superviseur hérite de l'environnement du processus qui le lance (`boiste ssh`, `wake` ou `up`). |
| `BOISTE_SSH_PORT`     | hôte, compose   | `boiste ssh`, `ssh:config`, compose          | `2222`                                                                 | Port de l'hôte où `guard` publie sshd. Une valeur qui n'est pas un numéro de port est ignorée par `boiste`.                                                                                                                      |
| `BOISTE_VMCP_IMAGE`   | hôte            | `mcp add`, `mcp remove`                      | `boiste-vmcp:0.68.0`                                                   | Image où `thv vmcp validate` contrôle `vmcp.yaml`. `compose.yaml` s'en sert aussi pour nommer l'image du service `vmcp`, que `mise run install` construit puis que `boiste up` reconstruit à chaque appel.                       |
| `BOISTE_PROJECT`      | compose         | compose                                      | `boiste`                                                               | Nom du projet compose et du réseau. `COMPOSE_PROJECT_NAME` l'emporte sur le nom du projet, pas sur celui du réseau : les deux se règlent ensemble.                                                                               |
| `GCLOUD_BIN`          | hôte            | `registry refresh`, `status`, `add`, `token` | cherché dans `/opt/homebrew/bin`, `/usr/local/bin`, `/usr/bin`, `/bin` | Chemin de `gcloud` pour le module `gcr`. Le `PATH` n'est pas lu.                                                                                                                                                                 |
| `GH_BIN`              | hôte            | idem                                         | même liste                                                             | Chemin de `gh` pour le module `gh`.                                                                                                                                                                                              |
| `NO_COLOR`            | hôte            | `boiste`                                     | non définie                                                            | Une valeur non vide supprime les couleurs.                                                                                                                                                                                       |
| `SSH_AUTH_SOCK`       | hôte, conteneur | ssh                                          |                                                                        | Agent SSH transmis.                                                                                                                                                                                                              |

## Conteneur agent-sandbox

| Variable                          | Posée par                                                      | Lue par                                             | Effet                                                                                                                                   |
| --------------------------------- | -------------------------------------------------------------- | --------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `BOISTE_INSIDE`                   | compose (`1`), et `/etc/boiste-agent.sh` pour les sessions ssh | `boiste-agent`                                      | Indique qu'on est dans l'agent-sandbox.                                                                                                 |
| `BOISTE_CLIENT_DIRS`              | `compose.override.yaml`                                        | entrypoint                                          | Dossiers (séparés par des espaces) créés et donnés à `agent`.                                                                           |
| `BOISTE_RELAY_IGNORE_EXE`         | `compose.override.yaml`                                        | superviseur (via un script lancé dans le conteneur) | Motif `find -lname` : les écoutes des processus dont l'exécutable correspond ne sont pas relayées. Vide : aucun processus n'est ignoré. |
| `GIT_USER_NAME`, `GIT_USER_EMAIL` | compose, depuis `.env`                                         | entrypoint                                          | Auteur des commits.                                                                                                                     |
| `GIT_SIGNING_KEY`                 | compose, depuis `.env`                                         | entrypoint                                          | Clé publique qui signe les commits. Vide : pas de signature.                                                                            |
| `GIT_PUSH_KEY`                    | compose, depuis `.env`                                         | entrypoint                                          | Clé publique de `git push`. Vide, ou égale à `GIT_SIGNING_KEY` : ssh prend les clés de l'agent transmis.                                |
| `CLAUDE_CONFIG_DIR`               | entrypoint (`/home/agent/.claude`)                             | Claude                                              | Place `.claude.json` dans le volume `claude-home`.                                                                                      |
| `DISABLE_AUTOUPDATER`             | entrypoint (`1`)                                               | Claude                                              | Pas de mise à jour automatique : la version vient de mise.                                                                              |

## Fichier `.env` (racine du dépôt)

Compose lit `.env`. `mise run git:identity` et `mise run dotfiles:set` l'écrivent, en 0600. Chaque ligne a la forme `CLE="valeur"`. Git l'ignore.

| Clé                                                                  | Effet                                                                                                                   |
| -------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| `GIT_USER_NAME`, `GIT_USER_EMAIL`, `GIT_SIGNING_KEY`, `GIT_PUSH_KEY` | Identité git de l'agent-sandbox (voir plus haut).                                                                       |
| `DOTFILES_REPO`                                                      | Dépôt de dotfiles (format mise) importé à la construction de l'image. Vide : aucun.                                     |
| `GIT_KNOWN_HOSTS`                                                    | Lignes `known_hosts` écrites dans `/etc/ssh/ssh_known_hosts` de l'image. Vide : l'image ne fait confiance à aucun hôte. |
| `DOTFILES_STAMP`                                                     | Pas dans `.env` : posée par les tâches `dotfiles:set` et `dotfiles:unset` pour forcer la reconstruction de la couche.   |

## Tests

| Variable                        | Effet                                                                                                                                                                                                                                                                                |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `BOISTE_HUBCHECK_IMAGE`         | Lue seulement par un test d'intégration du superviseur (`supervisor_integration_test.go`).                                                                                                                                                                                           |
| Variables de `tests/e2e/run.sh` | La suite pose `BOISTE_ROOT`, `BOISTE_STATE`, `BOISTE_MCP_CONFIG`, `BOISTE_CONFIG`, `BOISTE_ZOT_DIR`, `BOISTE_BUILDKIT_DIR`, `BOISTE_CREDS_DIR`, `BOISTE_PROJECT`, `BOISTE_SSH_PORT`, `BOISTE_VMCP_IMAGE`, `HOME`, `XDG_*` vers des dossiers temporaires. Voir `tests/e2e/README.md`. |

## Image du vMCP

`TOOLHIVE_SKIP_UPDATE_CHECK=true` est fixée dans l'image du vMCP : `thv` ne contacte aucun serveur pour chercher une mise à jour.
