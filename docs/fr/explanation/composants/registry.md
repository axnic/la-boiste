# À propos de registry

`registry` (service compose `registry`) permet à l'agent-sandbox de lire des images et des charts de registres externes, sans lui donner de jeton.

## Le problème

Construire une image ou tirer un chart demande souvent de lire un registre privé. Il faut un jeton.

Mettre ce jeton dans l'agent-sandbox, c'est le mettre à la portée de tout agent de code.

`registry` déplace l'authentification. L'agent-sandbox demande à un intermédiaire. L'intermédiaire détient le jeton et ne fait que lire.

## Ce que c'est

zot, un registre OCI, utilisé comme cache de lecture seule (pull-through). L'image est `ghcr.io/project-zot/zot:v2.1.23`, épinglée par son empreinte. C'est la variante complète : l'extension `sync` n'est pas dans la variante minimale.

L'agent-sandbox et `buildkit` le joignent à `registry:5000`, en HTTP simple. Cela se passe sur le réseau compose seulement. Aucun port n'est publié sur l'hôte.

Quand l'agent-sandbox demande `registry:5000/<hôte>/<chemin>`, zot va chercher l'image chez le registre externe `<hôte>`, la garde dans le volume `registry-data`, puis la sert. Le ramasse-miettes (`gc`) est activé.

## Qui détient quoi

- Les jetons vivent sur l'hôte. `la-boiste` génère le dossier de zot (`<config>/zot/`) : `config.json`, `credentials.json`, `htpasswd`. Ce dossier est monté en lecture seule dans le seul service `registry`, sur `/etc/zot`.
- Un dossier est monté, pas un fichier. Ainsi zot voit le remplacement atomique des fichiers. `create_host_path` est désactivé : un dossier absent arrête `up` au lieu d'être créé par root.
- Ni l'agent-sandbox ni `buildkit` ne voient ce dossier.
- Les jetons du module `static` sont dans `<config>/creds/<hôte>`. Ils ne sont montés nulle part.
- Une liste explicite borne ce qui est lisible : la section `registries` de `config.json`. Un préfixe est un chemin complet (projet, ou projet/dépôt). Les jokers sont refusés.

## Les modules de jeton

Un jeton n'est écrit que pour un hôte que le propriétaire a écrit lui-même dans `registries`, avec un module que cet hôte accepte. Le code qui décide est `internal/registry/security.go`.

Il y a trois modules :

- `gcr` : pour Google.
  - `gcr.io`
  - `<région>.gcr.io`
  - `<région>-docker.pkg.dev`
- `gh` : pour GitHub.
  - `ghcr.io`
- `static` : pour un jeton personnel.
  - Les hôtes déclarés avec `--creds static`.

| Module   | Hôtes acceptés                                         | Jeton                                                              | Durée                    |
| -------- | ------------------------------------------------------ | ------------------------------------------------------------------ | ------------------------ |
| `gcr`    | `gcr.io`, `<région>.gcr.io`, `<région>-docker.pkg.dev` | `gcloud auth print-access-token` (utilisateur `oauth2accesstoken`) | environ 1 heure          |
| `gh`     | `ghcr.io` seulement                                    | `gh auth token` (utilisateur `token`)                              | celle du jeton de `gh`   |
| `static` | les hôtes déclarés avec `--creds static`               | contenu du fichier `<config>/creds/<hôte>` (utilisateur `token`)   | celle du jeton personnel |

Règles :

- Un jeton n'est jamais envoyé à un autre hôte que le sien.

> [!WARNING]
>
> - Le jeton `gh` donne les droits de tout le compte GitHub. Préfère un jeton `static` à portée fine.
> - Le jeton `gcr` donne les droits GCP du propriétaire pendant environ une heure.
> - Toute l'agent-sandbox peut lire les préfixes autorisés avec ce jeton. Déclare des préfixes étroits.

- Les binaires `gcloud` et `gh` sont cherchés dans `/opt/homebrew/bin`, `/usr/local/bin`, `/usr/bin` et `/bin`, pas dans le `PATH`. Les variables `GCLOUD_BIN` et `GH_BIN` donnent un autre chemin.

### Le renouvellement

Les jetons ne sont jamais renouvelés automatiquement, par choix. Le propriétaire lance `la-boiste registry refresh`.

La commande écrit `credentials.json`, puis met à jour la date de `zot/config.json`. zot surveille cette date et relit ses identifiants, sans redémarrer.

Un échec garde l'ancien jeton. La commande sort alors avec le code 1.

Pour un jeton `gcr`, qui dure environ une heure, il faut donc relancer la commande. Voir [Gérer les registres](../../how-to/registry.md).

## Pourquoi en lecture seule

Personne n'a de droit d'écriture sur zot. L'agent-sandbox peut construire sans jamais pouvoir publier. Lire un registre est un droit large mais récupérable. Y écrire ne l'est pas.

Ce refus repose sur la configuration que `la-boiste` génère :

