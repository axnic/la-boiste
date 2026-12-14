# Surcharges

Une surcharge adapte la-boiste à un cas d'usage précis, sans toucher au dépôt. Elle tient en deux morceaux :

- un `compose.override.yaml` : des volumes, des variables et, si besoin, un Dockerfile qui ajoute quelque chose à l'image de l'agent-sandbox ;
- un dossier `dotfiles/` : le contenu à importer dans le dépôt de dotfiles, au build (format mise, voir [les dotfiles](../docs/fr/how-to/dotfiles.md)).

Le fichier `compose.override.yaml` est lu à côté de `compose.yaml`. Il est ignoré par git : on le copie à la racine, et on n'écrit jamais dans `compose.yaml`.

## Les surcharges

| Surcharge | Ce qu'elle ajoute |
|---|---|
| [`orca/`](orca/README.md) | Orca comme client : volumes de son état, de son runtime et de ses worktrees, relais de ports, skills d'Orca dans Claude. |
| [`nix/`](nix/README.md) | Nix dans l'image, avec son store dans un volume, et sa configuration dans les dotfiles. |

Plusieurs surcharges ne s'excluent pas en principe, mais un seul `compose.override.yaml` est lu à la fois : pour les combiner, fusionne les deux à la main.

## Gérer une surcharge avec Claude

Le plugin la-boiste a un skill pour ça : il crée ou modifie une surcharge, et vérifie le compose et les dotfiles. Il s'appelle `la-boiste:override`.

## Ajouter une surcharge

1. Un dossier `overlays/<nom>/` avec un `README.md` (ce qu'elle fait, comment la mettre en place, ses limites).
2. Un `compose.override.yaml`, écrit pour être copié tel quel à la racine.
3. Les dotfiles dans `dotfiles/`, au format mise. Ce dossier n'est pas un dépôt à part : son contenu se copie dans le dépôt de dotfiles de l'utilisateur.
4. Une ligne dans le tableau ci-dessus.
