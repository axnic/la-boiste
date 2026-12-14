# Surcharge : Nix dans l'agent-sandbox

Cette surcharge installe [Nix](https://nixos.org) dans l'agent-sandbox. Il a deux morceaux, indépendants :

- `Dockerfile` et `compose.override.yaml` : Nix est installé dans l'image, et son store vit dans un volume ;
- `dotfiles/` : la configuration de Nix (`~/.config/nix/nix.conf`), importée au build avec les autres dotfiles.

Pages liées : [le fichier compose](../../docs/fr/reference/compose.md), [les dotfiles](../../docs/fr/how-to/dotfiles.md), [remise à zéro et désinstallation](../../docs/fr/how-to/remise-a-zero-et-desinstallation.md).

## Pourquoi un Dockerfile

Les dotfiles ne peuvent pas installer de paquets système : ils n'ont pas les droits de root (voir [les dotfiles](../../docs/fr/how-to/dotfiles.md)). Nix a besoin de créer `/nix` en root. L'installation a donc lieu dans l'image, pendant le build, et les dotfiles ne font que la configurer.

## Ce que fait la surcharge

- `compose.override.yaml` construit l'image de base de l'agent-sandbox (service `agent-base`, jamais lancé), puis `agent-sandbox` la reprend : `FROM base` dans `Dockerfile`.
- `Dockerfile` crée `/nix` en root, le donne à `agent`, puis installe Nix en mode « single-user » (sans démon), en `agent`. Le PATH pointe sur `~/.nix-profile/bin`.
- Le volume `nix-store` monte `/nix`. Les paquets installés avec `nix profile install` ou `nix shell` survivent aux reconstructions de l'image, et `la-boiste down` ne le supprime pas.
- Un volume vide reprend d'abord le contenu de l'image : Nix est donc là dès le premier démarrage.

Le numéro de version est fixé dans le `Dockerfile` (`NIX_VERSION`). Choisis-en une sur [releases.nixos.org](https://releases.nixos.org) et vérifie-la avant de reconstruire.

## Mise en place

1. Copie le fichier compose à la racine du dépôt (git l'ignore), et garde le Dockerfile de la surcharge où il est :

   ```sh
   cp overlays/nix/compose.override.yaml .
   ```

2. Enregistre tes dotfiles, qui doivent contenir le contenu de [`dotfiles/`](dotfiles/) :

   ```sh
   mise run dotfiles:set git@gitlab.example.com:moi/dotfiles.git
   ```

3. Prépare l'hôte, puis démarre. La première construction dure plusieurs minutes :

   ```sh
   mise run install
   bin/la-boiste up
   ```

4. Dans l'agent-sandbox, vérifie :

   ```sh
   nix --version
   ```

## Limites

- `docker compose down -v` supprime le volume `nix-store` : tout le store est perdu, et il faudra le reconstruire.
- Le Dockerfile de la surcharge ne passe pas par `mise` : la version de Nix se règle à la main, `NIX_VERSION`.
- `la-boiste up` reconstruit l'image de base (`agent-base`) à chaque appel, comme il le fait sans la surcharge, puis l'image Nix par-dessus.
