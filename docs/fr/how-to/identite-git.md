# Régler l'identité git de l'agent-sandbox

Cette page explique comment choisir l'auteur et la clé de signature des commits faits dans l'agent-sandbox.

L'agent-sandbox ne contient aucune clé privée. La signature et le push passent par l'agent SSH de l'hôte, transmis par la connexion SSH.

Pages liées : [les tâches mise](../reference/taches-mise.md), [l'agent-sandbox](../explanation/lieux/agent-sandbox.md), [le fichier compose](../reference/compose.md).

## Avant de commencer

- Un agent SSH tourne sur l'hôte avec votre clé chargée : `ssh-add -L`.
- Vous êtes dans le dépôt boiste.

## Écrire l'identité

```sh
mise run git:identity
```

Sur un terminal, la tâche pose quatre questions :

| Question          | Variable de `.env` | Défaut                                       |
| ----------------- | ------------------ | -------------------------------------------- |
| Nom               | `GIT_USER_NAME`    | `git config user.name`                       |
| Email             | `GIT_USER_EMAIL`   | `git config user.email`                      |
| Clé de signature  | `GIT_SIGNING_KEY`  | clé publique de `git config user.signingkey` |
| Clé de `git push` | `GIT_PUSH_KEY`     | vide : les clés de l'agent SSH transmis      |

Hors terminal, la tâche lit les mêmes variables dans l'environnement. Une valeur vide n'est pas écrite. Un guillemet dans une valeur est refusé.

Les clés sont des clés publiques. La clé privée reste dans l'agent SSH de l'hôte. La tâche ne lit jamais un chemin de clé privée.

## Signature GPG

La signature GPG n'est pas prise en charge nativement. Elle est lourde à gérer : la clé privée devrait entrer dans l'agent-sandbox. Elle peut se faire via les [dotfiles](dotfiles.md).

## Appliquer

```sh
boiste up
```

Au démarrage, l'entrypoint de l'agent-sandbox réécrit `~/.config/git/config` à partir de ces variables.

- Sans `GIT_SIGNING_KEY`, les commits ne sont pas signés.
- Avec `GIT_SIGNING_KEY`, les commits et les tags sont signés au format SSH.
- Avec `GIT_PUSH_KEY` différente de la clé de signature, `git push` n'utilise que cette clé.

## Vérifier

Dans l'agent-sandbox :

```sh
git config user.name
git config user.signingkey
```

Le contrôle de la clé chargée reste sur l'hôte : `ssh-add -L` doit afficher au moins une clé.

## Attention

Tant qu'une session SSH est ouverte, tout processus de l'agent-sandbox peut demander une signature à votre agent SSH. Gardez la confirmation de chaque signature activée dans votre agent.
