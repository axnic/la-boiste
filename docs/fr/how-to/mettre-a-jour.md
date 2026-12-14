# Mettre à jour la-boiste

Cette page explique comment recompiler les binaires et reconstruire l'agent-sandbox.

Pages liées : [les tâches mise](../reference/taches-mise.md), [le cycle de vie](../explanation/cycle-de-vie.md), [remise à zéro et désinstallation](remise-a-zero-et-desinstallation.md), [le certificat SSH](certificat-ssh.md).

Ces commandes se lancent sur l'hôte, dans le dépôt.

## Avant de commencer

- `go` est installé (par `mise install`).
- Le réseau répond : les images de base sont retéléchargées.
- Le dépôt est à jour. `mise run upgrade` ne lance pas `git pull`. Faites-le vous-même.

## Mettre à jour

```sh
mise run upgrade
```

Que fait cette tâche ?

1. Elle lance `mise run build` : elle recompile `bin/la-boiste` et `bin/la-boiste-agent`.
2. Elle lance `bin/la-boiste up --upgrade`.

`up --upgrade` demande au superviseur de :

1. préparer les fichiers de zot ;
2. écrire `buildkitd.toml` ;
3. construire les images avec `docker compose build --pull` (`up` construit à chaque appel ; `--pull` vient seulement de `--upgrade`) ;
4. recréer les services (`docker compose up -d --build --force-recreate`) : `guard`, l'agent-sandbox, le registre, BuildKit et, s'il y a des backends, le vMCP.

Les volumes sont gardés. Voir [remise à zéro et désinstallation](remise-a-zero-et-desinstallation.md).

Si des sessions SSH sont ouvertes, le superviseur refuse. Fermez-les, ou ajoutez `--force` : `bin/la-boiste up --upgrade --force`. Le conteneur est recréé : les sessions sont coupées.

Vérifiez ensuite :

```sh
la-boiste status
```

## Relancer le superviseur

Le superviseur reste en marche pendant la mise à jour. Il garde donc l'ancien binaire en mémoire. Pour qu'il utilise le nouveau :

```sh
la-boiste down
```

Puis ouvre `ssh boiste` ou lance `la-boiste up`. Un nouveau superviseur démarre.

## Reconstruire sans retélécharger les images de base

```sh
la-boiste up
```

`la-boiste up` reconstruit l'image (le cache de couches la rend rapide) et recrée les services. Il ne recompile pas les binaires.

## Séquence

```mermaid
sequenceDiagram
    actor U as Utilisateur
    participant M as mise run upgrade
    participant C as la-boiste up --upgrade
    participant S as Superviseur
    participant D as docker compose

    U->>M: mise run upgrade
    M->>M: go build : bin/la-boiste, bin/la-boiste-agent
    M->>C: bin/la-boiste up --upgrade
    C->>S: démarre le superviseur si besoin
    C->>S: Refresh(sandbox, upgrade)
    S->>D: build --pull
    S->>D: up -d --build --force-recreate
    D-->>S: services recréés
    S-->>C: ok
    C-->>U: Mise à jour terminée.
```

## Si votre client garde des données dans des volumes

Un client peut ajouter ses propres volumes dans `compose.override.yaml`. Voir [la surcouche client](../../../override/README.md).
