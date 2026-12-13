# Régler l'identité git de l'agent-sandbox

Cette page explique comment régler l'auteur des commits faits dans l'agent-sandbox, et où vit sa configuration git.

L'agent-sandbox ne contient aucune clé privée. Le push passe par l'agent SSH de l'hôte, transmis par la connexion SSH. Aucune clé de signature n'est configurée par boiste.

Pages liées : [les tâches mise](../reference/taches-mise.md), [l'agent-sandbox](../explanation/lieux/agent-sandbox.md), [le fichier compose](../reference/compose.md).

## Avant de commencer

- Un agent SSH tourne sur l'hôte avec votre clé chargée : `ssh-add -L`.
- Vous êtes dans le dépôt boiste.

## Graines à l'installation

```sh
mise run git:identity
```

Sur un terminal, la tâche pose deux questions :

| Question | Variable de `.env` | Défaut                  |
| -------- | ------------------ | ----------------------- |
| Nom      | `GIT_USER_NAME`    | `git config user.name`  |
| Email    | `GIT_USER_EMAIL`   | `git config user.email` |

Hors terminal, la tâche lit les mêmes variables dans l'environnement. Une valeur vide n'est pas écrite. Un guillemet dans une valeur est refusé.

Ces valeurs sont des **graines**. Elles ne servent qu'au premier démarrage, tant que la config git de la sandbox n'a pas de valeur.

## La config git de l'agent-sandbox

La config git vit dans le volume `git-config`, monté sur `~/.config/git`. Elle survit aux recréations de l'agent-sandbox (`boiste up`, mises à jour, `docker compose up --force-recreate`).

Réglez votre identité dans l'agent-sandbox :

```sh
git config --global user.name "Ana"
git config --global user.email "ana@example.org"
```

Ce que vous réglez avec `git config` reste. Les graines du `.env` ne remplacent jamais une valeur déjà posée.

## Si l'identité manque

Tant que `user.name` ou `user.email` ne sont pas réglés, la dernière ligne de la bannière de connexion (`▲ git`) le signale. Les commits faits sans identité n'ont pas d'auteur.

## Vérifier

Dans l'agent-sandbox :

```sh
git config --global user.name
git config --global user.email
```

Le contrôle de la clé chargée reste sur l'hôte : `ssh-add -L` doit afficher au moins une clé.

## Attention

Tant qu'une session SSH est ouverte, tout processus de l'agent-sandbox peut demander une signature à votre agent SSH. Gardez la confirmation de chaque signature activée dans votre agent.
