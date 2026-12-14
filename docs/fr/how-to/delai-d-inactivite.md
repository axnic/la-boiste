# Régler le délai d'inactivité

Cette page explique comment changer le temps après lequel l'agent-sandbox s'arrête seule.

Pages liées : [le superviseur](../explanation/composants/superviseur.md), [le cycle de vie](../explanation/cycle-de-vie.md), [les variables d'environnement](../reference/variables-d-environnement.md), [le relais de ports](relais-de-ports.md).

## Ce qui compte comme activité

Le superviseur vérifie l'activité toutes les 15 secondes. Il arrête toute la pile quand les points suivants sont vrais pendant `BOISTE_IDLE_MINUTES` minutes (30 par défaut) :

- aucune session SSH n'est ouverte ;
- aucune commande n'est arrivée au superviseur : tout appel (`status`, `wake`, `up`, `mcp`, `registry`, `down`) relance l'horloge.

Une session SSH est une connexion ouverte par `la-boiste ssh`. Un agent de code qui tourne sans session SSH ne compte pas. Un port relayé ne compte pas non plus : il ne garde pas l'agent-sandbox allumée.

Il arrête l'agent-sandbox, le vMCP, `guard`, le registre et BuildKit. Le superviseur s'arrête aussi, avec le code 10. Le délai d'inactivité ne garde rien allumé.

## Avant de commencer

Le superviseur lit `BOISTE_IDLE_MINUTES` une seule fois, au démarrage. Il reçoit l'environnement du processus qui le lance : `ssh la-boiste`, `la-boiste wake` ou `la-boiste up`.

Un superviseur déjà en marche garde sa valeur.

## Changer le délai

1. Posez la variable dans le shell d'où vous lancez `ssh` :

   ```sh
   export BOISTE_IDLE_MINUTES=60
   ```

2. Arrêtez le superviseur :

   ```sh
   la-boiste down
   ```

3. Relancez avec `ssh la-boiste` ou `la-boiste up`.

La valeur est un entier supérieur ou égal à 0. Une autre valeur fait échouer le superviseur avec ce message dans `supervisor.log` :

```text
BOISTE_IDLE_MINUTES : entier positif attendu, reçu "<valeur>"
```

## Ne jamais arrêter seule

Posez `BOISTE_IDLE_MINUTES=0`, puis suivez les trois étapes ci-dessus.

## Garder `ControlPersist` sous le délai

Le bloc SSH écrit par `mise run install` fixe `ControlPersist 10m`. La connexion maîtresse reste ouverte jusqu'à la fin de `ControlPersist` après la dernière session. Elle compte comme une session ouverte tant qu'elle vit. L'horloge d'inactivité repart à sa fermeture.

L'arrêt a donc lieu `ControlPersist` + `BOISTE_IDLE_MINUTES` après la dernière session. Avec les valeurs par défaut, 10 + 30 minutes.

## Vérifier

```sh
la-boiste status
```

La ligne `inactivité` donne l'état :

| Texte                                                      | Sens                               |
| ---------------------------------------------------------- | ---------------------------------- |
| `<n> session(s) ouverte(s) : pas d'arrêt`                  | Une session garde l'agent-sandbox. |
| `arrêt dans <durée> sans session`                          | Le décompte tourne.                |
| `arrêt après inactivité désactivé (BOISTE_IDLE_MINUTES=0)` | Aucun arrêt automatique.           |

Chaque appel de `la-boiste status` relance le décompte.