- L'authentification est activée (`http.auth.htpasswd`).
- Le fichier `htpasswd` est vide. Personne n'a d'identifiant pour écrire.
- Un fichier `htpasswd` déjà présent est gardé.
- Chaque préfixe déclaré reçoit une règle de lecture anonyme : le préfixe et `préfixe/**`.
- Une règle `**` sans aucun droit est toujours écrite, même avec une liste vide. Tout dépôt non déclaré est refusé, en lecture comme en écriture.

> [!NOTE]
> Exemple avec zot 2.1.23 :
>
> - Sans authentification, une liste de règles vide ne contrôle aucun accès. N'importe qui peut pousser. C'est pourquoi l'authentification reste active, même sans préfixe déclaré.
> - Sans la règle `**`, un push passe après un rechargement à chaud de la configuration (test e2e 080).

Les réponses de zot :

| Requête                              | Réponse                                    |
| ------------------------------------ | ------------------------------------------ |
| lecture d'un préfixe déclaré         | 200                                        |
| lecture d'un dépôt non déclaré       | 401                                        |
| écriture                             | 401                                        |
| `GET /v2/` (sonde de `la-boiste-agent`) | 200 ou 401, les deux disent « zot répond » |

`buildkit` ne pousse rien non plus. Une construction produit un cache local ou une archive OCI.

## Le miroir de BuildKit

Un hôte déclaré avec au moins un préfixe est aussi un miroir de BuildKit : `registry:5000/<hôte>`. BuildKit demande d'abord à zot, qui garde l'image en cache et s'authentifie. Un hôte sans préfixe n'a pas de miroir. Voir [À propos de buildkit](buildkit.md).

## Les changements de configuration

`la-boiste registry add` et `la-boiste registry remove` suivent ce parcours :

```mermaid
flowchart TD
  start["registry add ou registry remove"] --> check["valide le préfixe"]
  check --> bk["écrit buildkitd.toml"]
  bk --> zot["écrit les fichiers de zot"]
  zot --> cfg["écrit config.json"]
  cfg --> ask["demande au superviseur de recréer registry et buildkit"]
  ask --> wait{"session SSH ouverte ?"}
  wait -->|"non"| now["recréation tout de suite"]
  wait -->|"oui"| later["recréation à la fermeture de la dernière session"]
```

Sans superviseur, le changement est pris au prochain démarrage.

Un hôte retiré perd son jeton dans `credentials.json` dès l'écriture. Quand le dernier préfixe d'un hôte est retiré, son jeton personnel `<config>/creds/<hôte>` est supprimé aussi.

## Ce qu'il ne fait pas

- Il ne donne aucun jeton à l'agent-sandbox ni à `buildkit`.
- Il ne lit pas un registre non déclaré.
- À l'inactivité, il est arrêté avec toute la pile.
- Il n'a pas de contrôle de santé Docker. Le nom du binaire change selon l'architecture et l'image n'a pas de shell. `la-boiste-agent` le sonde en HTTP (`GET /v2/`).
- Compose ne lui donne ni `cap_drop` ni `no-new-privileges`.

`la-boiste up` et le démarrage par le superviseur nomment `registry` explicitement, car `agent-sandbox` ne dépend pas de lui. Ainsi `registry:5000` répond dès que l'agent-sandbox tourne.

## Portabilité

L'image est multi-architecture (linux/amd64 et linux/arm64). Le chemin Linux n'est pas vérifié sur un Linux réel.

## Fonctionnement

```mermaid
flowchart TD
  client["agent-sandbox ou buildkit"] -->|"GET registry:5000/hôte/chemin"| zot["zot"]
  zot --> auth{"préfixe déclaré ?"}
  auth -->|"non"| r401["401"]
  auth -->|"oui"| cache{"en cache ?"}
  cache -->|"oui"| serve["sert"]
  cache -->|"non"| ext["registre externe : https avec le jeton de l'hôte"]
  ext --> store["mise en cache (registry-data)"]
  store --> serve
  subgraph HOTE ["Hôte"]
    add["registry add, registry remove"] --> cfg["config.json"] --> gen["zot/config.json (généré)"]
    creds["registry refresh"] --> credfile["zot/credentials.json (0600)"]
    creds --> touch["met à jour la date de zot/config.json"] --> reload["zot relit les identifiants"]
  end
  reload -.-> zot
  gen -.->|"lu par"| zot
```

Les diagrammes de séquence de `registry add` et de `registry refresh` sont dans [Interactions](../interactions.md#le-registre).

## Pour aller plus loin

- [À propos de l'agent-sandbox](../lieux/agent-sandbox.md)
- [À propos de buildkit](buildkit.md) : lit les images de base par ici
- [À propos de la CLI utilisateur](../lieux/cli-utilisateur.md)
- [À propos du superviseur](superviseur.md)
- Guide : [Gérer les registres](../../how-to/registry.md)
- Référence : [CLI utilisateur](../../reference/cli-utilisateur.md), [fichiers d'état](../../reference/fichiers-d-etat.md), [compose](../../reference/compose.md)
