# Appliquer un dépôt de dotfiles à l'agent-sandbox

Cette page explique comment importer un dépôt de dotfiles dans le dossier personnel de l'utilisateur `agent`.

Un dotfile est un fichier de configuration personnel (`.zshrc`, `.gitconfig`, ...). Le dépôt est importé quand l'image est construite, et rien n'est lu au démarrage.

Le dépôt peut déployer des fichiers et installer des outils. Il ne peut pas installer de paquets système : ils demandent les droits root, que l'import n'a pas.

Pages liées : [l'agent-sandbox](../explanation/lieux/agent-sandbox.md), [les tâches mise](../reference/taches-mise.md), [mettre à jour](mettre-a-jour.md).

Ces commandes se lancent sur l'hôte, dans le dépôt la-boiste.

## Avant de commencer

- Le dépôt est au format mise : un dépôt git avec un `mise.toml` à sa racine. Ses tables `[dotfiles]` (fichiers) et `[tools]` (outils) sont appliquées. Ses paquets ne le sont pas.
- Pour un dépôt privé, utilise une URL SSH (`git@hôte:chemin`). Le clone se fait pendant la construction, avec l'agent SSH de l'hôte. Cet agent doit être actif, avec la clé du dépôt chargée (`ssh-add -l`). Aucune clé n'entre dans l'image.
- L'hôte du dépôt doit figurer dans `GIT_KNOWN_HOSTS` (fichier `.env`). Sinon la construction échoue.
- Une URL HTTPS ne marche que si le dépôt est public.
- Utilisez un dépôt qui est le vôtre ou en qui vous avez confiance. Ses modèles peuvent lancer des commandes, avec les droits de l'agent.

## Enregistrer le dépôt

```sh
mise run dotfiles:set git@gitlab.example.com:moi/dotfiles.git
```

Pour une branche, un tag ou un commit, ajoute `?ref=<branche>` à l'URL.

La tâche refuse une URL avec un espace ou un guillemet. Elle écrit `DOTFILES_REPO="..."` dans `.env`, puis reconstruit l'image `agent-sandbox`.

## Appliquer

```sh
la-boiste up
```

`up` recrée le conteneur avec la nouvelle image.

Pendant la construction, `dotfiles-import.sh` clone le dépôt dans `~/.local/share/la-boiste.dotfiles`, puis applique ses `[dotfiles]` et installe ses `[tools]` sous l'utilisateur `agent`.

Les outils du dépôt sont actifs pour l'agent : son `mise.toml` est copié dans `~/.config/mise/conf.d/dotfiles.toml`, et les shims sont recréés. Les versions épinglées par la-boiste (`claude`, `node`, `fzf`, `kubectl`, ...) gardent la priorité : en cas de conflit avec le dépôt, c'est la version de la-boiste qui s'applique.

## Vérifier

```sh
grep DOTFILES_REPO .env
```

Dans l'agent-sandbox, regarde un fichier du dépôt. En mode `symlink`, `ls -l ~/<fichier>` pointe vers `~/.local/share/la-boiste.dotfiles/`.

Si l'import échoue, la construction échoue. La sortie de `docker compose build agent-sandbox` donne la cause. L'image précédente reste en place.

## Changer de dépôt

Relancez `mise run dotfiles:set <nouvelle URL>`, puis `la-boiste up`.

## Retirer le dépôt

```sh
mise run dotfiles:unset
la-boiste up
```

`dotfiles:unset` retire la ligne de `.env` et reconstruit l'image sans le dépôt.

## Limites

- Un fichier déjà présent dans le dossier personnel de l'image, et différent de celui du dépôt, fait échouer la construction. Corrige le dépôt, puis relance `dotfiles:set`.
- L'image fournit un `~/.zshrc` minimal. Il est mis de côté pendant l'import, puis remis en place si le dépôt n'apporte pas son propre `~/.zshrc`.
- Un dépôt sans `mise.toml` à la racine n'est pas importable.
- Tout le `mise.toml` du dépôt devient la configuration de l'agent : pas seulement sa table `[tools]`. Ses `[env]` et ses `[tasks]` sont donc actifs aussi.
- Les paquets (`[packages]`) ne sont pas appliqués.
- L'import a un délai de 600 secondes.
