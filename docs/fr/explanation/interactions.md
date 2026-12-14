# Interactions entre composants

Cette page suit les flux un par un : qui parle à qui, dans quel ordre, et par quel chemin.

La [vue d'ensemble](fonctionnement.md) montre qui est où. Cette page montre ce qui se passe dans le temps.

Un fil relie tous les flux. L'agent-sandbox ne détient rien. Chaque fois qu'il lui faut une capacité, elle passe par un composant qui la détient. Aucun chemin n'ajoute de pouvoir à l'agent-sandbox.

Les diagrammes suivent le code. Les durées citées sont celles du code.

## Démarrer la pile : `la-boiste up`

`la-boiste up` construit l'image et recrée les conteneurs. Le superviseur fait le travail.

```mermaid
sequenceDiagram
  actor U as Utilisateur
  participant C as la-boiste up
  participant Z as fichiers de zot
  participant S as superviseur
  participant D as docker compose
  participant P as pile (conteneurs)
  U->>C: la-boiste up [--upgrade] [--force]
  C->>C: vérifie que le dossier d'état est absolu
  C->>Z: écrit config.json et htpasswd s'ils manquent
  C->>S: ping sur supervisor.sock
  alt le superviseur ne répond pas
    C->>S: lance la-boiste supervisor run, détaché (journal : supervisor.log)
    Note over S: charge la CA gRPC, s'émet un certificat,<br/>ouvre le socket, prend le verrou
    C->>S: attend la réponse du socket, 5 s au plus
  end
  C->>S: Refresh(cible sandbox, upgrade, force)
  alt sessions ouvertes et pas --force
    S-->>C: refus : n session(s) ouverte(s)
  else
    S->>S: marque « up en cours » (les tours ne concluent pas à un arrêt)
    S->>S: écrit buildkitd.toml
    S->>D: compose build (avec --pull si --upgrade), à chaque up
    S->>D: compose up -d --build --force-recreate<br/>guard agent-sandbox registry buildkit [vmcp si vmcp.yaml existe]
    D->>P: démarre les services
    S-->>C: terminé
    C-->>U: Pour vérifier : la-boiste status.
  end
```

Points à retenir :

- `la-boiste up` ne parle pas à Docker lui-même. Le superviseur lance `docker compose`.
- La CA gRPC doit exister avant le superviseur. Sans elle, le superviseur ne démarre pas.
- Le client attend au plus 20 minutes. Une construction longue est permise.
- `--upgrade` retélécharge les images de base (`--pull`). Il ne recompile pas les binaires : c'est le rôle de `mise run build`.

## La connexion SSH : `la-boiste ssh` et la session

L'alias `la-boiste` du bloc ssh passe par `la-boiste ssh`, le ProxyCommand. Cette commande ouvre une **session** sur le superviseur pour toute la connexion.

```mermaid
sequenceDiagram
  participant C as ssh (client)
  participant P as la-boiste ssh
  participant S as superviseur
  participant D as docker compose
  participant G as guard (127.0.0.1:2222)
  participant X as sshd (agent-sandbox)
  C->>P: lance le ProxyCommand (hôte, port)
  P->>P: lit ssh/boiste-cert.pub (ssh-keygen -L)
  alt certificat absent, expiré ou à moins de 30 jours
    P-->>C: erreur sur stderr : lancer mise run ssh:certificate:renew
  end
  P->>S: démarre le superviseur au besoin (5 s au plus)
  P->>S: Session (flux ouvert pour toute la connexion)
  S->>S: sessions + 1
  S->>X: sshd écoute-t-il sur le port 22 ? (lit /proc/net/tcp par compose exec)
  opt sshd ne répond pas
    S->>D: compose up -d guard agent-sandbox registry buildkit [vmcp] (sans --build)
    D-->>X: guard, agent-sandbox, registry et buildkit démarrent
    S->>X: attend sshd, 180 s au plus, une vérification par seconde
  end
  S-->>P: premier événement : prêt
  P->>G: ouvre la connexion TCP vers 127.0.0.1:2222
  G->>X: sshd :22
  C-->>X: échange ssh (agent SSH transmis)
  C->>P: fin de la connexion
  P->>S: ferme le flux
  S->>S: sessions - 1, l'horloge d'inactivité repart si c'est la dernière
```

Points à retenir :

- `la-boiste ssh` ne signe jamais de certificat. Il vérifie seulement.
- `la-boiste ssh` ne construit jamais d'image. Un réveil lent à cause d'une construction serait imprévisible. Construire est un geste explicite : `la-boiste up`.
- La session compte dès son ouverture. Elle couvre le temps où sshd n'existe pas encore.
- Le superviseur ne se connecte pas à sshd pour savoir s'il répond. Il lit la table des sockets du noyau. sshd pénalise une source dont les connexions n'envoient pas d'authentification.
- Rien n'est écrit sur stdout hors du relais, car ssh possède stdout. Les erreurs vont sur stderr.
- `la-boiste wake` ne réveille rien. Il démarre le superviseur au besoin et relance son horloge d'inactivité.
- L'alias `la-boiste-direct` vise la même cible sans `la-boiste ssh`. Le relais de ports l'utilise : le superviseur ne doit pas ouvrir une session sur lui-même.

## L'arrêt à l'inactivité

Le superviseur fait un tour toutes les 15 secondes.

```mermaid
sequenceDiagram
  participant S as superviseur
  participant D as docker compose
  participant A as la-boiste-agent (agent-sandbox)
  participant R as relais de ports
  loop toutes les 15 s
    S->>D: ps agent-sandbox
    alt conteneur arrêté
      S->>S: journalise et sort (code 0)
    end
    S->>A: Status en mTLS (sonde)
    S->>D: recrée les services marqués, si aucune session
    S->>S: écrit share/status
    alt session ouverte
      S->>S: l'horloge d'inactivité repart
    else rien d'actif depuis BOISTE_IDLE_MINUTES (30 par défaut)
      S->>R: ferme le maître ssh
      S->>D: compose stop de toute la pile
      S->>S: journalise et sort (code 10)
    end
  end
```

Points à retenir :

- Une session SSH ouverte compte comme de l'activité. Un port relayé n'en est pas une.
- Une commande reçue par le superviseur (`status`, `wake`, `up`, `mcp`, `registry`) relance aussi l'horloge.
- La valeur `0` de `BOISTE_IDLE_MINUTES` désactive l'arrêt.
- L'arrêt coupe toute la pile : `agent-sandbox`, `vmcp`, `guard`, `registry` et `buildkit`. Les volumes sont conservés.
- Le délai d'inactivité ne garde rien allumé.
- Si l'arrêt échoue, un nouvel essai a lieu au tour suivant.
- Le superviseur vit aussi longtemps que l'agent-sandbox. Quand le conteneur n'est plus en marche, le superviseur sort.
- Il n'y a pas de plafond de durée. Une session ouverte garde l'agent-sandbox allumée.

Voir [Cycle de vie](cycle-de-vie.md) et [Régler le délai d'inactivité](../how-to/delai-d-inactivite.md).

## Le renouvellement des certificats

Il y a deux familles de certificats. Elles ne se mélangent pas.

### Le certificat SSH de l'utilisateur

C'est le propriétaire qui le renouvelle, par une tâche `mise`. Le certificat dure 365 jours.

```mermaid
sequenceDiagram
  actor U as Utilisateur
  participant P as la-boiste ssh
  participant T as mise run ssh:certificate:renew
  participant K as ssh-keygen
  participant F as dossier d'état (ssh/, secrets/)
  U->>P: ssh la-boiste
  P->>F: lit boiste-cert.pub
  P-->>U: refus si absent, expiré ou à moins de 30 jours
  U->>T: mise run ssh:certificate:renew
  T->>F: crée la clé la-boiste si elle manque
  T->>K: ssh-keygen -L : date de fin du certificat
  alt valable encore au moins 30 jours
    T-->>U: rien à faire
  else
    T->>K: ssh-keygen -s secrets/ssh-ca -n agent -V +365d
    K->>F: écrit boiste-cert.pub
    T-->>U: certificat signé, valable 365 jours
  end
```

La clé de la CA SSH reste sur l'hôte. L'agent-sandbox ne reçoit que la moitié publique (`/etc/ssh/boiste-ca.pub`). sshd n'accepte que les certificats signés par cette CA.

### Les certificats du lien gRPC

Chaque bout émet son propre certificat à partir de la CA gRPC. Personne ne les renouvelle à la main.

```mermaid
sequenceDiagram
  participant S as superviseur (hôte)
  participant A as la-boiste-agent _ serve (agent-sandbox)
  participant F as /run/boiste-cli
  participant L as la-boiste-agent status, motd
  Note over S,A: CA gRPC : ca.crt partout, ca.key sur l'hôte et pour la-boiste-agent seul
  S->>S: émet un certificat boiste-supervisor (6 h)
  A->>A: émet la-boiste-agent (6 h) et boiste-agent-cli (6 h)
  A->>F: écrit le certificat et la clé du CLI, propriété de agent
  loop toutes les 4 h
    S->>S: émet un nouveau certificat
    A->>A: émet de nouveaux certificats
    A->>F: réécrit le certificat du CLI
  end
  Note over S,A: échec d'une émission : nouvel essai après 1 min,<br/>l'ancien certificat reste valable
  S->>A: Status.Get en TLS 1.3, certificats des deux côtés
  A->>A: n'accepte que boiste-supervisor et boiste-agent-cli
  L->>A: Status.Get avec le certificat du CLI
```

Points à retenir :

- Le serveur refuse tout appelant dont le nom de certificat n'est pas dans sa liste. Une méthode absente de la liste est refusée.
- Le certificat du CLI ne peut rien signer. Il sert à lire l'état.
- Le client vérifie que le serveur s'appelle `la-boiste-agent`.

## Un MCP ajouté : `la-boiste mcp add`

Tout le côté écriture reste sur l'hôte.

```mermaid
sequenceDiagram
  actor U as Utilisateur
  participant C as la-boiste mcp add
  participant H as fichiers de l'hôte
  participant T as docker run (thv vmcp validate)
  participant S as superviseur
  participant D as docker compose
  participant V as vmcp
  participant A as agent-sandbox
  U->>C: la-boiste mcp add nom url
  C->>C: vérifie le nom, l'URL (http ou https, sans identifiants ni paramètre sensible), l'absence du nom
  C->>H: lit mcp.json
  C->>C: génère vmcp.yaml pour toutes les entrées url
  C->>T: valide vmcp.yaml (image du vMCP, sans réseau, lecture seule)
  T-->>C: valide ou refusé (rien n'est écrit)
  C->>H: écrit vmcp.yaml (0600), puis mcp.json (0600)
  C->>S: Refresh(cible vMCP)
  Note over C,S: sans superviseur : rien n'est envoyé,<br/>le prochain la-boiste up recrée le vMCP
  S->>H: relit les noms des backends dans mcp.json
  alt une session est ouverte
    S->>S: marque vmcp, recréation au premier tour sans session
  else
    S->>D: compose up -d --force-recreate vmcp
    D-->>V: démarre, relit vmcp.yaml
  end
  C-->>U: nom relié au vMCP (les sessions MCP en cours sont coupées)
  loop à chaque tour et à chaque status
    S->>A: compose exec : curl http://vmcp:4483/api/backends/health
    A->>V: demande la santé
    V-->>A: santé de chaque backend
    A-->>S: réponse
  end
```

Points à retenir :

- La validation passe avant toute écriture. Un échec n'a donc rien à défaire.
- `mcp add` coupe les sessions MCP en cours. Le client MCP refait son initialisation.
- Le vMCP ne garde aucun état propre. Il reflète la liste de l'hôte.
- La santé est mesurée depuis l'agent-sandbox. C'est le chemin que prend l'agent. L'hôte ne peut pas joindre le vMCP : aucun port n'est publié.
- Le superviseur signale un backend en panne. Il ne le relance jamais.
- Quand le dernier backend est retiré, `vmcp.yaml` garde le backend intégré. Le superviseur recrée le service `vmcp`.

Voir [À propos de vMCP](composants/vmcp.md) et [Exposer ses MCP](../how-to/mcp.md).

## Le registre

### Déclarer un préfixe : `la-boiste registry add`

```mermaid
sequenceDiagram
  actor U as Utilisateur
  participant C as la-boiste registry add
  participant H as dossier de configuration (config.json, zot/)
  participant S as superviseur
  participant D as docker compose
  participant Z as zot (registry)
  U->>C: la-boiste registry add hôte/préfixe [--creds module]
  C->>C: valide la syntaxe, refuse les jokers
  opt --creds static et premier ajout de l'hôte
    U->>C: jeton sur stdin
  end
  C->>H: écrit buildkitd.toml
  C->>H: écrit zot/config.json, credentials.json, htpasswd
  C->>H: écrit config.json (section registries)
  C->>S: Refresh(cible registre)
  alt une session est ouverte
    S->>S: marque registry et buildkit, recréation au premier tour sans session
  else
    S->>D: compose up -d --force-recreate registry buildkit
    D-->>Z: démarre avec la nouvelle configuration
  end
  opt jeton static
    C->>H: écrit creds/hôte (0600), puis credentials.json
  end
```

### Obtenir un jeton : `la-boiste registry refresh`

```mermaid
sequenceDiagram
  actor U as Utilisateur
  participant C as la-boiste registry refresh
  participant M as module (gcloud, gh, fichier static)
  participant H as zot/ (config.json, credentials.json)
  participant Z as zot
  U->>C: la-boiste registry refresh [hôte]
  C->>H: lit config.json (hôtes déclarés avec un module)
  loop pour chaque hôte concerné
    C->>M: demande le jeton de cet hôte
    M-->>C: jeton, ou échec (l'ancien jeton est gardé)
  end
  C->>H: écrit credentials.json (0600), puis touche zot/config.json
  H-->>Z: zot voit la date de config.json et relit les identifiants
```

### Lire une image : l'agent-sandbox, buildkit et zot

```mermaid
flowchart LR
  subgraph HOTE ["Hôte"]
    cfg["préfixes déclarés (config.json)"] -->|"registry add / remove"| zc["zot/config.json généré :<br/>lecture anonyme par préfixe,<br/>règle ** qui refuse le reste"]
    tok["jetons (registry refresh)"] --> cj["zot/credentials.json"]
    cfg -->|"registry add / remove, up"| bt["buildkit/buildkitd.toml généré :<br/>un miroir registry:5000/hôte par hôte à préfixe"]
  end
  zc -->|"monté en lecture seule"| zot["zot"]
  cj -->|"monté en lecture seule, dans ce seul conteneur"| zot
  agent["agent-sandbox"] -->|"registry:5000, lecture"| zot
  bk["buildkit"] -->|"registry:5000, lecture"| zot
  bt -->|"monté en lecture seule"| bk
  bk -->|"hôte sans préfixe : tire directement, sans identifiants"| pub["hôte d'origine"]
  zot -->|"https, jeton de l'hôte"| ext["registres externes"]
```

Les préfixes déclarés servent à deux choses à la fois :

- la liste de ce que zot va chercher en amont (la synchronisation `onDemand`) ;
- la liste de ce qu'un lecteur anonyme a le droit de demander.

Une seule déclaration alimente les deux, et un troisième usage : `la-boiste` en tire `buildkitd.toml`. On ne peut pas avoir un préfixe tiré mais non protégé. Un préfixe non déclaré répond 401.

BuildKit lit un fichier `buildkitd.toml` que `la-boiste` génère à partir de `config.json` :

- un hôte qui a au moins un préfixe devient un miroir `registry:5000/<hôte>` : son image passe par zot ;
- un hôte sans préfixe n'a pas de miroir : BuildKit tire son image directement, sans identifiants.

Zot active l'authentification, avec un fichier `htpasswd` vide. Personne n'a d'identifiant pour écrire. Sans cette authentification, une liste de règles vide ne contrôlerait aucun accès, et n'importe qui pourrait pousser. Voir [À propos de registry](composants/registry.md).

## La construction d'une image

```mermaid
sequenceDiagram
  participant S as agent-sandbox (docker buildx)
  participant B as buildkit (tcp://buildkit:1234)
  participant R as registry (zot, registry:5000)
  participant E as registre externe
  participant I as internet (images publiques)
  S->>B: docker buildx build, builder la-boiste (driver remote) : envoie le contexte
  alt FROM registry:5000/hôte/chemin:tag
    B->>R: tire l'image (HTTP, configuré dans buildkitd.toml, généré par la-boiste)
    alt préfixe déclaré
      R->>E: https, jeton de l'hôte (synchronisation onDemand)
      E-->>R: image, mise en cache (volume registry-data)
      R-->>B: image
    else préfixe non déclaré
      R-->>B: 401
    end
  else FROM image publique
    B->>I: tire l'image directement
    I-->>B: image
  end
  B->>B: exécute les étapes (cache : volume buildkit-cache)
  B-->>S: résultat : cache local ou archive OCI
  Note over S,E: rien n'est poussé : ni jeton côté buildkit, ni droit d'écriture côté zot
```

Points à retenir :

- L'agent-sandbox n'a que le client `docker` et `buildx`. Le builder `la-boiste` (driver remote) est créé par l'entrypoint au démarrage.
- Le moteur est séparé. L'agent-sandbox n'a pas le socket Docker de l'hôte : il lance ses conteneurs dans [le démon Docker](composants/docker.md), qui n'a aucun montage de l'hôte.
- `registry:5000` n'est pas `localhost`. `buildkitd.toml` lui dit que ce registre parle HTTP. `la-boiste` génère ce fichier à partir de `config.json` : un miroir `registry:5000/<hôte>` par hôte qui a un préfixe.
- `buildkit` n'est pas dans le réseau de `guard`. Les règles de `guard` ne s'appliquent pas aux étapes de construction, qui peuvent joindre internet.
- `buildkit` tourne avec `seccomp` et `apparmor` en `unconfined`, pour créer ses espaces d'utilisateurs (rootless).

## Le relais de ports

Le superviseur relaie les ports d'écoute de l'agent-sandbox vers l'hôte. Un port relayé ne garde pas l'agent-sandbox allumée : seule une session SSH ouverte compte.

```mermaid
sequenceDiagram
  participant S as superviseur
  participant A as agent-sandbox
  participant M as maître ssh (forward.sock)
  participant X as sshd (agent-sandbox)
  loop toutes les 5 s
    S->>A: compose exec : cat /proc/net/tcp
    S->>A: compose exec en tant que agent : quels processus tiennent ces sockets
    A-->>S: ports en écoute sur 127.0.0.1 tenus par l'agent
    opt aucun maître ssh vivant
      S->>M: ssh -f -N -M vers la-boiste-direct (ControlPersist=yes)
      M->>X: une session sshd
    end
    S->>S: le port est-il libre sur 127.0.0.1 de l'hôte ?
    S->>M: ssh -O forward -L 127.0.0.1:port:127.0.0.1:port (nouveaux ports)
    S->>M: ssh -O cancel pour les ports disparus
  end
```

Points à retenir :

- Seules les écoutes sur `127.0.0.1` sont relayées. Le port 22 ne l'est jamais.
- Seules les écoutes tenues par un processus de l'utilisateur `agent` sont relayées.
- Les processus dont l'exécutable correspond à `BOISTE_RELAY_IGNORE_EXE` sont ignorés. C'est utile pour le runtime d'un client (voir `overlays/`).
- Un port déjà pris sur l'hôte est refusé. Le refus est journalisé une fois. Le port est réessayé à chaque tour.
- Le maître ssh n'est pas une session du superviseur. Il ne garde pas l'agent-sandbox allumée. Un port relayé n'en est pas non plus une.

Voir [Relayer un port](../how-to/relais-de-ports.md).

## La santé de `la-boiste-agent`

À chaque tour, le superviseur appelle `Status.Get` sur `127.0.0.1:4484` (publié par `guard`).

- Un échec est compté.
- Après 10 échecs de suite, `la-boiste-agent` est KO.
- Le superviseur redémarre alors l'agent-sandbox, seulement si aucune session n'est ouverte. Sinon, il journalise et attend.

`la-boiste-agent` rapporte aussi ce que l'agent-sandbox voit de lui-même : vMCP et outils, registre, BuildKit, connexion de Claude. `la-boiste status` les affiche à la suite des contrôles du superviseur.

## Qui détient quoi

| Composant       | Identifiants                                                                                                                                                                    | Accès Docker                         | Accès réseau                                                                      | Données                           |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------ | --------------------------------------------------------------------------------- | --------------------------------- |
| agent-sandbox   | aucun jeton ; l'agent SSH de l'hôte, transmis pendant une session ; la moitié publique de la CA SSH ; une copie de la clé de la CA gRPC, pour l'utilisateur `la-boiste-agent` seul | non                                  | internet et réseau local, pas l'adresse `host.docker.internal`                    | volumes de travail                |
| guard           | aucun                                                                                                                                                                           | non                                  | publie `127.0.0.1:2222` et `127.0.0.1:4484`, possède le réseau de l'agent-sandbox | aucune                            |
| vmcp            | aucun (les MCP gardent les leurs)                                                                                                                                               | non                                  | joint les MCP de l'hôte                                                           | configuration en lecture seule    |
| registry (zot)  | jetons de lecture, montés ici seulement                                                                                                                                         | non                                  | sort vers les registres externes                                                  | cache d'images                    |
| buildkit        | aucun                                                                                                                                                                           | non (moteur propre, rootless)        | internet, et `registry:5000`                                                      | cache de construction             |
| superviseur     | un certificat mTLS émis depuis la CA gRPC                                                                                                                                       | oui, avec les droits du propriétaire | ssh vers l'agent-sandbox, gRPC vers `la-boiste-agent`                                | socket, verrou, journal, `share/` |
| `la-boiste` (hôte) | tous (configuration, jetons, clés, CA SSH)                                                                                                                                      | oui                                  | tout                                                                              | configuration et fichiers générés |

La frontière de confiance passe entre les deux dernières lignes et les autres. Ce qui allume, éteint, lit un jeton ou écrit la configuration vit sur l'hôte. L'agent-sandbox, `buildkit` et `vmcp` ont chacun un canal étroit. Aucun ne cumule un accès à Docker et un identifiant.

## Pour aller plus loin

- [Vue d'ensemble](fonctionnement.md) : les composants et qui possède quoi
- [Cycle de vie](cycle-de-vie.md) : les états de l'agent-sandbox
- [À propos de l'agent-sandbox](lieux/agent-sandbox.md)
- Composants : [guard](composants/guard.md), [vMCP](composants/vmcp.md), [registry](composants/registry.md), [buildkit](composants/buildkit.md), [superviseur](composants/superviseur.md)
- Guides : [relier un MCP](../how-to/mcp.md), [gérer les registres](../how-to/registry.md), [relayer un port](../how-to/relais-de-ports.md), [diagnostiquer](../how-to/diagnostiquer.md)
- Référence : [compose](../reference/compose.md), [fichiers d'état](../reference/fichiers-d-etat.md), [statut](../reference/statut.md)
