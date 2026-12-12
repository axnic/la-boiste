# Référence : fichiers lus et écrits

Cette page liste les fichiers que `boiste`, le superviseur et les tâches mise lisent ou écrivent, avec leur propriétaire, leur mode et leur format.

Trois dossiers reviennent souvent :

| Nom dans cette page | Valeur                                                                                                         |
| ------------------- | -------------------------------------------------------------------------------------------------------------- |
| `<état>`            | `BOISTE_STATE`, sinon `$XDG_STATE_HOME/boiste`, sinon `~/.local/state/boiste`.                                 |
| `<config>`          | `$XDG_CONFIG_HOME/boiste`, sinon `~/.config/boiste`.                                                           |
| `<dépôt>`           | La racine du dépôt (`BOISTE_ROOT`, sinon le premier dossier au-dessus du binaire qui contient `compose.yaml`). |

Tous ces fichiers sont sur l'hôte, hors de l'agent-sandbox, sauf ce qui est dit.

Pages liées : [variables d'environnement](variables-d-environnement.md), [tâches mise](taches-mise.md), [compose.yaml](compose.md), [CLI utilisateur](cli-utilisateur.md), [composant superviseur](../explanation/composants/superviseur.md).

## Règles d'écriture

| Règle                                                                                                             | Fichiers                                                               |
| ----------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| Écriture atomique (fichier temporaire puis renommage), avec copie `<fichier>.bak` de l'ancien contenu, même mode. | `mcp.json`, `config.json`, `vmcp.yaml`, `zot/config.json`              |
| Écriture atomique sans copie `.bak` (une ancienne copie ne doit pas rester sur le disque).                        | `zot/credentials.json`, `zot/htpasswd`, `creds/<hôte>`, `share/status` |

`ResolvePaths` ne crée aucun dossier. Chaque commande crée ce dont elle a besoin.

## Vue d'ensemble

| Chemin                             | Écrit par                                                                                                   | Lu par                                    | Mode                              | Format                 |
| ---------------------------------- | ----------------------------------------------------------------------------------------------------------- | ----------------------------------------- | --------------------------------- | ---------------------- |
| `<état>/supervisor.sock`           | superviseur                                                                                                 | `boiste`                                  | 0600                              | socket Unix, API gRPC  |
| `<état>/supervisor.sock.lock`      | superviseur                                                                                                 | superviseur                               | 0600                              | verrou `flock`         |
| `<état>/supervisor.log`            | superviseur (stderr, ajout)                                                                                 | l'utilisateur                             | 0600                              | texte daté             |
| `<état>/forward.sock`              | maître ssh du relais de ports                                                                               | superviseur                               |                                   | socket de contrôle ssh |
| `<état>/forward-master.log`        | maître ssh du relais                                                                                        | l'utilisateur                             |                                   | journal ssh            |
| `<état>/share/status`              | superviseur                                                                                                 | personne (voir plus bas)                  | 0644                              | JSON                   |
| `<état>/vmcp/vmcp.yaml`            | `mcp add`, `mcp remove`                                                                                     | vMCP (monté en lecture seule)             | 0600 (dossier 0700)               | YAML                   |
| `<état>/run/pki/ca.crt`            | `mise run grpc:ca`                                                                                          | superviseur, agent-sandbox                |                                   | certificat PEM         |
| `<état>/run/pki/ca.key`            | `mise run grpc:ca`                                                                                          | superviseur ; agent-sandbox (root)        | 0600 (dossier 0700)               | clé PEM                |
| `<état>/secrets/ssh-ca`            | `mise run ssh:ca`                                                                                           | `mise run ssh:certificate:renew`          | 0600 (dossier 0700)               | clé OpenSSH ed25519    |
| `<état>/ssh/ca.pub`                | `mise run ssh:ca`                                                                                           | sshd de l'agent-sandbox                   | 0644 (dossier 0700)               | clé publique OpenSSH   |
| `<état>/ssh/boiste`, `boiste.pub`  | `mise run ssh:certificate:renew`                                                                            | ssh                                       | 0600 / par défaut de `ssh-keygen` | clé OpenSSH ed25519    |
| `<état>/ssh/boiste-cert.pub`       | `mise run ssh:certificate:renew`                                                                            | ssh, `boiste ssh`                         | par défaut de `ssh-keygen`        | certificat OpenSSH     |
| `<config>/mcp.json`                | `mise run setup:dirs`, `mcp add`, `mcp remove`                                                              | `mcp`, superviseur                        | 0600                              | JSON                   |
| `<config>/config.json`             | `registry add`, `registry remove`                                                                           | `registry`                                | 0600                              | JSON                   |
| `<config>/zot/config.json`         | `registry add`, `registry remove`, `up`                                                                     | zot                                       | 0600 (dossier 0700)               | JSON                   |
| `<config>/zot/credentials.json`    | `registry refresh`, `registry add`, `registry remove`, `registry token`, `up` (si un fichier de zot manque) | zot                                       | 0600                              | JSON                   |
| `<config>/zot/htpasswd`            | `registry add`, `registry remove`, `up`                                                                     | zot                                       | 0600                              | texte, vide            |
| `<config>/buildkit/buildkitd.toml` | `registry add`, `registry remove`, `up`                                                                     | BuildKit (dossier monté en lecture seule) | 0644                              | TOML, généré           |
| `<config>/creds/<hôte>`            | `registry add --creds static`, `registry token`                                                             | `registry refresh`, `registry status`     | 0600 (dossier 0700)               | texte                  |
| `~/.ssh/config.d/boiste`           | `mise run ssh:config`                                                                                       | ssh                                       | 0644                              | config ssh             |
| `<dépôt>/.env`                     | `mise run git:identity`, `dotfiles:set`, `dotfiles:unset`                                                   | compose                                   | 0600                              | `CLE="valeur"`         |
| `<dépôt>/compose.override.yaml`    | l'utilisateur                                                                                               | compose, `boiste`                         |                                   | YAML                   |

Les variables `BOISTE_MCP_CONFIG`, `BOISTE_CONFIG`, `BOISTE_ZOT_DIR`, `BOISTE_BUILDKIT_DIR` et `BOISTE_CREDS_DIR` déplacent respectivement `mcp.json`, `config.json`, `zot/`, `buildkit/` et `creds/`.

## Dans l'agent-sandbox

| Chemin dans le conteneur     | Source                  | Mode                      | Contenu                                                       |
| ---------------------------- | ----------------------- | ------------------------- | ------------------------------------------------------------- |
| `/run/boiste`                | `<état>/share`          | lecture seule             | `status`. Aucun token. L'agent-sandbox ne lit pas ce fichier. |
| `/etc/boiste/pki/ca.crt`     | `<état>/run/pki/ca.crt` | lecture seule             | Certificat de la CA du lien gRPC.                             |
| `/etc/boiste/private/ca.key` | `<état>/run/pki/ca.key` | lecture seule             | Clé de la CA. Le dossier est en 0700, à root.                 |
| `/run/boiste-agent/ca.key`   | copie de l'entrypoint   | 0600, `boiste-agent`      | Seule copie lisible par le serveur de l'agent.                |
| `/run/boiste-cli`            | écrit par le serveur    | 0755 (fichiers à `agent`) | `agent-cli.crt` et `agent-cli.key`.                           |
| `/etc/ssh/boiste-ca.pub`     | `<état>/ssh/ca.pub`     | lecture seule             | Moitié publique de la CA SSH.                                 |

Jamais dans l'agent-sandbox : `<état>/secrets/ssh-ca`, `<config>/zot/` (monté seulement dans `registry`), `<config>/buildkit/` (monté seulement dans `buildkit`), `<config>/creds/`, `<config>/config.json`.

## share/status

Écrit par le superviseur à chaque tour (15 secondes) et après chaque `Refresh`. Il contient des noms et des états, jamais un identifiant. Une écriture qui échoue est journalisée et le tour continue.

```json
{
  "started": "2026-12-06T17:00:00Z",
  "updated_at": "2026-12-06T17:42:00Z",
  "sessions": 1,
  "sandbox": { "state": "running" },
  "registry": { "state": "running" },
  "vmcp": {
    "state": "running",
    "backends": [{ "name": "echo", "state": "healthy" }]
  }
}
```

| Champ                             | Valeurs                                                                                             |
| --------------------------------- | --------------------------------------------------------------------------------------------------- |
| `sandbox.state`, `registry.state` | `running`, `stopped`, `unknown` (docker ne répond pas).                                             |
| `vmcp.state`                      | `none` quand aucun backend n'est relié ; sinon `running`, `stopped` ou `unknown`.                   |
| `vmcp.backends[].state`           | La santé du vMCP (`healthy`, `unhealthy`, `degraded`...) ; `unknown` quand le vMCP ne la donne pas. |
| `updated_at`                      | Change à chaque écriture.                                                                           |

## supervisor.sock et supervisor.sock.lock

Le socket est l'API gRPC du superviseur. Il est créé en 0600. Le superviseur ferme toute connexion dont l'utilisateur est différent du sien. Il n'a pas de TLS. Son chemin fait au plus 103 octets (limite de macOS) : un état trop long est refusé au démarrage.

Le verrou est un `flock` exclusif tenu pendant toute la vie du superviseur. Un second superviseur sort avec `superviseur déjà lancé`. Après un arrêt brutal, le noyau libère le verrou, et le superviseur suivant supprime le socket resté sur place.

## supervisor.log

Une ligne par événement : `<date ISO 8601 avec fuseau> <message>`. Messages : [ux/supervisor.md](ux/supervisor.md).

## vmcp.yaml

Fichier généré. Il ne se modifie pas à la main. En-tête fixe :

| Clé                              | Valeur                                       |
| -------------------------------- | -------------------------------------------- |
| `name`                           | `boiste`                                     |
| `groupRef`                       | `boiste`                                     |
| `incomingAuth.type`              | `anonymous`                                  |
| `outgoingAuth.source`            | `inline`                                     |
| `aggregation.conflictResolution` | `prefix`, avec `prefixFormat: "{workload}_"` |

Puis un backend par entrée de `mcp.json`, triés par nom :

```yaml
backends:
  - name: echo
    url: "http://host.docker.internal:8200/mcp"
    transport: streamable-http
```

`transport` vaut `sse` pour une entrée `type: sse`, sinon `streamable-http`. Le fichier n'existe que s'il y a au moins un backend. `mcp remove` du dernier backend le renomme en `vmcp.yaml.bak`. `incomingAuth.type: anonymous` veut dire que le vMCP n'exige aucune authentification.

## mcp.json

```json
{
  "mcpServers": {
    "echo": { "type": "http", "url": "http://host.docker.internal:8200/mcp" }
  }
}
```

`mcp add` écrit `type` et `url`. Les entrées lues peuvent aussi porter `command` (ignorée), `headers` (refusé sur une entrée `url`) et `disabled` (ignorée). Les autres clés du document sont gardées telles quelles.

## config.json

```json
{
  "version": 2,
  "registries": [
    {
      "host": "europe-west9-docker.pkg.dev",
      "prefixes": ["projet/depot"],
      "creds": "gcr"
    }
  ],
  "creds": { "static": { "hosts": { "ghcr.io": {} } } }
}
```

| Champ                   | Valeur                                            |
| ----------------------- | ------------------------------------------------- |
| `registries[].host`     | Hôte du registre.                                 |
| `registries[].prefixes` | Chemins complets (`projet` ou `projet/dépôt`).    |
| `registries[].creds`    | `gcr`, `gh`, `static`, ou absent (accès anonyme). |
| `creds.static.hosts`    | Hôtes déclarés avec le module `static`.           |

Aucun token n'est écrit dans ce fichier. Les clés que `boiste` ne gère pas sont gardées.

## zot/config.json, zot/credentials.json et zot/htpasswd

`zot/config.json` est généré à partir de `config.json` :

- stockage dans `/var/lib/registry`, avec nettoyage (`gc`) ;
- écoute sur `0.0.0.0:5000` ;
- authentification `htpasswd` avec un fichier vide : personne ne peut écrire ;
- une règle d'accès `anonymousPolicy: read` pour chaque préfixe (et ce qu'il contient) ;
- une règle `**` toujours présente, sans droit pour personne : un dépôt non déclaré est refusé ;
- l'extension `sync` en mode `onDemand`, avec `credentialsFile: /etc/zot/credentials.json`.

