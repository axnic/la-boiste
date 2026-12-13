# Politique de sécurité

## Signaler une vulnérabilité

Ne pas ouvrir d'issue publique pour une faille. Utiliser le signalement privé de GitHub :
<https://github.com/axnic/la-boiste/security/advisories/new>.

Indiquer :

- la version ou le commit concerné, et le système (macOS, Linux, Docker ou autre runtime) ;
- les étapes pour reproduire, avec la commande ou la configuration exacte ;
- l'effet obtenu (accès à l'hôte, à un secret, à un autre conteneur, contournement de l'isolation).

## Délais

- Accusé de réception : sous 72 heures ouvrées.
- Premier diagnostic et classement de gravité : sous 7 jours.
- Correctif ou plan de correction : visé selon la gravité, et publié avec un avis de sécurité (GitHub advisory) une fois le correctif disponible.

## Versions supportées

Le projet est en phase de publication initiale : seule la branche `main` reçoit des corrections. Une fois des versions taguées,
ce tableau listera les versions qui reçoivent des correctifs de sécurité.

## Périmètre

Dans le périmètre : l'isolation de l'agent-sandbox (ce qui sort de la sandbox vers l'hôte, les secrets, le réseau), le lien SSH,
le relais de ports, la gestion des certificats et des clés de la CA, et les tokens de registry.

Hors périmètre, ou limites connues et documentées : le vMCP n'a pas d'authentification par défaut (voir [`docs/fr/explanation/composants/vmcp.md`](docs/fr/explanation/composants/vmcp.md)) ; les vulnérabilités des images et des outils tiers doivent être signalées à leurs
projets amont.

## Privilèges accordés, et pourquoi

Ces choix sont délibérés. Ils sont expliqués dans la documentation :

- **`buildkit`** tourne avec les profils `seccomp` et `apparmor` désactivés : le mode rootless a besoin de créer ses propres espaces
  d'utilisateurs, que les profils par défaut de Docker interdisent. Voir
  [`docs/fr/explanation/composants/buildkit.md`](docs/fr/explanation/composants/buildkit.md).
- **`guard`** a la capacité `NET_ADMIN` : il pose la règle de réseau qui empêche l'agent-sandbox d'atteindre le loopback de
  l'hôte, et il est le seul à pouvoir la poser. Voir
  [`docs/fr/explanation/composants/guard.md`](docs/fr/explanation/composants/guard.md).

Toute autre capacité ou montage qui sortirait de ces deux cas est une régression, à signaler.
