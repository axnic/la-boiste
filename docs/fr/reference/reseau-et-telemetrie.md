# Réseau et télémétrie

Cette page liste les hôtes que la-boiste contacte : au moment de l'installation, au moment de la construction des images,
et au moment où l'agent travaille. Elle dit aussi ce que la-boiste n'envoie jamais.

## Pas de télémétrie dans la-boiste

Le code de la-boiste n'envoie aucune donnée d'usage, aucun rapport d'erreur et aucun identifiant à un service de
l'éditeur. Il n'y a pas de compte à créer, pas de clé d'API de la-boiste, et pas de mise à jour automatique : les
versions se changent à la main, avec `mise run upgrade` ou `la-boiste up --upgrade`.

## Au moment de l'installation sur l'hôte

Ces hôtes sont contactés par `mise install`, `mise run build` et `docker compose build` :

| Hôte                  | Pourquoi                                                                                           |
| --------------------- | -------------------------------------------------------------------------------------------------- |
| `mise.run`            | Installation de mise elle-même, si elle n'est pas déjà sur la machine.                             |
| `github.com`          | Téléchargement des outils déclarés dans `.mise.toml` (go, node, commitlint, gitleaks, bats, step). |
| `proxy.golang.org`    | Dépendances Go, à `mise run build` et à la construction des images Go.                             |
| `registry.npmjs.org`  | Outils npm : commitlint (`ci:commitlint`).                                                         |
| Docker Hub            | Images de base (`golang`, `debian`) et images de la pile (registry zot, BuildKit).                 |
| `download.docker.com` | Paquets `docker-ce-cli` et `docker-buildx-plugin` de l'agent-sandbox.                              |
| Dépôts Debian         | `apt` de Debian (`deb.debian.org` par défaut) pour les paquets des images.                         |
| L'URL de vos dotfiles | Clone du dépôt de dotfiles, si `DOTFILES_REPO` est renseigné. Vous choisissez l'hôte.              |

Les versions sont épinglées (`.mise.toml`, arguments `ARG` des Dockerfiles, sommes de contrôle de mise), mais les
téléchargements passent quand même par ces hôtes.

## Au moment où l'agent travaille

- **Serveurs MCP** : la-boiste ne les lance pas et ne choisit pas leurs hôtes. Le vMCP les relie, et ils joignent
  leurs propres services.
- **Claude Code** : il appelle les services d'Anthropic pour répondre. la-boiste ne contrôle pas ces appels, et ne
  les bloque pas.
- **Agent-sandbox** : son réseau reste ouvert, internet et réseau local compris. `guard` refuse seulement
  `host.docker.internal`. Voir [le réseau de l'agent-sandbox](../explanation/composants/guard.md).

## Ce qui reste à régler dans vos dotfiles

la-boiste ne désactive pas la télémétrie de Claude Code. Si vous voulez la couper, réglez-la dans les dotfiles de
l'agent-sandbox (`DOTFILES_REPO`), pas dans l'image.