`zot/credentials.json` associe un hôte à un identifiant :

```json
{
  "europe-west9-docker.pkg.dev": {
    "username": "oauth2accesstoken",
    "password": "<token>"
  }
}
```

Noms d'utilisateur : `oauth2accesstoken` (`gcr`), `token` (`gh` et `static`).

Seul le service `registry` monte ce dossier. `registry refresh` écrit `credentials.json`, puis met à jour la date de `zot/config.json`, ce qui fait relire les tokens à zot. Un hôte qui n'est plus déclaré perd son token à l'écriture suivante. `zot` refuse de démarrer sans `credentials.json` : les écritures du CLI créent le fichier, vide au minimum.

## creds/<hôte>

Un fichier par hôte `static` : le token, suivi d'un saut de ligne. Un fichier dont les droits dépassent 0600 est signalé par `registry status` (`droits trop larges (chmod 600)`).

## run/pki

`ca.crt` et `ca.key` : la CA du lien gRPC, créée une fois par `mise run grpc:ca` (smallstep `step`, valable 10 ans, clé sans mot de passe). Elle n'est ni dans `share/` ni dans le dépôt.

La clé est en 0600. `boiste` la refuse si d'autres utilisateurs peuvent la lire ou si elle appartient à un autre utilisateur.

Dans l'agent-sandbox, la clé est montée sur `/etc/boiste/private/ca.key`, dans un dossier 0700 de root. L'entrypoint, qui tourne en root, la copie dans `/run/boiste-agent/ca.key` (0600, propriétaire `boiste-agent`). C'est la seule copie lisible par le serveur de l'agent. L'utilisateur `agent` ne peut ni lister ni ouvrir ces deux emplacements.

