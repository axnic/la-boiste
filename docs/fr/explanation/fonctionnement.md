# Vue d'ensemble de la-boiste

Cette page donne la vue d'ensemble : quels sont les composants, qui possède quoi, comment une commande atteint l'agent-sandbox, et ce qui reste quand tout s'arrête.

## Le principe : l'agent ne détient rien, l'hôte décide

Un agent de code est utile parce qu'il agit. Il est risqué pour la même raison.

la-boiste ne surveille pas ce que l'agent fait. la-boiste réduit ce que l'agent possède.

L'agent-sandbox n'a donc :

- ni socket Docker de l'hôte ;
- ni jeton de registre ;
- ni clé privée ;
- ni configuration `gcloud`.

Chaque pouvoir est un composant séparé. Le propriétaire le relie lui-même, depuis l'hôte :

- un serveur MCP, relié au vMCP ;
- un préfixe de registre, déclaré dans zot ;
- un certificat SSH, signé par l'hôte.

Ce que l'agent peut faire hors de la pile, c'est ce que le propriétaire a relié. Rien d'autre.

Une limite est connue. La pile ne filtre pas sa sortie réseau. Internet et le réseau local restent joignables. Seule l'adresse de `host.docker.internal` (le loopback de l'hôte) est fermée. Voir [À propos de guard](composants/guard.md).

## Deux lieux, deux binaires

Le système a deux lieux.

- L'**hôte** est la machine du propriétaire (macOS ou Linux). Il porte le binaire `la-boiste`, le superviseur, Docker, les MCP du propriétaire, ses jetons et son agent SSH.
- La **pile** est l'ensemble des conteneurs du projet compose `la-boiste`. Elle contient `guard`, `agent-sandbox`, `vmcp`, `registry`, `buildkit`, `docker` et `docker-guard`.

Le mot « agent-sandbox » désigne le conteneur où l'agent travaille. Le mot « pile » désigne tous les conteneurs.

Chaque lieu a son binaire :

| Binaire                             | Lieu          | Rôle                                          |
| ----------------------------------- | ------------- | --------------------------------------------- |
| `la-boiste` (`cmd/la-boiste`)             | hôte          | pilote Docker, la configuration et les jetons |
| `la-boiste-agent` (`cmd/la-boiste-agent`) | agent-sandbox | observe : état, bannière, serveur gRPC        |

L'image de l'agent-sandbox ne contient que `la-boiste-agent`. Une commande de pilotage n'y existe pas. Voir [À propos des deux CLI](lieux/cli.md).

## Les composants

```mermaid
flowchart LR
  subgraph HOTE ["Hôte"]
    cli["la-boiste (CLI)"]
    sup["superviseur<br/>(processus détaché)"]
    docker["Docker / docker compose"]
    mcpHote["MCP du propriétaire<br/>(127.0.0.1)"]
    sshAgent["agent SSH"]
  end
  subgraph PILE ["Pile compose la-boiste"]
    guard["guard"]
    sandbox["agent-sandbox"]
    vmcp["vmcp"]
    registry["registry (zot)"]
    buildkit["buildkit"]
  end
  cli -->|"gRPC, socket Unix"| sup
  cli --> docker
  sup --> docker
  docker --> PILE
  guard ---|"partage son réseau"| sandbox
  sandbox -->|"http://vmcp:4483/mcp"| vmcp
  vmcp -->|"host.docker.internal"| mcpHote
  sandbox -->|"registry:5000"| registry
  sandbox -->|"tcp://buildkit:1234"| buildkit
  buildkit -->|"registry:5000"| registry
  sshAgent -.->|"transmis par ssh"| sandbox
```

| Composant       | Où        | Rôle en une ligne                                                                        |
| --------------- | --------- | ---------------------------------------------------------------------------------------- |
| `la-boiste`        | hôte      | la seule CLI qui agit                                                                    |
| superviseur     | hôte      | démarre la pile à la demande, l'arrête à l'inactivité, rapporte l'état, relaie les ports |
| `guard`         | conteneur | possède le réseau de l'agent-sandbox, refuse le loopback de l'hôte, publie les ports     |
| `agent-sandbox` | conteneur | sshd, Claude Code, les outils, `la-boiste-agent`                                            |
| `vmcp`          | conteneur | un seul point d'accès MCP                                                                |
| `registry`      | conteneur | zot : lecture des registres externes, sans jeton côté agent                              |
| `buildkit`      | conteneur | construit les images, sans socket Docker                                                 |

Le superviseur n'est pas un conteneur. C'est un processus de l'hôte, lancé par `la-boiste ssh`, `la-boiste wake` ou `la-boiste up`. Voir [À propos du superviseur](composants/superviseur.md).

la-boiste ne lance pas les MCP du propriétaire. la-boiste relie leur URL au vMCP et affiche leur état.

## Qui possède quoi

Le schéma montre, pour chaque composant, ses volumes, ses fichiers et ses utilisateurs.

