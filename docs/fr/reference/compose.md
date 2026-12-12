# Référence : compose.yaml

Cette page décrit le fichier `compose.yaml` à la racine du dépôt : le projet, le réseau, les huit services, leurs droits, leurs volumes et leurs ports.

Compose est l'outil `docker compose`, qui lance plusieurs conteneurs à partir d'un fichier. Le superviseur et `boiste up` l'appellent toujours avec `-f <dépôt>/compose.yaml`, et ajoutent `-f compose.override.yaml` si ce fichier existe à côté.

Pages liées : [variables d'environnement](variables-d-environnement.md), [fichiers lus et écrits](fichiers-d-etat.md), [l'agent-sandbox](../explanation/lieux/agent-sandbox.md), [guard](../explanation/composants/guard.md), [Docker](../explanation/composants/docker.md), [BuildKit](../explanation/composants/buildkit.md), [registre](../explanation/composants/registry.md), [vMCP](../explanation/composants/vmcp.md).

## Projet et réseau

| Élément                   | Valeur                                                                                      |
| ------------------------- | ------------------------------------------------------------------------------------------- |
| Nom du projet             | `${BOISTE_PROJECT:-boiste}`. Les conteneurs, les volumes et les images suivent ce nom.      |
| Réseau `default`          | Nommé `${BOISTE_PROJECT:-boiste}`. Le nom est fixe pour qu'aucun autre projet ne le prenne. |
| Réseau de l'agent-sandbox | Pas de réseau propre : `network_mode: service:guard`. Il partage le réseau de `guard`.      |

## Services

| Service         | Image                                                                               | Redémarrage      | Dépend de                                                                 |
| --------------- | ----------------------------------------------------------------------------------- | ---------------- | ------------------------------------------------------------------------- |
| `guard`         | construite depuis `images/guard`                                                    | `unless-stopped` | rien                                                                      |
| `agent-sandbox` | construite depuis `images/agent-sandbox/Dockerfile` (contexte : la racine du dépôt) | `unless-stopped` | `guard` (en bonne santé), `buildkit` (démarré), `docker` (en bonne santé) |
| `mcp-boiste`    | construite depuis `images/mcp-boiste` (contexte : la racine du dépôt)               | `unless-stopped` | rien                                                                      |
| `vmcp`          | construite depuis `images/vmcp`                                                     | `unless-stopped` | rien                                                                      |
| `registry`      | `ghcr.io/project-zot/zot:v2.1.23` (fixée par empreinte)                             | `unless-stopped` | rien                                                                      |
| `buildkit`      | `moby/buildkit:v0.35.1-rootless` (fixée par empreinte)                              | `unless-stopped` | rien                                                                      |
| `docker-guard`  | construite depuis `images/guard`                                                    | `unless-stopped` | rien                                                                      |
| `docker`        | `docker:28-dind-rootless` (fixée par empreinte), construite depuis `images/docker`  | `unless-stopped` | `docker-guard` (en bonne santé)                                           |

Services que `boiste up` et le superviseur démarrent :

- `guard` ;
- `agent-sandbox` ;
- `registry` ;
- `buildkit` ;
- `docker` et `docker-guard` ;
- `vmcp`, seulement si `<état>/vmcp/vmcp.yaml` existe.

Le superviseur les nomme tous dans la commande compose, pour `up` comme pour un réveil par `ssh`.

### guard

| Clé            | Valeur                                                                                                   |
| -------------- | -------------------------------------------------------------------------------------------------------- |
| Nom de machine | `boiste`                                                                                                 |
| Utilisateur    | `0:0`, avec `init: true`                                                                                 |
| Capacités      | `cap_drop: [ALL]`, `cap_add: [NET_ADMIN]`                                                                |
| `security_opt` | `no-new-privileges:true`                                                                                 |
| `extra_hosts`  | `host.docker.internal:host-gateway`                                                                      |
| Ports publiés  | `127.0.0.1:${BOISTE_SSH_PORT:-2222}:22` (sshd) et `127.0.0.1:4484:4484` (serveur gRPC de `boiste-agent`) |
| Test de santé  | `test -f /run/guard.ready`, toutes les 2 s, délai de 3 s, 30 essais                                      |

Pourquoi `NET_ADMIN` : le guard pose la règle `iptables -I OUTPUT -d <adresse> -j REJECT`. `<adresse>` est l'adresse de `host.docker.internal` dans le conteneur, résolue au démarrage. Cette règle refuse à l'agent-sandbox l'accès au loopback de l'hôte. Le fichier `/run/guard.ready` n'est écrit qu'une fois la règle posée, donc l'agent-sandbox démarre toujours après la règle. Si `host.docker.internal` ne se résout pas, le guard sort en erreur sans poser de règle.

L'adresse vaut `0.250.250.254` avec Docker Desktop, et l'adresse que Docker donne à `host-gateway` sous Linux. Non vérifié sur un Linux réel.

### agent-sandbox

