# À propos du superviseur

Le superviseur est le programme de l'hôte qui démarre la pile quand une session s'ouvre, l'arrête quand elle ne sert plus, et rapporte son état à `la-boiste`.

## Pourquoi il existe

Une pile qui tourne en permanence consomme des ressources pour rien. L'éteindre à la main est pénible. Il faut un programme qui sait si elle sert.

Ce programme ne peut pas être dans l'agent-sandbox. Un processus interne ne doit pas décider de son propre arrêt. Il ne doit pas non plus avoir accès à Docker.

Le superviseur vit donc sur l'hôte, hors de Docker, avec les droits du propriétaire.

Il a un second rôle. L'agent-sandbox ne voit pas l'hôte. Quelqu'un sur l'hôte doit savoir ce qui tourne : conteneurs, relais de ports, backends du vMCP, `la-boiste-agent`.

## Comment il démarre

Le superviseur n'est pas un service compose. C'est la commande `la-boiste supervisor run`.

`la-boiste ssh`, `la-boiste wake` et `la-boiste up` la lancent si personne ne répond sur le socket. Elle est lancée détachée :

- dans une nouvelle session, sans terminal ;
- avec `stdin` sur `/dev/null` ;
- avec `stdout` et `stderr` ajoutés à `supervisor.log` (mode 0600).

```mermaid
sequenceDiagram
  participant C as la-boiste (ssh, wake, up)
  participant S as la-boiste supervisor run
  participant F as dossier d'état
  C->>F: le socket supervisor.sock répond-il ? (1 s)
  alt personne ne répond
    C->>S: lance, détaché
    S->>S: lit BOISTE_IDLE_MINUTES (entier positif ou nul)
    S->>F: charge la CA gRPC (ca.crt, ca.key)
    S->>S: s'émet un certificat boiste-supervisor
    S->>F: prend le verrou supervisor.sock.lock
    S->>F: crée supervisor.sock (mode 0600)
    C->>F: attend la réponse du socket, 5 s au plus
  end
```

Le superviseur refuse de démarrer dans ces cas :