```mermaid
erDiagram
  HOTE ||--|| SUPERVISEUR : "lance, détaché"
  HOTE ||--|| DOSSIER_ETAT : "possède"
  HOTE ||--|| DOSSIER_CONFIG : "possède"
  SUPERVISEUR ||--|| SOCKET_SUPERVISEUR : "écoute sur"
  DOSSIER_ETAT ||--|| SOCKET_SUPERVISEUR : "contient"
  DOSSIER_ETAT ||--|| CA_GRPC : "contient (run/pki)"
  DOSSIER_ETAT ||--|| CA_SSH : "contient (secrets, ssh)"
  DOSSIER_ETAT ||--|| DOSSIER_SHARE : "contient (share)"
  DOSSIER_ETAT ||--|| DOSSIER_VMCP : "contient (vmcp)"
  DOSSIER_CONFIG ||--|| MCP_JSON : "contient"
  DOSSIER_CONFIG ||--|| CONFIG_JSON : "contient"
  DOSSIER_CONFIG ||--|| DOSSIER_ZOT : "contient (zot)"
  DOSSIER_CONFIG ||--|| DOSSIER_BUILDKIT : "contient (buildkit)"
  DOSSIER_CONFIG ||--|| DOSSIER_CREDS : "contient (creds)"
  GUARD ||--|| AGENT_SANDBOX : "partage son réseau avec"
  GUARD ||--o{ PORT_PUBLIE : "publie"
  AGENT_SANDBOX ||--o{ VOLUME : "monte"
  AGENT_SANDBOX ||--o{ UTILISATEUR : "fait tourner"
  AGENT_SANDBOX }o--|| CA_GRPC : "monte ca.crt, et ca.key pour root seul"
  AGENT_SANDBOX }o--|| DOSSIER_SHARE : "monte en lecture seule"
  AGENT_SANDBOX }o--|| CA_SSH : "monte ca.pub en lecture seule"
  VMCP }o--|| DOSSIER_VMCP : "monte en lecture seule"
  REGISTRY }o--|| DOSSIER_ZOT : "monte en lecture seule, seul"
  REGISTRY ||--|| VOLUME : "registry-data"
  BUILDKIT }o--|| DOSSIER_BUILDKIT : "monte en lecture seule"
  BUILDKIT ||--|| VOLUME : "buildkit-cache"

  PORT_PUBLIE {
    string ssh "127.0.0.1:2222 vers 22"
    string agent "127.0.0.1:4484 vers 4484"
  }
  UTILISATEUR {
    string root "entrypoint et sshd"
    string agent "uid 1000, shell zsh, connexion"
    string boiste_agent "système, sans shell, serveur gRPC"
  }
  VOLUME {
    string agent_work "dépôts de l'agent"
    string claude_home "connexion et réglages de Claude"
    string ssh_hostkeys "clé d'hôte sshd, machine-id"
  }
  CA_SSH {
    string ssh_ca "clé privée, hôte seul, 0600"
    string ca_pub "moitié publique, montée dans l'agent-sandbox"
  }
  CA_GRPC {
    string ca_crt "certificat, monté"
    string ca_key "clé, 0600, jamais lisible par agent"
  }
```

Le schéma se lit ainsi :

- La clé de la CA SSH ne quitte pas l'hôte. Aucun conteneur ne la monte.
- La clé de la CA gRPC est montée seule, dans un dossier que seul root ouvre. L'entrypoint en fait une copie pour l'utilisateur `la-boiste-agent`. L'utilisateur `agent` ne la lit jamais.
- Seul le conteneur `registry` monte le dossier de zot, où se trouvent les jetons.
- Les jetons `static` (`creds/`) ne sont montés nulle part.
- Le dossier `share/` ne contient aucun jeton. Il contient l'état écrit par le superviseur.