| Clé                        | Valeur                                                                                                                                   |
| -------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| Réseau                     | `service:guard` : aucun port propre, pas de `NET_ADMIN`. Il ne peut pas retirer la règle du guard.                                       |
| Capacités                  | `cap_drop: [ALL]`, `cap_add: [CHOWN, DAC_OVERRIDE, SETUID, SETGID, SYS_CHROOT, KILL, AUDIT_WRITE, FOWNER]` (huit capacités)              |
| `security_opt`             | `no-new-privileges:true`                                                                                                                 |
| Test de santé (Dockerfile) | sshd répond sur `127.0.0.1:22` et une route par défaut existe. Toutes les 30 s, délai de 3 s.                                            |
| Arguments de construction  | `GIT_KNOWN_HOSTS`, `DOTFILES_REPO`, `DOTFILES_STAMP`, et `ssh: default` (l'agent SSH de l'hôte, pour cloner un dépôt de dotfiles privé). |
| Utilisateur de connexion   | `agent` (uid 1000), shell zsh. Connexion par certificat SSH seulement.                                                                   |
| Utilisateur du serveur     | `boiste-agent`, utilisateur système sans shell, qui lance `boiste-agent _ serve`.                                                        |

Ce que l'agent-sandbox n'a pas : aucun identifiant de registre (il ne peut rien pousser), aucun accès direct au loopback de l'hôte, aucun port publié par lui-même, aucune clé privée de CA SSH. Il garde l'accès à internet et au réseau local.

Variables d'environnement du conteneur :

| Variable          | Valeur                                                        |
| ----------------- | ------------------------------------------------------------- |
| `BOISTE_INSIDE`   | `1`                                                           |
| `GIT_SIGNING_KEY` | Lue de `.env`. Vide : les commits ne sont pas signés.         |
| `GIT_USER_NAME`   | Lue de `.env`.                                                |
| `GIT_USER_EMAIL`  | Lue de `.env`.                                                |
| `GIT_PUSH_KEY`    | Lue de `.env`. Vide : ssh prend les clés de l'agent transmis. |

À chaque démarrage, l'entrypoint réécrit `~/.config/git/config` avec ces valeurs :

- le nom et l'email, s'ils sont donnés ;
- la signature (`gpg.format ssh`, `commit.gpgsign`, `tag.gpgsign`, `allowed_signers`) seulement si `GIT_SIGNING_KEY` est donnée ;
- `core.sshCommand` avec la clé `~/.ssh/boiste-push.pub` seulement si `GIT_PUSH_KEY` est donnée et diffère de `GIT_SIGNING_KEY`.

Volumes et montages :

| Source                  | Cible                        | Mode          |
| ----------------------- | ---------------------------- | ------------- |
| `agent-work` (volume)   | `/home/agent/work`           | écriture      |
| `claude-home` (volume)  | `/home/agent/.claude`        | écriture      |
| `ssh-hostkeys` (volume) | `/etc/ssh/keys`              | écriture      |
| `<état>/run/pki/ca.crt` | `/etc/boiste/pki/ca.crt`     | lecture seule |
| `<état>/run/pki/ca.key` | `/etc/boiste/private/ca.key` | lecture seule |
| `<état>/share`          | `/run/boiste`                | lecture seule |
| `<état>/ssh/ca.pub`     | `/etc/ssh/boiste-ca.pub`     | lecture seule |

