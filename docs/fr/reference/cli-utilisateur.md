# Référence : CLI utilisateur

Cette page liste toutes les commandes de `la-boiste`, le programme qui se lance sur l'hôte, avec leurs arguments, leurs options et leurs codes de sortie.

L'hôte est la machine du propriétaire (macOS ou Linux), où tournent `la-boiste`, le superviseur et Docker. Le comportement sous Linux n'est pas vérifié de bout en bout.

Pages liées :

- [CLI de l'agent-sandbox](cli-agent-sandbox.md) : les commandes de `la-boiste-agent`.
- [Tâches mise](taches-mise.md) : `install`, `build`, `upgrade` et les autres tâches du dépôt.
- [Variables d'environnement](variables-d-environnement.md).
- [Interface utilisateur](ux.md) et les fiches `ux/` : ce que chaque commande écrit.
- [Rôle de la CLI](../explanation/lieux/cli.md) et [CLI de l'hôte](../explanation/lieux/cli-utilisateur.md).

## Syntaxe

```text
la-boiste <commande> [<sous-commande>] [arguments] [options]
```

Sans argument, `la-boiste` affiche l'aide (code 0). `--help` donne l'aide d'une commande ou d'un groupe. Il n'y a aucune autre option globale.

## Codes de sortie

| Code | Cas                                                            |
| ---- | -------------------------------------------------------------- |
| 0    | Succès.                                                        |
| 1    | Toute autre erreur, y compris `status` quand une ligne est KO. |
| 2    | Erreur d'usage : commande, argument ou option inconnu.         |
| 10   | `supervisor run` : arrêt de l'agent-sandbox pour inactivité.   |

## Inventaire des commandes

| Commande                                                                    | Rôle                                                   | Visible dans l'aide |
| --------------------------------------------------------------------------- | ------------------------------------------------------ | ------------------- |
| [`up`](#up)                                                                 | Construire et démarrer l'agent-sandbox.                | oui                 |
| [`down`](#down)                                                             | Arrêter tous les services du projet et le superviseur. | oui                 |
| [`status`](#status)                                                         | Afficher l'état vu par le superviseur.                 | oui                 |
| [`mcp list`](#mcp), [`mcp add`](#mcp), [`mcp remove`](#mcp)                 | Gérer les serveurs MCP reliés au vMCP.                 | oui                 |
| [`registry list`](#registry), `add`, `remove`, `refresh`, `status`, `token` | Gérer les registres lus par zot et leurs tokens.       | oui                 |
| [`wake`](#wake)                                                             | Relancer le minuteur d'inactivité.                     | oui                 |
| [`ssh`](#ssh)                                                               | Commande interne de ssh (ProxyCommand).                | oui                 |
| [`supervisor run`](#supervisor)                                             | Boucle du superviseur.                                 | non (cachée)        |

Les tâches de mise (`install`, `build`, `upgrade`, `dotfiles:set`...) ne sont pas des commandes de `la-boiste` : elles sont dans [taches-mise.md](taches-mise.md).

## up

`la-boiste up [--upgrade] [--force]`

Prépare les fichiers de zot, démarre le superviseur s'il ne tourne pas, puis lui demande de recréer les services.

| Option      | Défaut | Effet                                                                                                                                                                     |
| ----------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `--upgrade` | non    | Ajoute `--pull` au `docker compose build`, que `up` lance à chaque appel : les images de base sont retéléchargées. Puis recrée les services. Ne compile pas les binaires. |
| `--force`   | non    | Lance malgré des sessions ssh ouvertes.                                                                                                                                   |

Étapes :

1. Vérifie que le dossier d'état est un chemin absolu et que `docker` se trouve.
2. Écrit les fichiers de zot s'il en manque un (`config.json`, `htpasswd` ou `credentials.json`).
3. Démarre le superviseur (détaché) s'il ne répond pas.
4. Demande au superviseur de recréer `guard`, `agent-sandbox`, `registry`, `buildkit` et, si `vmcp.yaml` existe, `vmcp` : il écrit `buildkitd.toml`, lance `docker compose build` (avec `--pull` si `--upgrade`), puis `docker compose up -d --build --force-recreate`.

Avec des sessions ouvertes et sans `--force`, le superviseur refuse : `<n> session(s) ouverte(s) : up refusé (--force pour forcer)`.

Délai maximal : 20 minutes (appel au superviseur et commande docker). Fiche : [ux/up.md](ux/up.md).

## down

`la-boiste down`

Sans option. Coupe tous les services du projet, dans cet ordre : `agent-sandbox`, `vmcp` et `mcp-boiste` (s'il y a un vMCP), `guard`, `registry`, `buildkit`. Avec un superviseur : lui demande d'arrêter toute la pile, puis de sortir, et attend sa fin (2 minutes au plus). Sans superviseur : exécute directement `docker compose stop` sur les services du projet. Les volumes sont gardés. Message de fin : `Boiste arrêté : tous les services sont coupés, volumes conservés.` Fiche : [ux/down.md](ux/down.md).

## status

`la-boiste status`

Sans option. Demande au superviseur ses contrôles et les affiche, une ligne par contrôle. Code 1 si une ligne est KO. Un superviseur arrêté n'est pas une erreur : `Superviseur arrêté : lancer la-boiste up.` avec le code 0. Chaque appel relance l'horloge d'inactivité. Lignes : [statut.md](statut.md). Fiche : [ux/status.md](ux/status.md).

## mcp

Groupe sans action propre : `la-boiste mcp` seul affiche l'aide du groupe. Guide : [../how-to/mcp.md](../how-to/mcp.md). Fiche : [ux/mcp.md](ux/mcp.md).

| Sous-commande | Arguments     | Effet                                                                                                                                      |
| ------------- | ------------- | ------------------------------------------------------------------------------------------------------------------------------------------ |
| `mcp list`    | aucun         | Affiche chaque entrée de `mcp.json` avec son état, puis `N MCP joignable(s), M en échec.` (avec `, K sans statut` si K > 0). N'écrit rien. |
| `mcp add`     | `<nom> <url>` | Ajoute l'entrée à `mcp.json`, régénère `vmcp.yaml`, puis prévient le superviseur.                                                          |
| `mcp remove`  | `<nom>`       | Retire l'entrée, régénère `vmcp.yaml`, puis prévient le superviseur.                                                                       |

Règles de `mcp add` :

| Élément    | Règle                                                                                                                                                                                                                                                                                                      |
| ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `<nom>`    | Lettres minuscules, chiffres et `-` (`^[a-z0-9-]+$`).                                                                                                                                                                                                                                                      |
| `<url>`    | Schéma `http` ou `https`, hôte présent, pas d'identifiants dans l'URL (`user:pass@`), aucun paramètre dont le nom contient `bearer`, `authorization`, `token`, `secret`, `password`, `api-key`, `api_key`, `apikey`, `key`, `sig`, `session`, `cookie`, `credentials` ou `pwd` (majuscules ou minuscules). |
| Doublon    | Refusé : `"<nom>" est déjà dans <mcp.json> (mcp remove d'abord)`.                                                                                                                                                                                                                                          |
| Type       | `mcp add` écrit `type: http`.                                                                                                                                                                                                                                                                              |
| Validation | `vmcp.yaml` est validé avant toute écriture, par `thv vmcp validate` dans un conteneur jetable de l'image `boiste-vmcp:0.68.0` (`BOISTE_VMCP_IMAGE` change l'image). Le conteneur a `--pull never --network none --read-only`.                                                                             |

L'image du vMCP est nommée dans `compose.yaml` : `${BOISTE_VMCP_IMAGE:-boiste-vmcp:0.68.0}`. `mise run install` la construit (tâche `image:build`), donc `mcp add` marche avant le premier `up`. `la-boiste up` reconstruit ensuite toutes les images à chaque appel, vMCP compris, même sans backend.

Ordre des écritures : validation, `vmcp.yaml`, `mcp.json`, puis `Mise à jour du vMCP`. Si une règle est refusée ou si la validation échoue, rien n'est écrit.

Mise à jour du vMCP : la commande envoie au superviseur `Refresh(TARGET_VMCP)`. Le superviseur relit les backends, puis recrée le vMCP tout de suite s'il n'y a aucune session, à la fermeture des sessions sinon. Les sessions MCP en cours sont coupées. Sans superviseur, rien n'est envoyé : le prochain `up` recrée le vMCP.

`mcp remove` du dernier backend : `vmcp.yaml` garde le backend intégré, et le superviseur recrée le service `vmcp`. La commande affiche `<nom> retiré. Aucun serveur MCP relié : le vMCP garde son backend intégré.` Sans superviseur, rien n'est recréé.

Seules les entrées `url` sont reliées. Une entrée `disabled: true` ou stdio (`command`) est ignorée. Une entrée `url` avec `headers` est refusée.

## registry

Groupe sans action propre. Guide : [../how-to/registry.md](../how-to/registry.md). Fiche : [ux/registry.md](ux/registry.md).

| Sous-commande      | Arguments et options                   | Effet                                                                                  |
| ------------------ | -------------------------------------- | -------------------------------------------------------------------------------------- |
| `registry list`    | aucun                                  | Une ligne par préfixe : `<hôte>/<préfixe>  [anonyme]` ou `[token <module>]`.           |
| `registry add`     | `<hôte>/<préfixe>`, `--creds <module>` | Ajoute un préfixe.                                                                     |
| `registry remove`  | `<hôte>/<préfixe>`                     | Retire un préfixe.                                                                     |
| `registry refresh` | `[<hôte>\|<hôte>/<préfixe>]`           | Redemande les tokens et écrit `credentials.json`.                                      |
| `registry status`  | aucun                                  | Une ligne par hôte avec token : module, token obtenu ou non, dates. Jamais une valeur. |
| `registry token`   | `<hôte>`                               | Remplace le token d'un hôte déclaré avec `--creds static`. Le token se lit sur stdin.  |

Règles de `registry add` :

| Élément          | Règle                                                                                                                                                        |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Hôte             | Nom DNS en minuscules, sans port ni schéma.                                                                                                                  |
| Préfixe          | Au moins un segment (`projet` ou `projet/dépôt`), en minuscules, chiffres, `.`, `_`, `-`.                                                                    |
| Joker            | Interdit : `* ? [ ] { } $ < >`.                                                                                                                              |
| `--creds`        | `gcr`, `gh` ou `static`. Le défaut est `gcr` pour un hôte GCR (`gcr.io`, `<région>.gcr.io`, `<région>-docker.pkg.dev`), sinon accès anonyme.                 |
| Modules et hôtes | `gcr` : hôtes GCR seulement. `gh` : `ghcr.io` seulement. `static` : les hôtes déclarés avec `--creds static`. Un module qui n'accepte pas l'hôte est refusé. |
| `--creds static` | Lit le token sur stdin la première fois pour cet hôte. Un terminal est refusé. Un token vide est refusé (`token vide, rien écrit`) et rien n'est écrit.      |
| Doublon          | Un préfixe déjà présent ou couvert par un préfixe plus court du même hôte n'écrit rien.                                                                      |

Après une écriture, la commande écrit `buildkitd.toml`, puis les fichiers de zot, puis `config.json`, puis envoie `Refresh(TARGET_REGISTRY)` au superviseur s'il tourne. Le superviseur recrée `registry` et `buildkit` à la fermeture des sessions s'il y en a. Sans superviseur, le changement est pris au prochain `up`.

`registry refresh` : sans argument, tous les hôtes avec token ; avec un hôte ou un préfixe, seul l'hôte compte. Un hôte non déclaré est refusé (`Hôte non déclaré : <hôte>`). Un échec garde le token précédent et donne le code 1. La commande écrit `credentials.json`, met à jour la date de `zot/config.json` (zot relit alors ses tokens). Elle ne passe pas par le superviseur.

Rien ne rafraîchit les tokens de façon périodique. Seules ces commandes écrivent `credentials.json` : `registry refresh`, `registry add --creds static`, `registry token`, `registry remove` (qui réécrit les fichiers de zot) et `up` quand un fichier de zot manque.

Les tokens ne sont jamais affichés. `gcloud` et `gh` sont cherchés dans `/opt/homebrew/bin`, `/usr/local/bin`, `/usr/bin` et `/bin` (le `PATH` n'est pas lu). `GCLOUD_BIN` et `GH_BIN` donnent un autre chemin.

## wake

`la-boiste wake`

Sans option. Démarre le superviseur (détaché) s'il ne répond pas, puis l'interroge. L'appel relance l'horloge d'inactivité. Ne démarre pas l'agent-sandbox et ne relaie rien. Fiche : [ux/wake.md](ux/wake.md).

## ssh

`la-boiste ssh [<hôte>] [<port>]`

| Argument | Défaut                                   | Effet                               |
| -------- | ---------------------------------------- | ----------------------------------- |
| `<hôte>` | `127.0.0.1`                              | Adresse de sshd de l'agent-sandbox. |
| `<port>` | variable `BOISTE_SSH_PORT`, sinon `2222` | Port de sshd.                       |

C'est le `ProxyCommand` du bloc ssh (`<dépôt>/bin/la-boiste ssh %h %p`). Étapes :

1. Vérifie le certificat `<état>/ssh/boiste-cert.pub`. La commande ne signe jamais. Un certificat absent, expiré ou valable moins de 30 jours donne le code 1 et le message `mise run ssh:certificate:renew`.
2. Démarre le superviseur s'il ne répond pas (5 secondes d'attente au plus).
3. Ouvre une session sur le superviseur pour toute la connexion. Si sshd ne répond pas, le superviseur démarre l'agent-sandbox et attend sshd jusqu'à 180 secondes.
4. Relaie stdin et stdout vers sshd.

Seuls les octets de sshd vont sur stdout. Fiche : [ux/ssh.md](ux/ssh.md).

## supervisor

`la-boiste supervisor run`

Commande cachée. `ssh`, `wake` et `up` la lancent détachée, avec sortie dans `<état>/supervisor.log`. Elle n'est pas faite pour un usage direct. Composant : [../explanation/composants/superviseur.md](../explanation/composants/superviseur.md). Fiche : [ux/supervisor.md](ux/supervisor.md).

| Élément            | Valeur                                                                                                                                        |
| ------------------ | --------------------------------------------------------------------------------------------------------------------------------------------- |
| Socket             | `<état>/supervisor.sock`, mode 0600, connexions d'un autre utilisateur fermées, sans TLS.                                                     |
| Verrou             | `flock` sur `<état>/supervisor.sock.lock`. Un second superviseur sort avec `superviseur déjà lancé`.                                          |
| Tour               | Toutes les 15 secondes.                                                                                                                       |
| Relais de ports    | Synchronisé toutes les 5 secondes.                                                                                                            |
| Délai d'inactivité | `BOISTE_IDLE_MINUTES`, défaut 30, `0` : jamais d'arrêt. Une autre valeur (non entière ou négative) arrête le démarrage.                       |
| CA du lien gRPC    | Lue dans `<état>/run/pki`. Sans elle : `CA gRPC absente : <chemin>` : lancer `mise run install` (ou `mise run grpc:ca`) avant le superviseur. |

Codes de sortie : 0 après un signal ou quand le conteneur de l'agent-sandbox est arrêté ; 10 après un arrêt pour inactivité ; 1 sur une erreur au démarrage.

L'API gRPC du superviseur est décrite plus bas, dans la section « API gRPC du superviseur ».

## API gRPC du superviseur

Le superviseur sert quatre appels sur son socket Unix. Le contrat est `internal/rpc/rpc.proto`, paquet `boiste.rpc.v1`, service `Supervisor`. `la-boiste` est son seul appelant.

| Appel     | Requête                      | Effet                                                                                                                                                                                                                               | Délai du client |
| --------- | ---------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------- |
| `Status`  | vide                         | Renvoie la liste des contrôles. Relance l'horloge d'inactivité.                                                                                                                                                                     | 10 s            |
| `Stop`    | `graceful`                   | Ferme le relais, arrête toute la pile (`agent-sandbox`, `vmcp`, `guard`, `registry`, `buildkit`), puis termine le superviseur (code 0). Avec `graceful`, refuse si une session est ouverte. `la-boiste down` n'utilise pas `graceful`. | 10 s            |
| `Refresh` | `target`, `upgrade`, `force` | Applique un changement (tableau ci-dessous).                                                                                                                                                                                        | 20 min          |
| `Session` | vide                         | Flux ouvert pendant toute une connexion ssh. Compte comme une session. Envoie un événement vide quand sshd répond.                                                                                                                  | pas de délai    |

Cibles de `Refresh` :

| Cible             | Effet                                                                                                                                                                                   |
| ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `TARGET_VMCP`     | Relit les backends dans `mcp.json`. Recrée `vmcp`, même sans backend (il garde son backend intégré). Attend la fin des sessions.                                                                  |
| `TARGET_REGISTRY` | Recrée `registry` et `buildkit`. Attend la fin des sessions.                                                                                                                            |
| `TARGET_SANDBOX`  | Recrée les services du projet tout de suite (`up`). Refuse si des sessions sont ouvertes, sauf `force`. Construit les images à chaque appel ; avec `upgrade`, le build ajoute `--pull`. |

Une cible inconnue donne l'erreur `cible inconnue`.

## API gRPC de l'agent

Le serveur de `la-boiste-agent` sert un appel, `Status.Get`, sur le port 4484, en mTLS (TLS 1.3, certificat client obligatoire).

| Appelant (nom du certificat) | Droit                       |
| ---------------------------- | --------------------------- |
| `boiste-supervisor`          | `Status.Get`                |
| `boiste-agent-cli`           | `Status.Get`                |
| tout autre nom               | refusé (`PermissionDenied`) |

Une méthode qui n'est pas dans la liste est refusée.

## Variables d'environnement

La liste complète est dans [variables-d-environnement.md](variables-d-environnement.md).

## Plateformes

| Élément   | Constat                                                                                                             |
| --------- | ------------------------------------------------------------------------------------------------------------------- |
| Agent SSH | Le bloc ssh ne nomme pas d'agent : ssh utilise `$SSH_AUTH_SOCK`. Non vérifié sous Linux.                            |
| Image zot | `ghcr.io/project-zot/zot:v2.1.23`, pour linux/amd64 et linux/arm64. Non vérifiée sous Linux.                        |
| Guard     | La règle REJECT vise l'adresse de `host.docker.internal` résolue dans le conteneur. Non vérifiée sur un Linux réel. |
