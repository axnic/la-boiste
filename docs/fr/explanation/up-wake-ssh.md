# Différence entre `up`, `wake` et `ssh`

Cette page explique à quoi servent `la-boiste up`, `la-boiste wake` et `la-boiste ssh`, et pourquoi on ne les remplace pas l'un par l'autre.

Pages liées : [cycle de vie](cycle-de-vie.md), [interactions entre composants](interactions.md), [commandes de la CLI utilisateur](../reference/cli-utilisateur.md), [régler le délai d'inactivité](../how-to/delai-d-inactivite.md).

## En bref

| Commande      | Qui l'appelle                 | Ce qu'elle fait                                                                                      | Ce qu'elle ne fait pas                                      |
| ------------- | ----------------------------- | ---------------------------------------------------------------------------------------------------- | ----------------------------------------------------------- |
| `la-boiste up`   | vous                          | Construit les images, puis démarre la pile : agent-sandbox, registry, et vMCP s'il y a des backends. | Elle ne relaie aucune connexion.                            |
| `la-boiste wake` | vous, ou un script            | Démarre le superviseur s'il ne tourne pas, puis relance son délai d'inactivité.                      | Elle ne démarre pas l'agent-sandbox.                        |
| `la-boiste ssh`  | le `ProxyCommand` du bloc ssh | Ouvre une session, démarre l'agent-sandbox si besoin, puis relaie la connexion.                      | Vous ne la lancez pas à la main : vous lancez `ssh la-boiste`. |

## `up` : construire et démarrer la pile

- `up` construit les images, vMCP compris, à chaque appel.
- Elle construit les images, puis démarre `guard`, l'agent-sandbox, `registry`, `buildkit` et le vMCP si `vmcp.yaml` existe.
- Elle refuse de s'exécuter si une session est ouverte. `--force` passe outre ce refus.
- `up` construit les images à chaque appel. `--upgrade` ajoute seulement `--pull` (`docker compose build --pull`), puis les services sont recréés.

Usage : le premier démarrage, et après un changement de configuration ou d'image. Voir [Mettre à jour la-boiste](../how-to/mettre-a-jour.md).

## `wake` : garder le superviseur éveillé

- `wake` démarre le superviseur s'il ne tourne pas.
- Elle relance son délai d'inactivité (`BOISTE_IDLE_MINUTES`).
- Elle ne démarre pas l'agent-sandbox et ne relaie rien.
- Elle n'écrit rien en fonctionnement normal. Code 0.

Fiche : [`la-boiste wake`](../reference/ux/wake.md).

## `ssh` : ouvrir une session

- `la-boiste ssh` est appelée par le `ProxyCommand` du bloc ssh. Vous écrivez `ssh la-boiste`, ssh la lance.
- Elle vérifie le certificat SSH, puis démarre le superviseur s'il ne tourne pas.
- Elle ouvre une session sur le superviseur pour toute la durée de la connexion. Une session ouverte garde l'agent-sandbox allumée.
- Si sshd ne répond pas, le superviseur démarre l'agent-sandbox et attend sshd, jusqu'à 180 secondes. Deux étapes s'affichent alors sur stderr, avec un spinner chacune : `Démarrage de l'agent-sandbox`, puis `Attente de sshd`. stdout reste réservé au flux SSH.
- Si l'agent-sandbox tourne déjà, rien ne s'affiche.
- Elle relaie ensuite la connexion vers sshd.

Fiche : [`la-boiste ssh`](../reference/ux/ssh.md).

## Laquelle choisir

```mermaid
flowchart TD
  Q{"Que veux-tu faire ?"}
  Q -->|"installer ou changer la pile"| UP["la-boiste up"]
  Q -->|"ouvrir un terminal dans l'agent-sandbox"| SSH["ssh la-boiste<br/>(appelle la-boiste ssh)"]
  Q -->|"éviter l'arrêt pour inactivité"| WAKE["la-boiste wake"]
```
