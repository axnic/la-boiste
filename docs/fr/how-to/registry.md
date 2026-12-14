# Ajouter un registre et rafraîchir ses identifiants

Cette page explique comment déclarer les registres OCI que l'agent-sandbox peut lire, et comment renouveler leurs tokens.

Un registre OCI est un serveur qui stocke des images et des charts. zot est le registre de la-boiste : il fait cache en lecture seule devant les registres que vous déclarez. Un token est une clé d'accès temporaire.

Pages liées : [le registre zot](../explanation/composants/registry.md), [le CLI de l'hôte](../reference/cli-utilisateur.md), [les fichiers d'état](../reference/fichiers-d-etat.md).

Ces commandes se lancent sur l'hôte.

## Avant de commencer

- Avec un superviseur en marche, `registry` tourne déjà (`la-boiste up`). Sans superviseur, `add` et `remove` écrivent les fichiers et le changement est pris au prochain `la-boiste up`.
- Pour GCR ou Artifact Registry : `gcloud` est installé et connecté (`gcloud auth login`).
- Pour ghcr.io avec le module `gh` : `gh` est installé et connecté.

Le programme `gcloud` ou `gh` est cherché dans `/opt/homebrew/bin`, `/usr/local/bin`, `/usr/bin` et `/bin`. Le `PATH` n'est pas lu. Pour un autre chemin, pose `GCLOUD_BIN` ou `GH_BIN`.

## Ajouter un préfixe GCR ou Artifact Registry

```sh
la-boiste registry add europe-west9-docker.pkg.dev/<projet>/<dépôt>
la-boiste registry refresh europe-west9-docker.pkg.dev
```

Le module `gcr` est choisi seul pour les hôtes `gcr.io`, `<région>.gcr.io` et `<région>-docker.pkg.dev`.

Un préfixe est un chemin complet : `<projet>` ou `<projet>/<dépôt>`. Les jokers sont refusés.

## Ajouter un préfixe public

Sans option, un hôte qui n'est pas GCR est lu sans authentification :

```sh
la-boiste registry add <hôte>/<préfixe>
```

## Ajouter ghcr.io avec le compte GitHub

```sh
la-boiste registry add ghcr.io/<org> --creds gh
la-boiste registry refresh ghcr.io
```

Le token vient de `gh auth token`. Il porte les droits de tout le compte GitHub. Pour un accès plus étroit, utilise un jeton personnel à portée fine avec `--creds static`.

## Ajouter un registre avec un jeton personnel

```sh
la-boiste registry add ghcr.io/<org> --creds static < fichier-du-jeton
```

La commande lit le jeton sur l'entrée standard. Elle refuse :

- un jeton passé en argument ;
- un terminal (ce que vous tapez s'afficherait) ;
- un jeton vide.

Le jeton est rangé dans `~/.config/boiste/creds/<hôte>` (mode 600, dossier 700). La commande écrit ensuite `credentials.json` pour zot.

Une fois le jeton enregistré, un second préfixe du même hôte ne le relit pas.

Pour remplacer le jeton :

```sh
la-boiste registry token ghcr.io < nouveau-fichier-du-jeton
```

## Rafraîchir les tokens

Les tokens ne sont jamais renouvelés automatiquement, par choix. Aucun processus de la-boiste ne le fait. Vous lancez la commande :

```sh
la-boiste registry refresh
```

Le token `gcr` dure environ une heure. Relancez la commande quand il expire.

- Sans argument : tous les hôtes.
- Avec `<hôte>` ou `<hôte>/<préfixe>` : cet hôte seulement. Un hôte non déclaré est refusé.

Un échec garde l'ancien token et fait sortir la commande avec le code 1. La cause est affichée, par exemple `gcloud auth login sur l'hôte`.

zot relit ses tokens en quelques secondes. `refresh` ne recrée pas le service.

## Vérifier

```sh
la-boiste registry list
la-boiste registry status
```

`registry status` affiche, par hôte : le module, `token obtenu` ou la raison, la date du token et la présence dans `credentials.json`. Il n'affiche jamais un token.

## Retirer un préfixe

```sh
la-boiste registry remove <hôte>/<préfixe>
```

Quand le dernier préfixe d'un hôte est retiré, l'hôte est retiré aussi, avec son token dans `credentials.json` et son jeton personnel `~/.config/boiste/creds/<hôte>`, qui est supprimé.

Après `add` ou `remove`, le superviseur recrée les services `registry` et `buildkit`. S'il y a une session ouverte, la recréation attend la fermeture de la dernière session. Sans superviseur, le changement est pris au prochain `la-boiste up`.

## Lire une image depuis l'agent-sandbox

Dans l'agent-sandbox, le registre s'appelle `registry:5000`. Il parle HTTP simple. La référence a la forme `registry:5000/<hôte amont>/<chemin>`.

| Outil           | Option nécessaire                                    |
| --------------- | ---------------------------------------------------- |
| `helm`          | `--plain-http`                                       |
| `crane`         | `--insecure`                                         |
| `docker buildx` | aucune (BuildKit est configuré pour `registry:5000`) |

Un hôte déclaré avec un préfixe est aussi un miroir de BuildKit. Un `FROM <hôte>/<chemin>` passe alors par zot, sans que vous écriviez `registry:5000`.

L'agent-sandbox ne peut rien pousser. Aucune identité de registre n'y existe.
