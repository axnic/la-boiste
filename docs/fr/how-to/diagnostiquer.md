# Diagnostiquer un problème

Cette page aide à lire `boiste status` et `boiste-agent status`, puis à trouver les journaux.

Pages liées : [la sortie de status](../reference/statut.md), [le CLI de l'hôte](../reference/cli-utilisateur.md), [le CLI de l'agent-sandbox](../reference/cli-agent-sandbox.md), [le relais de ports](relais-de-ports.md), [exposer ses MCP](mcp.md).

Il y a deux commandes, une par lieu. `boiste status` se lance sur l'hôte. `boiste-agent status` se lance dans l'agent-sandbox.

## Lire l'état de l'hôte

```sh
boiste status
```

La commande interroge le superviseur. Elle affiche une ligne par contrôle. Elle sort avec le code 1 si une ligne est `✗`.

| Ligne lue                                                  | Que faire                                                                                                                                                                                                                                                 |
| ---------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Superviseur arrêté : lancer boiste up.`                   | Aucun superviseur ne répond. Lancez `boiste up`. S'il ne démarre pas, `boiste up` montre lui-même les 8 dernières lignes de `~/.local/state/boiste/supervisor.log`, chacune précédée de sa date `[AAAA-MM-JJ HH:MM:SS]`. Pour le reste, lisez le fichier. |
| `✗ agent-sandbox  arrêté`                                  | Lancez `boiste up`, ou ouvrez `ssh boiste`.                                                                                                                                                                                                               |
| `✗ registry  arrêté`                                       | Lancez `boiste up`.                                                                                                                                                                                                                                       |
| `✗ mcp <nom>  vMCP : backend défaillant`                   | Le serveur MCP `<nom>` ne répond pas. Démarre-le sur l'hôte. boiste ne le relance jamais.                                                                                                                                                                 |
| `✗ mcp <nom>  vMCP injoignable depuis l'agent-sandbox ...` | Le vMCP ne répond pas. Lancez `boiste up`.                                                                                                                                                                                                                |
| `▲ mcp <nom>  absent de l'état de santé du vMCP`           | Le vMCP n'a pas encore lu le serveur. Relancez `boiste status` plus tard.                                                                                                                                                                                 |
| `▲ boiste-agent  <n> échec(s) : ...`                       | Le superviseur n'arrive pas à joindre le serveur de l'agent. À 10 échecs de suite, la ligne passe en `✗`.                                                                                                                                                 |
| `✗ boiste-agent  boiste-agent KO : ...`                    | Lisez `supervisor.log`. Vérifiez que la CA du lien gRPC existe : `~/.local/state/boiste/run/pki/ca.crt`. Lisez aussi `docker compose logs agent-sandbox`.                                                                                                 |

Quand le serveur de l'agent est KO depuis 10 contrôles de suite, le superviseur recrée l'agent-sandbox. Il ne le fait que si aucune session n'est ouverte.

## Lire l'état de l'intérieur

Dans l'agent-sandbox (`ssh boiste`) :

```sh
boiste-agent status
```

La commande demande au serveur de l'agent ses contrôles. Elle sort avec le code 1 si une ligne est `✗`, ou si le serveur est injoignable.

| Ligne lue                                                          | Que faire                                                                                                                                                |
| ------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `✗ vMCP  injoignable ...`                                          | Le vMCP est arrêté ou ne répond pas. Lancez `boiste up` sur l'hôte.                                                                                      |
| `– vMCP  aucun MCP relié`                                          | Dans `boiste status` seulement. Ce n'est pas une erreur : aucun serveur MCP n'est relié. Reliez un serveur si vous en voulez un (voir [mcp.md](mcp.md)). |
| `✗ vMCP  injoignable sur vmcp:4483 ...` dans `boiste-agent status` | Sans MCP relié, le vMCP ne tourne pas, et cette sonde le dit. Reliez un serveur (voir [mcp.md](mcp.md)).                                                 |
| `✗ vMCP  aucun outil exposé`                                       | Le vMCP répond, mais aucun backend ne donne d'outil. Regardez `boiste mcp list`.                                                                         |
| `✗ registre  ...`                                                  | Sur l'hôte : `boiste up`.                                                                                                                                |
| `✗ BuildKit  buildkit:1234 injoignable`                            | Sur l'hôte : `boiste up`.                                                                                                                                |
| `▲ Claude MCP  boiste non connecté (claude mcp add)`               | Le serveur `boiste` n'est pas connecté dans Claude. Vérifiez `claude mcp list`.                                                                          |
| `– Claude MCP  claude absent du PATH`                              | Contrôle ignoré. Ce n'est pas un échec.                                                                                                                  |
| `agent injoignable : ...`                                          | Le serveur de l'agent ne répond pas. Corrige depuis l'hôte : `boiste status`, puis `supervisor.log`.                                                     |

## Port 2222 déjà pris

Si `boiste up` échoue avec `port is already allocated` sur 2222, un autre programme tient déjà ce port sur `127.0.0.1`. Posez un autre port dans `BOISTE_SSH_PORT`, puis relancez `boiste up`. Voir [les variables d'environnement](../reference/variables-d-environnement.md).

## Une image n'est pas tirée par zot

Une image d'un hôte sans préfixe déclaré est tirée directement par BuildKit, sans identifiants. Si elle est privée, la construction échoue. Déclare un préfixe pour cet hôte avec `boiste registry add <hôte>/<préfixe>` : l'hôte devient alors un miroir de BuildKit. Voir [gérer les registres](registry.md).

## Lire les journaux

| Journal                       | Où                                               |
| ----------------------------- | ------------------------------------------------ |
| Superviseur                   | `~/.local/state/boiste/supervisor.log`           |
| Maître SSH du relais de ports | `~/.local/state/boiste/forward-master.log`       |
| Services Docker               | `docker compose logs <service>`, depuis le dépôt |

Pour le relais de ports, cherche les lignes `non relayé` dans `supervisor.log`.

Le format des lignes du superviseur est décrit dans [la fiche du superviseur](../reference/ux/supervisor.md).
