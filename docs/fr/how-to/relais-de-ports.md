# Ouvrir sur l'hôte un serveur lancé dans l'agent-sandbox

Cette page explique comment joindre depuis l'hôte un serveur qui tourne dans l'agent-sandbox.

Un serveur qui écoute sur `127.0.0.1` dans l'agent-sandbox est joignable sur le même port de `127.0.0.1` de l'hôte. Aucune commande n'est à lancer.

Pages liées : [le superviseur](../explanation/composants/superviseur.md), [les interactions](../explanation/interactions.md), [le délai d'inactivité](delai-d-inactivite.md), [diagnostiquer](diagnostiquer.md).

## Comment ça marche

```mermaid
flowchart LR
    N["Navigateur de l'hôte<br/>127.0.0.1:5173"] --> F["Tunnel ssh<br/>maître du superviseur"]
    F -->|"boiste-direct<br/>port 2222"| G["guard<br/>127.0.0.1:2222"]
    G --> A["agent-sandbox<br/>serveur sur 127.0.0.1:5173"]
    S["Superviseur<br/>toutes les 5 s"] -.->|"lit /proc/net/tcp"| A
    S -.->|"ouvre ou ferme les relais"| F
```

Toutes les 5 secondes, le superviseur lit les écoutes de l'agent-sandbox. Il ouvre un relais pour chaque nouveau port. Il ferme le relais d'un port qui disparaît.

## Avant de commencer

- L'agent-sandbox est démarrée (`ssh boiste` ou `boiste up`). Le superviseur tourne donc.
- `mise run install` a écrit le bloc SSH : le relais utilise l'alias `boiste-direct`.

## Relayer un port

1. Dans l'agent-sandbox, lancez votre serveur en l'attachant à `127.0.0.1`. Exemple : un serveur de développement sur le port 5173.
2. Attendez une dizaine de secondes.
3. Sur l'hôte, ouvre `http://127.0.0.1:5173`.

Le port est le même des deux côtés.

## Ce qui n'est pas relayé

| Cas                                                                       | Raison                                                                                                                                                  |
| ------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Écoute sur `0.0.0.0`                                                      | Seul `127.0.0.1` est relayé.                                                                                                                            |
| Port 22                                                                   | C'est sshd.                                                                                                                                             |
| Écoute d'un processus qui n'est pas à l'utilisateur `agent`, ou illisible | Le superviseur lit les sockets en tant que `agent`.                                                                                                     |
| Processus dont l'exécutable correspond à `BOISTE_RELAY_IGNORE_EXE`        | Variable pour le runtime d'un client. Elle se règle dans `compose.override.yaml`. Voir [l'exemple de client externe](../../../examples/orca/README.md). |
| Port déjà utilisé sur l'hôte                                              | Le superviseur ne prend jamais la place d'un serveur de l'hôte.                                                                                         |

## Voir pourquoi un port n'est pas relayé

```sh
grep 'non relayé' ~/.local/state/boiste/supervisor.log
```

Exemple : `port 5173 non relayé : ... address already in use`. Le message est écrit une fois. Libère le port sur l'hôte : le relais s'ouvre au tour suivant.

## Relais et inactivité

Un port relayé ne compte pas comme une activité. Seule une session SSH ouverte garde l'agent-sandbox allumée. À l'arrêt pour inactivité, le relais est fermé.

Le trafic qui passe dans le relais n'est pas mesuré. Seule l'existence du relais compte.

À l'arrêt, le superviseur ferme le relais en premier. Si le superviseur est tué par `kill -9`, le relais reste ouvert. Le prochain superviseur le remplace.
