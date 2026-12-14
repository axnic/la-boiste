# Configurer git dans l'agent-sandbox

Cette page explique comment régler git (auteur des commits, alias, etc.) dans l'agent-sandbox, et où vit sa configuration.

la-boiste ne configure plus git : il ne pose ni identité, ni clé, ni signature. L'agent-sandbox ne contient aucune clé privée. Le push passe par l'agent SSH de l'hôte, transmis par la connexion SSH.

Pages liées : [appliquer un dépôt de dotfiles](dotfiles.md), [l'agent-sandbox](../explanation/lieux/agent-sandbox.md), [le fichier compose](../reference/compose.md).

## Avant de commencer

- Un agent SSH tourne sur l'hôte avec votre clé chargée : `ssh-add -L`.
- Pour la voie dotfiles : un dépôt de dotfiles au format mise, voir [Appliquer un dépôt de dotfiles](dotfiles.md).

## Voie 1 : par vos dotfiles

Mettez votre config git dans votre dépôt de dotfiles (par exemple un `.gitconfig`), puis enregistrez le dépôt :

```sh
mise run dotfiles:set <url>
bin/la-boiste up
```

Le dépôt est importé à la construction de l'image. Le détail est dans [Appliquer un dépôt de dotfiles](dotfiles.md).

## Voie 2 : directement dans l'agent-sandbox

```sh
ssh la-boiste 'git config --global user.name "Ana" && git config --global user.email "ana@example.org"'
```

## Où vit la config git

La config git de l'agent-sandbox vit dans le volume `git-config`, monté sur `~/.config/git`. Elle survit aux recréations de l'agent-sandbox (`la-boiste up`, mises à jour, `docker compose up --force-recreate`). Ce que vous réglez avec `git config --global` reste.

## Si l'identité manque

Tant que `user.name` ou `user.email` ne sont pas réglés, la dernière ligne de la bannière de connexion (`▲ git`) le signale. Les commits faits sans identité n'ont pas d'auteur.

## Vérifier

```sh
ssh la-boiste 'git config --global user.name && git config --global user.email'
```

Le contrôle de la clé chargée reste sur l'hôte : `ssh-add -L` doit afficher au moins une clé.

## Attention

Si vos dotfiles déploient `~/.gitconfig`, `git config --global` écrit dans ce fichier et non dans le volume `git-config` : les réglages faits dans l'agent-sandbox sont alors perdus à sa recréation. Quand vous utilisez les dotfiles, mettez toute votre config git dedans et n'utilisez pas la voie 2.

Tant qu'une session SSH est ouverte, tout processus de l'agent-sandbox peut demander une signature à votre agent SSH. Gardez la confirmation de chaque signature activée dans votre agent.