Les montages de `ca.crt` et de `ca.key` ont `create_host_path: false` : un fichier absent arrête `up` au lieu de créer un dossier à sa place. La clé `ca.key` est montée seule, dans un dossier que seul root peut ouvrir. Détails : [fichiers-d-etat.md](fichiers-d-etat.md#runpki).

Le volume `ssh-hostkeys` garde la clé d'hôte de sshd et `/etc/machine-id`.

### vmcp

| Clé            | Valeur                                                                     |
| -------------- | -------------------------------------------------------------------------- |
| Commande       | `thv vmcp serve --config /etc/boiste/vmcp.yaml --host 0.0.0.0 --port 4483` |
| Capacités      | `cap_drop: [ALL]`                                                          |
| `security_opt` | `no-new-privileges:true`                                                   |
| `extra_hosts`  | `host.docker.internal:host-gateway` (pour joindre les MCP de l'hôte)       |
| Ports publiés  | aucun                                                                      |
| Volume         | `<état>/vmcp` vers `/etc/boiste`, lecture seule                            |

Le vMCP n'a aucune authentification : `incomingAuth.type` vaut `anonymous` dans `vmcp.yaml`. Tout processus de l'agent-sandbox peut l'appeler. Seul le réseau compose y mène, car aucun port n'est publié.

### registry

| Clé                  | Valeur                                                                                                                                        |
| -------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| Port                 | `5000`, aucun port publié                                                                                                                     |
| Volumes              | `registry-data` vers `/var/lib/registry` ; `BOISTE_ZOT_DIR` (défaut `<config>/zot`) vers `/etc/zot`, lecture seule, `create_host_path: false` |
| Test de santé Docker | aucun. L'agent sonde zot en HTTP (`status` et bannière), le superviseur lit l'état du conteneur.                                              |

`registry` est le seul service qui monte les tokens (`credentials.json`). Le dossier est monté en entier : un fichier monté garderait l'ancien fichier après un renommage atomique.

### buildkit

| Clé            | Valeur                                                                                                                                                                                              |
| -------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Commande       | `--addr tcp://0.0.0.0:1234 --oci-worker-no-process-sandbox --config /etc/buildkit/buildkitd.toml`                                                                                                   |
| `security_opt` | `seccomp=unconfined`, `apparmor=unconfined`                                                                                                                                                         |
| Volumes        | `buildkit-cache` vers `/home/user/.local/share/buildkit` ; `${BOISTE_BUILDKIT_DIR:-<config>/buildkit}` vers `/etc/buildkit`, lecture seule (dossier généré par `boiste`, contient `buildkitd.toml`) |
| Ports publiés  | aucun                                                                                                                                                                                               |

Pourquoi `seccomp` et `apparmor` sont désactivés : BuildKit sans root a besoin de créer des espaces de noms d'utilisateur (user namespaces), que le profil par défaut de Docker bloque. Ce service n'a pas `cap_drop` : il garde les capacités par défaut de Docker. `buildkitd.toml` déclare `registry:5000` en HTTP simple.

## Ports

| Hôte                                 | Service | Port du conteneur                     |
| ------------------------------------ | ------- | ------------------------------------- |
| `127.0.0.1:2222` (`BOISTE_SSH_PORT`) | `guard` | 22 (sshd de l'agent-sandbox)          |
| `127.0.0.1:4484`                     | `guard` | 4484 (serveur gRPC de `boiste-agent`) |

Sur le réseau compose seulement : `vmcp:4483`, `registry:5000`, `buildkit:1234`.

## Volumes nommés

`registry-data`, `agent-work`, `claude-home`, `ssh-hostkeys`, `buildkit-cache`, `docker-sock`, `docker-data`, plus ceux d'un `compose.override.yaml`. `boiste down` ne supprime aucun volume.

## compose.override.yaml

Un fichier `compose.override.yaml` posé à côté de `compose.yaml` s'ajoute à lui. Compose le lit de lui-même quand on ne donne pas `-f`, et `boiste` l'ajoute à ses appels. Git l'ignore. Un client y met ses volumes et ses variables pour `agent-sandbox`.

| Variable                  | Effet                                                                                 |
| ------------------------- | ------------------------------------------------------------------------------------- |
| `BOISTE_CLIENT_DIRS`      | Liste (séparée par des espaces) de dossiers que l'entrypoint crée et donne à `agent`. |
| `BOISTE_RELAY_IGNORE_EXE` | Motif `find -lname` des exécutables dont les écoutes ne sont pas relayées.            |

Exemple complet : `override/` (une surcouche pour un client).

## Variables lues par compose

| Variable                                                             | Effet                                                                                                                        | Défaut                                                |
| -------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- |
| `BOISTE_PROJECT`                                                     | Nom du projet et du réseau.                                                                                                  | `boiste`                                              |
| `BOISTE_STATE`                                                       | Dossier d'état monté.                                                                                                        | `${XDG_STATE_HOME:-${HOME}/.local/state}/boiste`      |
| `BOISTE_ZOT_DIR`                                                     | Dossier de zot.                                                                                                              | `${XDG_CONFIG_HOME:-${HOME}/.config}/boiste/zot`      |
| `BOISTE_BUILDKIT_DIR`                                                | Dossier de `buildkitd.toml`, monté dans `buildkit`.                                                                          | `${XDG_CONFIG_HOME:-${HOME}/.config}/boiste/buildkit` |
| `BOISTE_VMCP_IMAGE`                                                  | Nom de l'image du service `vmcp`.                                                                                            | `boiste-vmcp:0.68.0`                                  |
| `XDG_STATE_HOME`, `XDG_CONFIG_HOME`, `HOME`                          | Servent à calculer les défauts ci-dessus quand `BOISTE_STATE`, `BOISTE_ZOT_DIR` et `BOISTE_BUILDKIT_DIR` ne sont pas posées. | voir ces variables                                    |
| `BOISTE_SSH_PORT`                                                    | Port publié par `guard` pour sshd.                                                                                           | `2222`                                                |
| `GIT_USER_NAME`, `GIT_USER_EMAIL`, `GIT_SIGNING_KEY`, `GIT_PUSH_KEY` | Identité git de l'agent-sandbox.                                                                                             | vide                                                  |
| `GIT_KNOWN_HOSTS`, `DOTFILES_REPO`, `DOTFILES_STAMP`                 | Arguments de construction de l'image de l'agent-sandbox.                                                                     | vide                                                  |

`BOISTE_IDLE_MINUTES` n'est pas lue par compose : le superviseur la lit.
