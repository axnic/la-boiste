# Remettre à zéro et désinstaller

Cette page explique ce que `la-boiste down` garde, comment remettre l'agent-sandbox à zéro, et comment retirer la-boiste avec `mise run uninstall`.

Pages liées : [les fichiers d'état](../reference/fichiers-d-etat.md), [le fichier compose](../reference/compose.md), [mettre à jour](mettre-a-jour.md).

## Ce qui est stocké où

| Donnée                                             | Où                                           | Gardée par `la-boiste down` |
| -------------------------------------------------- | -------------------------------------------- | ------------------------ |
| Dépôts et worktrees de l'agent                     | volume `agent-work` (`/home/agent/work`)     | oui                      |
| Connexion Claude, réglages, historique             | volume `claude-home` (`/home/agent/.claude`) | oui                      |
| Clé d'hôte sshd et identité de la machine          | volume `ssh-hostkeys`                        | oui                      |
| Cache de zot                                       | volume `registry-data`                       | oui                      |
| Cache de BuildKit                                  | volume `buildkit-cache`                      | oui                      |
| Config de la-boiste, tokens de zot, jetons personnels | `~/.config/boiste`                           | oui (sur l'hôte)         |
| Sockets, journaux, CA, certificats                 | `~/.local/state/boiste`                      | oui (sur l'hôte)         |
| Config git de l'agent                              | volume `git-config` (`/home/agent/.config/git`) | oui                   |
| Dépôt de dotfiles                                  | `.env` du dépôt                              | oui                      |

`la-boiste down` arrête le superviseur, puis coupe tous les services du projet : agent-sandbox, vMCP (s'il est présent), `guard`, `registry` et `buildkit`. Aucun volume n'est supprimé.

Aucun secret de l'hôte n'est dans l'agent-sandbox : ni jeton de registre, ni clé privée SSH. La clé de la CA gRPC n'est pas lisible par l'agent. Les tokens de zot (`credentials.json`) ne sont montés que dans le service `registry`.

## Remettre l'agent-sandbox à zéro

Cette commande supprime les volumes du projet : dépôts de l'agent, connexion Claude, clé d'hôte, caches. Elle est irréversible.

```sh
docker compose down -v
```

Lancez-la depuis le dépôt, après `la-boiste down`. Ensuite, `la-boiste up` recrée tout. Vous devez vous reconnecter à Claude, et la clé d'hôte change : votre client SSH la signale.

## Désinstaller

La désinstallation est une tâche mise.

```sh
mise run uninstall
```

La tâche liste d'abord les volumes qui vont disparaître, dont `agent-work` (le travail de l'agent : dépôts, branches non poussées), puis demande de taper `yes` (le message est en anglais, comme le reste de la tâche). Toute autre réponse l'annule. Pour un script : `mise run uninstall -- --yes`. Elle supprime :

- les conteneurs, les volumes et les images locales du projet ;
- l'état (`~/.local/state/boiste`) : la CA SSH, la CA du lien gRPC et les certificats ;
- la config (`~/.config/boiste`) : `mcp.json`, `config.json`, les fichiers de zot, `buildkit/` (`buildkitd.toml`) et les jetons personnels ;
- le bloc ssh `~/.ssh/config.d/la-boiste`.

Le dépôt et `.env` restent. La ligne `Include config.d/*` de `~/.ssh/config` reste aussi.

Si vous avez posé `BOISTE_STATE`, `XDG_STATE_HOME` ou `XDG_CONFIG_HOME`, la tâche supprime ces dossiers à la place des dossiers par défaut. Les variables `BOISTE_MCP_CONFIG`, `BOISTE_CONFIG`, `BOISTE_ZOT_DIR`, `BOISTE_BUILDKIT_DIR` et `BOISTE_CREDS_DIR` ne sont pas lues par la tâche : supprime leurs chemins à la main.
