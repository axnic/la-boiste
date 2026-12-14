# À propos de guard

`guard` (service compose `guard`) possède le réseau de l'agent-sandbox et lui ferme l'accès au loopback de l'hôte.

## Le problème

Les MCP du propriétaire écoutent sur le loopback de l'hôte. L'agent-sandbox atteint l'hôte par `host.docker.internal`.

Sans précaution, l'agent pourrait appeler directement un service local de l'hôte. Il contournerait le vMCP, qui doit être le seul chemin vers ces outils.

`guard` ferme ce chemin.

## Ce que c'est

Un conteneur minimal : une image Debian avec `iptables`. Au démarrage, il suit ce parcours :

```mermaid
flowchart TD
  start["démarrage"] --> clean["efface son signal de prêt"]
  clean --> resolve["résout host.docker.internal"]
  resolve --> ok{"adresse trouvée ?"}
  ok -->|"non"| stop["s'arrête, sans règle ni signal de prêt"]
  ok -->|"oui"| rule["pose la règle REJECT vers cette adresse<br/>(iptables -I OUTPUT -d adresse -j REJECT)"]
  rule --> ready["signale qu'il est prêt"]
  ready --> wait["attend (sleep infinity)"]
```

L'adresse n'est pas figée. C'est `0.250.250.254` avec Docker Desktop. Sous Linux, c'est l'adresse que Docker donne à `host-gateway`.

Le nom de machine du conteneur est `la-boiste`. L'agent-sandbox le voit, car il partage le réseau de `guard`.

## Pourquoi un conteneur dédié qui partage son réseau

Une règle posée par l'agent-sandbox lui-même ne vaut rien : il pourrait la retirer.

Ici, `agent-sandbox` n'a pas de réseau à lui. Il utilise celui de `guard` (`network_mode: service:guard`). Il n'a ni port publié, ni capacité `NET_ADMIN`. Il ne peut pas toucher à la règle.

L'ordre de démarrage est imposé par compose. `agent-sandbox` attend que le contrôle de santé de `guard` réussisse. Ce contrôle vérifie que `guard` a signalé qu'il est prêt. Il tourne toutes les 2 secondes, 30 essais au plus. Aucune requête de l'agent-sandbox ne part avant la règle.

Si `guard` redémarre sans `agent-sandbox`, la règle est reposée. L'agent-sandbox n'a alors plus de route réseau tant qu'il n'est pas redémarré. Son propre contrôle de santé le détecte : il vérifie sshd et une route par défaut.

## Les droits de `guard`

| Réglage        | Valeur                   | Raison                                                    |
| -------------- | ------------------------ | --------------------------------------------------------- |
| `user`         | `0:0` (root)             | `iptables` l'exige                                        |
| `cap_drop`     | `ALL`                    | aucune capacité par défaut                                |
| `cap_add`      | `NET_ADMIN`              | poser la règle `REJECT` : c'est la seule capacité ajoutée |
| `security_opt` | `no-new-privileges:true` | pas d'élévation de privilège                              |
| `init`         | `true`                   | répond aux signaux                                        |
| `restart`      | `unless-stopped`         |                                                           |

`NET_ADMIN` est la seule raison d'être de ce conteneur. Il est donné à `guard`, qui ne lit ni ne transforme le trafic, et jamais à l'agent-sandbox.

## Les ports publiés

`guard` publie deux ports, tous deux sur le loopback de l'hôte :

| Port de l'hôte                                | Vers                               | Usage                                    |
| --------------------------------------------- | ---------------------------------- | ---------------------------------------- |
| `127.0.0.1:2222` (variable `BOISTE_SSH_PORT`) | port 22 : sshd de l'agent-sandbox  | connexion SSH                            |
| `127.0.0.1:4484`                              | port 4484 : `la-boiste-agent _ serve` | le superviseur interroge l'agent en mTLS |

Rien d'autre de l'agent-sandbox n'est publié.

## Ce que `guard` ne couvre pas

La frontière est étroite.

- Il ne filtre que l'adresse de `host.docker.internal`. Internet et le réseau local restent joignables depuis l'agent-sandbox. Il n'y a pas de filtrage de sortie.
- Il ne protège pas contre un service de l'hôte lié à `0.0.0.0`. Un tel service reste joignable par l'IP de l'hôte sur le réseau local. Les MCP reliés doivent donc écouter sur `127.0.0.1`. Voir [Exposer ses MCP](../../how-to/mcp.md).
- Il ne couvre que `agent-sandbox`. `vmcp`, `registry` et `buildkit` ne sont pas dans son espace réseau. La règle ne s'applique pas à eux, ni aux étapes de construction de `buildkit`. Le démon Docker de l'agent a son propre garde, une seconde instance de cette image : voir [À propos de docker](docker.md).
- Il ne lit ni ne transforme le trafic. Il ne garde ni volume ni secret.

## Portabilité

La résolution de l'adresse au démarrage couvre Docker Desktop et Linux. Le chemin Linux est prévu par le code. Il n'est pas vérifié sur un Linux réel.

## Fonctionnement

```mermaid
flowchart LR
  host["hôte 127.0.0.1:2222"] --> guard["guard :22"] --> sshd["sshd (agent-sandbox, même réseau)"]
  sandbox["agent-sandbox"] -->|"internet, réseau local"| pass["passe"]
  sandbox -->|"adresse de host.docker.internal"| reject["REJECT (règle de guard)"]
```

## Pour aller plus loin

- [À propos de l'agent-sandbox](../lieux/agent-sandbox.md)
- [À propos de vMCP](vmcp.md) : le seul chemin vers les MCP de l'hôte
- [Vue d'ensemble](../fonctionnement.md)
- Guide : [Exposer ses MCP à l'agent-sandbox](../../how-to/mcp.md)
- Référence : [compose](../../reference/compose.md)
