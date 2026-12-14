# Exemple : utiliser Orca comme client

Ce dossier est un exemple pour un client externe : [Orca](https://github.com/stablyai/orca). la-boiste n'a pas besoin d'Orca. Un `ssh boiste` dans un terminal, ou n'importe quel IDE qui sait se connecter en SSH, suffit.

Pages liées : [le fichier compose](../../docs/fr/reference/compose.md), [le relais de ports](../../docs/fr/how-to/relais-de-ports.md), [remise à zéro et désinstallation](../../docs/fr/how-to/remise-a-zero-et-desinstallation.md).

## Ce que fait l'exemple

`compose.override.yaml` s'ajoute à `compose.yaml`. la-boiste le lit s'il se trouve à côté de `compose.yaml`. Il :

- monte trois volumes pour ce qu'Orca garde dans l'agent-sandbox :
  - `orca-state` (`~/.orca`) : l'identité du serveur Orca, pour garder l'appairage ;
  - `orca-remote` (`~/.orca-remote`) : le runtime d'Orca ;
  - `orca-workspaces` (`~/orca`) : les worktrees d'Orca ;
- liste ces dossiers dans `BOISTE_CLIENT_DIRS` : l'entrypoint les crée et les donne à l'utilisateur `agent` ;
- règle `BOISTE_RELAY_IGNORE_EXE` sur `*/.orca-remote/*` : les processus du runtime d'Orca écoutent sur `127.0.0.1` pour Orca, pas pour l'agent. Le relais de ports ne les relaie donc pas.

## Mise en place

1. Copie le fichier à la racine du dépôt (git l'ignore) :

   ```sh
   cp override/compose.override.yaml .
   ```

2. Prépare l'hôte, puis démarre :

   ```sh
   mise run install
   bin/la-boiste up
   ```

3. Dans Orca, ajoute une cible SSH : hôte `la-boiste`. Le bloc SSH écrit par `mise run install` donne l'adresse `127.0.0.1:2222`. Orca lit `~/.ssh/config`.

## Consignes à donner à l'agent

Le profil de l'agent installé par l'image est neutre. Avec Orca, tu peux ajouter deux phrases : l'agent travaille dans le worktree qu'Orca lui crée, et un dossier monté en lecture seule le reste.

Ajoute-les à ton propre `CLAUDE.md`. Le profil de l'image est dans `/etc/claude-code`. Il est construit avec l'image et appartient à root : l'agent ne peut pas le changer.

## Identité de la machine

Orca identifie la machine par `/etc/machine-id`. Sans précaution, chaque reconstruction de l'image créerait une nouvelle machine non appariée.

L'entrypoint garde donc le premier `machine-id` sur le volume `ssh-hostkeys` (`/etc/ssh/keys/machine-id`) et le remet à chaque démarrage.

## Limites

- `la-boiste down` ne supprime pas les volumes `orca-*`.
- Pour repartir de zéro : `docker compose down -v`, à la main. Cette commande supprime aussi les autres volumes du projet.
- Un volume monté sur un dossier qui existe déjà dans le conteneur masque ce dossier. Si tu ajoutes un volume `orca-*` à une installation qui a déjà des fichiers à cet endroit, ces fichiers sont masqués.
