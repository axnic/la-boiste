# Interface : `boiste supervisor run`

Cette fiche décrit ce que le superviseur écrit dans son journal et comment il se termine.

Lieu : hôte. `supervisor run` est une commande cachée de l'aide. Personne ne la lance à la main : `boiste ssh`, `boiste wake` et `boiste up` la démarrent, détachée et sans terminal, quand aucun superviseur ne répond sur son socket.

Pages liées : [règles communes](../ux.md), [commande](../cli-utilisateur.md#supervisor), [composant superviseur](../../explanation/composants/superviseur.md), [relais de ports](../../how-to/relais-de-ports.md).

## Écran

Le démon n'a aucun écran, aucun en-tête et aucun symbole. Ses messages vont sur stderr, que le lancement détaché redirige vers `<état>/supervisor.log` (ajout, mode 0600).

Forme d'une ligne : `AAAA-MM-JJTHH:MM:SS±HH:MM <message>`.

Quand `boiste up` échoue, il montre les 8 dernières lignes du fichier avec la date réécrite en `[AAAA-MM-JJ HH:MM:SS]`, atténuée. Le fichier garde la forme ci-dessus.

Le superviseur sert l'API gRPC sur `<état>/supervisor.sock` (mode 0600, connexions d'un autre utilisateur fermées, sans TLS). Un verrou `flock` sur `<état>/supervisor.sock.lock` garantit qu'un seul superviseur tourne. Un tour a lieu toutes les 15 secondes, la synchronisation du relais de ports toutes les 5 secondes.

## Messages du journal

| Message                                                                         | Quand                                                                                             |
| ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| `superviseur prêt sur <socket>`                                                 | Le socket est ouvert.                                                                             |
| `backends relus : <n>`                                                          | Le superviseur a relu `mcp.json` (au démarrage d'un `up`, ou après `mcp add` et `mcp remove`).    |
| `mcp.json : relecture des backends : <erreur> (liste gardée)`                   | La relecture est impossible.                                                                      |
| `vMCP arrêté : aucun backend`                                                   | Plus aucun backend : le service `vmcp` est arrêté.                                                |
| `<service> : recréation différée, <n> session(s) ouverte(s)`                    | La recréation de `vmcp`, ou de `registry` et `buildkit`, attend la fin des sessions.              |
| `share/status : <erreur>`                                                       | Le fichier `share/status` n'a pas pu être écrit.                                                  |
| `redémarrage différé : <erreur>`                                                | Une recréation différée a échoué. Elle est retentée au tour suivant.                              |
| `tunnel vers l'agent-sandbox ouvert`                                            | Le relais ouvre sa connexion ssh maîtresse.                                                       |
| `tunnel coupé : les relais sont perdus, nouveau tunnel (<détail>)`              | La connexion maîtresse est tombée.                                                                |
| `port <n> relayé : 127.0.0.1:<n> de l'hôte vers l'agent-sandbox`                | Un port ouvert par l'agent est relayé.                                                            |
| `port <n> : relais fermé`                                                       | Le port n'est plus ouvert dans l'agent-sandbox.                                                   |
| `port <n> : relais non fermé : <erreur>`                                        | La fermeture d'un relais a échoué.                                                                |
| `port <n> non relayé : <erreur>`                                                | Le relais d'un port a échoué (par exemple, port déjà pris sur l'hôte). Écrit une fois par erreur. |
| `relais : <erreur>`                                                             | La synchronisation du relais échoue. Écrit une fois par erreur.                                   |
| `relais : fermeture : <erreur>`                                                 | La fermeture du relais a échoué.                                                                  |
| `relais fermé`                                                                  | Le relais est fermé.                                                                              |
| `boiste-agent KO : <n> échecs, <n> session(s) ouverte(s) : pas de redémarrage`  | 10 échecs de suite de la sonde de l'agent, mais une session est ouverte.                          |
| `boiste-agent KO : <n> échecs, aucune session : redémarrage de l'agent-sandbox` | 10 échecs de suite, aucune session : l'agent-sandbox est recréé.                                  |
| `agent-sandbox : redémarrage raté : <erreur>`                                   | Ce redémarrage a échoué.                                                                          |
| `agent-sandbox : état inconnu, le superviseur continue : <erreur>`              | docker ne dit pas l'état du conteneur.                                                            |
| `agent-sandbox : conteneur arrêté, le superviseur sort`                         | Le conteneur n'est plus en marche.                                                                |
| `inactivité : arrêt raté, nouvel essai au prochain tour : <erreur>`             | L'arrêt pour inactivité a échoué.                                                                 |
| `inactivité : pas de session depuis <n> min, agent-sandbox arrêté`              | Le délai d'inactivité est atteint.                                                                |
| `signal <nom> : sortie du superviseur`                                          | `SIGTERM` ou `SIGINT` reçu.                                                                       |

Un message d'erreur de démarrage est écrit avec la même forme, puis le superviseur sort avec le code 1.

## Sortie

| Code | Cas                                                                                                                                                                                                                                                     |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 0    | Signal reçu, arrêt demandé par `boiste down`, ou conteneur de l'agent-sandbox arrêté.                                                                                                                                                                   |
| 10   | Arrêt de la pile entière pour inactivité. Le relais est fermé en premier.                                                                                                                                                                               |
| 1    | Erreur au démarrage : `BOISTE_IDLE_MINUTES : entier positif attendu, reçu "<v>"`, docker ou ssh introuvable, CA gRPC absente ou illisible (clé lisible par d'autres, ou d'un autre propriétaire), `superviseur déjà lancé`, chemin de socket trop long. |

## Transitions

| De     | Condition                                            | Vers                                        | Code |
| ------ | ---------------------------------------------------- | ------------------------------------------- | ---- |
| départ | erreur de configuration, ou autre superviseur vivant | fin, ligne d'erreur datée                   | 1    |
| départ | configuration valide                                 | boucle                                      |      |
| boucle | `Refresh` du vMCP                                    | ligne `backends relus`                      |      |
| boucle | le relais change                                     | lignes `port <n> …`, `tunnel …`, `relais …` |      |
| boucle | inactivité atteinte, arrêt réussi                    | fin                                         | 10   |
| boucle | inactivité atteinte, arrêt raté                      | boucle                                      |      |
| boucle | conteneur arrêté                                     | fin                                         | 0    |
| boucle | `boiste down` (appel `Stop`)                         | fin                                         | 0    |
| boucle | `SIGTERM` ou `SIGINT`                                | fin                                         | 0    |