- `BOISTE_IDLE_MINUTES` n'est pas un entier positif ou nul ;
- la CA gRPC est absente (`ca.crt`) : le message demande de lancer `mise run install` ou `mise run grpc:ca` ;
- la clé de la CA est lisible par d'autres, ou appartient à un autre utilisateur ;
- un autre superviseur tient le verrou (message `superviseur déjà lancé`) ;
- le chemin du socket est trop long (103 octets au plus) ;
- `docker` ou `ssh` est introuvable (le superviseur sort avec le code 1 et l'écrit dans `supervisor.log`).

Si le superviseur ne répond pas au bout de 5 secondes, la commande échoue et renvoie vers `supervisor.log`.

### L'API

Le superviseur sert une API gRPC sur le socket Unix `supervisor.sock`, dans le dossier d'état.

- Le socket a le mode 0600. Le dossier d'état a le mode 0700.
- Le serveur ferme toute connexion venant d'un autre utilisateur.
- Il n'y a pas de TLS sur ce socket. Le mode du fichier suffit.
- Un verrou `flock` sur `supervisor.sock.lock` garantit qu'un seul superviseur tourne.

| Appel     | Effet                                                                               |
| --------- | ----------------------------------------------------------------------------------- |
| `Status`  | renvoie les contrôles, relance l'horloge d'inactivité                               |
| `Session` | flux ouvert pendant toute une connexion ssh ; démarre la pile si sshd ne répond pas |
| `Refresh` | applique un changement : cible vMCP, registre ou agent-sandbox                      |
| `Stop`    | arrête toute la pile, puis termine le superviseur                                   |

Les appels du superviseur vers `la-boiste-agent` passent par le réseau, en mTLS. Voir [Interactions](../interactions.md#le-renouvellement-des-certificats).

## Les sessions

Chaque connexion `ssh la-boiste` passe par `la-boiste ssh`. Cette commande ouvre un appel `Session` et le garde ouvert tant que la connexion vit. Le superviseur compte ces appels.

Quand sshd ne répond pas, le superviseur démarre la pile, puis dit à `la-boiste ssh` qu'il peut relayer.

## Le tour : chaque 15 secondes

Pendant un `la-boiste up`, le tour saute le contrôle du conteneur : l'agent-sandbox n'existe pas encore.

```mermaid
flowchart TD
  start["tour (toutes les 15 s)"] --> ps{"le conteneur agent-sandbox tourne ?"}
  ps -->|"arrêté"| exit0["journalise, sort (code 0)"]
  ps -->|"oui, ou état inconnu"| probe["sonde la-boiste-agent (mTLS)"]
  probe --> pending["recrée les services marqués,<br/>s'il n'y a aucune session"]
  pending --> status["écrit share/status"]
  status --> active{"session ouverte ?"}
  active -->|"oui"| reset["l'horloge d'inactivité repart"]
  active -->|"non"| idle{"inactif depuis<br/>BOISTE_IDLE_MINUTES ?"}
  idle -->|"non"| start
  idle -->|"oui, et la valeur n'est pas 0"| stop["ferme le relais,<br/>compose stop de toute la pile,<br/>sort (code 10)"]
  reset --> start
```

Une deuxième boucle tourne toutes les 5 secondes : le relais de ports.

### Ce qui compte comme activité

- une session ouverte ;
- une commande reçue (`Status`, `Refresh`, `Stop`) : elle relance l'horloge.

Il n'y a pas de plafond de durée.

### Ce que fait l'arrêt à l'inactivité

- Le superviseur ferme le relais de ports.
- Il arrête toute la pile : `agent-sandbox`, `vmcp`, `guard`, `registry` et `buildkit`.
- Il sort avec le code 10.
- Quand docker ne répond pas pendant 4 tours (une minute), il sort avec le code 11 sans rien arrêter : la pile reste en l'état, et le prochain `la-boiste up` relance le superviseur quand docker répond.

Les volumes sont conservés.

### Les sorties du superviseur

| Cause                                   | Code de sortie                  |
| --------------------------------------- | ------------------------------- |
| arrêt à l'inactivité                    | 10                              |
| `Stop` reçu (`la-boiste down`)             | 0                               |
| conteneur `agent-sandbox` arrêté        | 0                               |
| signal `SIGTERM` ou `SIGINT`            | 0 (le relais est fermé d'abord) |
| erreur de démarrage ou du serveur d'API | 1                               |

Un superviseur tué par `kill -9` ne peut pas fermer le maître ssh du relais. Le maître reste jusqu'à l'arrêt de l'agent-sandbox, ou jusqu'au prochain superviseur, qui le remplace.

## Les changements différés

`mcp add`, `mcp remove` et `registry add|remove` envoient `Refresh` au superviseur.

- Pour le vMCP, le superviseur marque `vmcp`. Pour le registre, il marque `registry` et `buildkit` (le fichier `buildkitd.toml` change aussi). Il recrée le service tout de suite s'il n'y a aucune session. Sinon, il le recrée au premier tour sans session.
- Pour la cible `agent-sandbox` (`la-boiste up`), le superviseur refuse s'il y a des sessions, sauf avec `--force`. Pendant le `up`, les tours ne concluent pas à un arrêt, car le conteneur n'existe pas encore.
- Sans superviseur, rien n'est envoyé. Le prochain `la-boiste up` applique le changement.

Quand il ne reste aucun backend, le superviseur recrée le service `vmcp`, qui garde son backend intégré.

## Le relais de ports

Un serveur qui écoute sur `127.0.0.1` dans l'agent-sandbox est joignable sur le même port de `127.0.0.1` de l'hôte. Il faut une dizaine de secondes. Aucune commande n'est nécessaire.

Règles :

- Seules les écoutes sur `127.0.0.1` sont relayées. Le port 22 ne l'est jamais.
- Seules les écoutes tenues par un processus de l'utilisateur `agent` sont relayées. Une écoute dont le propriétaire est illisible n'est pas relayée.
- Les processus dont l'exécutable correspond à `BOISTE_RELAY_IGNORE_EXE` sont ignorés (variable du conteneur, voir `overlays/`).
- Un port déjà pris sur l'hôte est refusé. Le superviseur ne remplace jamais le serveur de l'hôte. Le refus est journalisé une fois. Le port est réessayé à chaque tour du relais.
- Le maître ssh passe par l'alias `la-boiste-direct` (sans ProxyCommand). Il n'ouvre pas de session sur le superviseur.
- Le maître ssh écrit son propre journal dans `forward-master.log`.

Mode d'emploi : [Relayer un port](../../how-to/relais-de-ports.md).

## Comment il rapporte l'état

`la-boiste status` appelle `Status`. Le superviseur répond avec des contrôles :

- `superviseur`, avec le nombre de sessions ;
- `agent-sandbox`, `vMCP` (s'il y a des backends) et `registry` ;
- `relais` ;
- `inactivité` ;
- un contrôle `mcp <nom>` par backend, quand l'agent-sandbox tourne ;
- `la-boiste-agent`, suivi des contrôles que `la-boiste-agent` rapporte lui-même.

La santé des backends vient du vMCP. Le superviseur la lit depuis l'agent-sandbox : `docker compose exec`, puis `curl http://vmcp:4483/api/backends/health`. L'hôte n'atteint pas le vMCP. Le superviseur mesure ainsi ce que voit l'agent.

Le superviseur écrit aussi `share/status` (JSON) à chaque tour et après chaque `Refresh`. Ce fichier ne contient que des noms et des états. Il ne contient aucun jeton. L'agent-sandbox ne le lit pas.

La liste des noms de backends est lue dans `mcp.json` au démarrage, puis à chaque `Refresh` du vMCP.

Les formats sont dans la [référence du statut](../../reference/statut.md).

## La santé de `la-boiste-agent`

À chaque tour, le superviseur appelle `Status.Get` sur `127.0.0.1:4484`.

- Un échec est compté, avec un avertissement.
- Après 10 échecs de suite, `la-boiste-agent` est KO.
- Le superviseur redémarre alors l'agent-sandbox, seulement si aucune session n'est ouverte. Sinon il journalise et attend.

## Ce qu'il ne fait pas

- Il ne signe aucun certificat SSH. `la-boiste ssh` vérifie le certificat de l'utilisateur avant d'ouvrir une session.
- Il ne lance, ne relance ni ne surveille les MCP du propriétaire. Un backend en panne est signalé, jamais redémarré.
- Il ne touche à aucun jeton de registre.
- Il ne démarre pas tout seul avec l'hôte.

Il journalise dans `supervisor.log`. Si `la-boiste ssh`, `wake` ou `up` ne parviennent pas à le démarrer, leur message renvoie vers ce journal. Voir [Diagnostiquer](../../how-to/diagnostiquer.md).

## Pour aller plus loin

- [À propos de la CLI utilisateur](../lieux/cli-utilisateur.md) : `ssh`, `wake`, `down`
- [À propos de l'agent-sandbox](../lieux/agent-sandbox.md)
- [À propos de vMCP](vmcp.md) : la source de l'état des backends
- [Cycle de vie](../cycle-de-vie.md) et [Interactions entre composants](../interactions.md)
- Référence : [fichiers d'état](../../reference/fichiers-d-etat.md), [statut](../../reference/statut.md)
- Guides : [relayer un port](../../how-to/relais-de-ports.md), [régler le délai d'inactivité](../../how-to/delai-d-inactivite.md), [diagnostiquer](../../how-to/diagnostiquer.md)