Pourquoi : la clé signe les certificats du lien gRPC. Qui la lit peut parler à la place du superviseur.

Le superviseur et le serveur de l'agent s'émettent chacun un certificat de 6 heures à partir de la CA. Ces certificats restent en mémoire, sauf celui du CLI de l'agent-sandbox, écrit dans `/run/boiste-cli`.

## CA SSH et clés SSH

| Fichier                           | Rôle                                                                                                                                                              |
| --------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `<état>/secrets/ssh-ca`           | Clé privée de la CA SSH. Aucun conteneur ne la monte.                                                                                                             |
| `<état>/ssh/ca.pub`               | Moitié publique. sshd l'utilise comme `TrustedUserCAKeys`.                                                                                                        |
| `<état>/ssh/boiste`, `boiste.pub` | Clé de l'utilisateur.                                                                                                                                             |
| `<état>/ssh/boiste-cert.pub`      | Certificat de l'utilisateur : 365 jours, principal `agent`, options `permit-pty`, `permit-agent-forwarding`, `permit-port-forwarding`, rien d'autre (`-O clear`). |

`boiste ssh` lit le certificat et ne le signe jamais. Voir [taches-mise.md](taches-mise.md) pour la signature.

## Bloc ssh

`~/.ssh/config.d/boiste` définit deux hôtes.