Les chemins, les modes et les formats exacts sont dans la [référence des fichiers d'état](../reference/fichiers-d-etat.md) et la [référence de compose](../reference/compose.md).

## Comment une commande atteint l'agent-sandbox

Une commande de `la-boiste` ne lance jamais de shell dans l'agent-sandbox. Elle passe par le superviseur, ou par ssh. Le superviseur lit seulement l'état du conteneur avec quelques commandes `docker compose exec` (écoutes réseau, santé du vMCP).

```mermaid
flowchart TD
  subgraph HOTE ["Hôte"]
    cmd["la-boiste up, down, status, mcp, registry, wake"]
    sshc["ssh la-boiste"]
    proxy["la-boiste ssh (ProxyCommand)"]
    sup["superviseur"]
    comp["docker compose"]
  end
  subgraph PILE ["Pile compose"]
    guard["guard (127.0.0.1:2222)"]
    sshd["sshd (agent-sandbox)"]
    agentSrv["la-boiste-agent _ serve<br/>(agent-sandbox, port 4484)"]
  end
  cmd -->|"gRPC, socket Unix, 0600"| sup
  sshc --> proxy
  proxy -->|"ouvre une session"| sup
  proxy -->|"relaie les octets"| guard
  guard --> sshd
  sup -->|"up, stop, ps, exec"| comp
  comp --> PILE
  sup -->|"gRPC mTLS, 127.0.0.1:4484"| guard
  guard --> agentSrv
```

Trois chemins existent :

| Chemin                                       | Usage                                                                                                                  |
| -------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| socket Unix du superviseur (gRPC, mode 0600) | `up`, `down`, `status`, `wake`, `mcp`, `registry`, `ssh`                                                               |
| `docker compose`                             | le superviseur démarre, arrête et interroge les conteneurs ; `down` sans superviseur arrête les conteneurs directement |
| gRPC en mTLS sur `127.0.0.1:4484`            | le superviseur interroge `la-boiste-agent`                                                                                |

Le détail de chaque flux est dans [Interactions entre composants](interactions.md).

## Comment les ports et le registre circulent

```mermaid
flowchart LR
  subgraph HOTE ["Hôte"]
    navigateur["navigateur, outils<br/>127.0.0.1:PORT"]
    sup["superviseur<br/>(maître ssh, forward.sock)"]
    cfg["config.json, zot/"]
  end
  subgraph PILE ["Pile"]
    dev["serveur de dev de l'agent<br/>127.0.0.1:PORT"]
    sandbox["agent-sandbox"]
    zot["registry (zot)"]
    bk["buildkit"]
  end
  ext["registres externes"]
  navigateur --> sup
  sup -->|"ssh -L vers la-boiste-direct"| dev
  cfg -->|"monté en lecture seule"| zot
  sandbox -->|"registry:5000, lecture"| zot
  bk -->|"registry:5000, lecture"| zot
  zot -->|"https, jeton de l'hôte"| ext
```

- **Ports.** Un serveur qui écoute sur `127.0.0.1` dans l'agent-sandbox est relayé sur le même port de `127.0.0.1` de l'hôte. Voir [Relayer un port](../how-to/relais-de-ports.md).
- **Registre.** L'agent-sandbox et `buildkit` lisent par `registry:5000`. Seul zot parle aux registres externes, avec le jeton de l'hôte. Voir [À propos de registry](composants/registry.md).

## Le réseau partagé

`guard` possède l'espace réseau de l'agent-sandbox. Dans `compose.yaml`, l'agent-sandbox est déclaré avec `network_mode: service:guard`. Il n'a aucun port publié et pas de capacité `NET_ADMIN`.

Deux conséquences :

- La règle de refus est posée par `guard` avant le démarrage de l'agent-sandbox. L'agent-sandbox ne peut pas la retirer.
- Les ports SSH et gRPC sont publiés par `guard`. On entre donc par `guard`.

`vmcp`, `registry` et `buildkit` sont hors de cet espace. Ils doivent joindre ce que l'agent-sandbox ne doit pas joindre : les MCP de l'hôte et les registres externes.

## Ce qui reste quand tout s'arrête

Le travail de l'agent est dans des volumes Docker, pas sur l'hôte. Le dépôt de l'hôte n'est pas monté dans l'agent-sandbox.

| Ce qui reste                           | Où                                            |
| -------------------------------------- | --------------------------------------------- |
| Dépôts de l'agent                      | volume `agent-work`                           |
| Connexion et réglages de Claude        | volume `claude-home`                          |
| Clé d'hôte sshd et `machine-id`        | volume `ssh-hostkeys`                         |
| Cache du registre                      | volume `registry-data`                        |
| Cache de build                         | volume `buildkit-cache`                       |
| Volumes d'un client                    | `compose.override.yaml` (voir `overlays/`)    |
| CA SSH, clé et certificat de connexion | dossier d'état de l'hôte (`secrets/`, `ssh/`) |
| CA gRPC                                | dossier d'état de l'hôte (`run/pki/`)         |
| Configuration, jetons                  | dossier de configuration de l'hôte            |
| Config git de l'agent                  | volume `git-config`                           |
| Dépôt de dotfiles                      | fichier `.env` du dépôt                       |

Ce qui ne reste pas :

- les processus (un shell, un serveur de dev, un agent en cours) ;
- les sessions SSH et les relais de ports ;
- tout ce qui est écrit dans le conteneur hors des volumes, quand le conteneur est recréé.

L'image est reconstruite par `la-boiste up`. Les dotfiles et le profil Claude géré font partie de l'image.

Détail par transition : [Cycle de vie de l'agent-sandbox](cycle-de-vie.md).

## Pour aller plus loin

- [Interactions entre composants](interactions.md) : qui parle à qui, avec les diagrammes de séquence
- [Cycle de vie de l'agent-sandbox](cycle-de-vie.md) : états, arrêt à l'inactivité, renouvellement des certificats
- Lieux : [l'agent-sandbox](lieux/agent-sandbox.md), [les deux CLI](lieux/cli.md), [la CLI utilisateur](lieux/cli-utilisateur.md), [la CLI de l'agent-sandbox](lieux/cli-agent-sandbox.md)
- Composants : [guard](composants/guard.md), [vMCP](composants/vmcp.md), [registry](composants/registry.md), [buildkit](composants/buildkit.md), [superviseur](composants/superviseur.md)
- Référence : [compose](../reference/compose.md), [fichiers d'état](../reference/fichiers-d-etat.md)
- Tutoriel : [Premier démarrage](../tutorial/premier-demarrage.md)