| Hôte            | Contenu                                                                                                                                                                                                                                                                                                                                                                                 |
| --------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `boiste`        | `HostName 127.0.0.1`, `Port <BOISTE_SSH_PORT ou 2222>`, `User agent`, `IdentityFile <état>/ssh/boiste`, `CertificateFile <état>/ssh/boiste-cert.pub`, `IdentitiesOnly yes`, `ForwardAgent yes`, `StrictHostKeyChecking accept-new`, `ProxyCommand <dépôt>/bin/boiste ssh %h %p`, `ControlMaster auto`, `ControlPath ~/.ssh/boiste.ctl`, `ControlPersist 10m`, `ServerAliveInterval 30`. |
| `boiste-direct` | Les mêmes lignes d'identité, sans `ProxyCommand` ni multiplexage. Le superviseur l'utilise pour le relais de ports.                                                                                                                                                                                                                                                                     |

Le bloc ne nomme aucun `IdentityAgent`. L'agent SSH de l'hôte est transmis (`ForwardAgent yes`) pour signer les commits et pousser. Non vérifié sous Linux.

## .env

Fichier de la racine du dépôt, en 0600, ignoré par git. Chaque ligne a la forme `CLE="valeur"`. Clés : `GIT_USER_NAME`, `GIT_USER_EMAIL`, `GIT_SIGNING_KEY`, `GIT_PUSH_KEY`, `DOTFILES_REPO`, `GIT_KNOWN_HOSTS`. Voir [variables-d-environnement.md](variables-d-environnement.md).
