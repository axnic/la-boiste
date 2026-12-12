# À propos de l'agent-sandbox

L'agent-sandbox est le conteneur où les agents de code travaillent. Il n'a aucun identifiant. Tout ce qu'il atteint passe par un composant que le propriétaire a configuré sur l'hôte.

## L'idée

Un agent de code est utile s'il agit : lire du code, construire, pousser, appeler des outils. Il est risqué pour la même raison.

boiste ne surveille pas l'agent. boiste réduit ce qu'il possède.

L'agent-sandbox n'a ni `gcloud`, ni jeton GitLab, ni socket Docker de l'hôte, ni clé privée.

Chaque pouvoir est un composant séparé que le propriétaire relie : un MCP relié au vMCP, un préfixe de registre autorisé. Ce que l'agent peut faire hors de lui, c'est ce que le propriétaire a relié.

## Ce qu'il contient

- Un serveur SSH (sshd) : la seule porte d'entrée.
- Claude Code et des outils de développement, installés avec `mise` aux versions épinglées dans le `Dockerfile` : `claude`, `node`, `fzf`, `kubectl`, `gitleaks`, `rtk`, `crane`, `helm`.
- `git`, `curl`, `jq`, `zsh`.
- Le client `docker` et `buildx`. `docker` parle au [démon Docker](../composants/docker.md) de l'agent, jamais à celui de l'hôte. Les images sont construites par [buildkit](../composants/buildkit.md).
- Le binaire `boiste-agent` ([CLI de l'agent-sandbox](cli-agent-sandbox.md)). Son serveur gRPC (`boiste-agent _ serve`) tourne à côté de sshd, sous l'utilisateur système `boiste-agent`.
- Le profil Claude géré, dans `/etc/claude-code` : un seul serveur MCP (le vMCP) et un `CLAUDE.md`.
- Le dépôt de dotfiles du propriétaire, s'il en a enregistré un.

Les volumes et leur rôle sont dans la [référence de compose](../../reference/compose.md).

## Les utilisateurs

| Utilisateur        | Rôle                                                                                                                                    |
| ------------------ | --------------------------------------------------------------------------------------------------------------------------------------- |
| `root`             | l'entrypoint et sshd                                                                                                                    |
| `agent` (uid 1000) | l'utilisateur de connexion. Son shell est zsh. Il possède `~/work` et `~/.claude`                                                       |
| `boiste-agent`     | utilisateur système, sans shell. Il fait tourner `boiste-agent _ serve`. Sa seule capacité est `CHOWN` : il donne au CLI son certificat |

## Les droits du conteneur

| Réglage        | Valeur                                                                                                                               |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `cap_drop`     | `ALL`                                                                                                                                |
| `cap_add`      | `CHOWN`, `DAC_OVERRIDE`, `SETUID`, `SETGID`, `SYS_CHROOT`, `KILL`, `AUDIT_WRITE`, `FOWNER` : ce dont sshd et l'entrypoint ont besoin |
| `security_opt` | `no-new-privileges:true`                                                                                                             |
| réseau         | celui de `guard` (`network_mode: service:guard`)                                                                                     |
| ports publiés  | aucun (c'est `guard` qui publie)                                                                                                     |
| `NET_ADMIN`    | absent : il ne peut pas retirer la règle de `guard`                                                                                  |

## Comment on y entre

L'accès SSH se fait par certificat seulement, sur le loopback de l'hôte.

- sshd n'a pas de `authorized_keys` (`AuthorizedKeysFile none`).
- sshd ne fait confiance qu'à la CA SSH de l'hôte (`TrustedUserCAKeys /etc/ssh/boiste-ca.pub`).
- Seul l'utilisateur `agent` peut se connecter (`AllowUsers agent`). Root est refusé. Les mots de passe sont refusés.
- L'agent-sandbox ne reçoit que la moitié publique de la CA, en lecture seule.
- Le certificat dure 365 jours. `boiste ssh` le vérifie. `mise run ssh:certificate:renew` le renouvelle.
- Le transfert d'agent (`AllowAgentForwarding`) et le transfert de ports TCP (`AllowTcpForwarding`) sont permis. Le relais de ports en a besoin.

Le port est publié par [guard](../composants/guard.md), pas par l'agent-sandbox.

## Les commits signés et `git push`

Les commits signés et `git push` passent par l'agent SSH de l'hôte, transmis dans la connexion. L'agent-sandbox ne stocke aucune clé privée.

Tant qu'une session est ouverte, tout processus de l'agent-sandbox peut demander une signature à cet agent. La protection est la confirmation de chaque signature par l'agent SSH de l'hôte. Gardez-la active sur vos clés.

Le bloc ssh ne nomme pas d'agent. ssh utilise celui de `$SSH_AUTH_SOCK` et le transmet (`ForwardAgent yes`). Une clé doit donc être chargée dans l'agent SSH de l'hôte (`ssh-add -L`).

Un lien fixe, `~/.ssh/agent.sock`, pointe vers l'agent de la session ouverte (le fichier `/etc/ssh/sshrc` le maintient). Les processus qui vivent plus longtemps qu'une session s'en servent. Ce lien ne contient aucune clé. Il est mort quand la connexion qui l'a créé se ferme, jusqu'à la connexion suivante.

L'identité git vient du fichier `.env` du dépôt, écrit par `mise run git:identity` :

| Variable                          | Effet dans l'agent-sandbox                                                                                                                             |
| --------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `GIT_USER_NAME`, `GIT_USER_EMAIL` | auteur des commits                                                                                                                                     |
| `GIT_SIGNING_KEY`                 | clé publique qui signe les commits. Sans elle, les commits ne sont pas signés                                                                          |
| `GIT_PUSH_KEY`                    | clé publique du push. Si elle est vide ou égale à la clé de signature, ssh prend les clés de l'agent transmis. Sinon, `git push` n'offre que cette clé |

Ce sont des clés publiques. Le fichier de git est réécrit à chaque démarrage (`~/.config/git/config`).

## Le démarrage

Au démarrage, l'entrypoint (root) fait, dans l'ordre :

1. donne `~/work`, `~/.claude` et les dossiers de `BOISTE_CLIENT_DIRS` à l'utilisateur `agent` ;
2. garde la clé d'hôte sshd sur le volume `ssh-hostkeys` et prépare l'environnement des sessions ssh ;
3. remet le `machine-id` gardé sur ce volume ;
4. écrit la configuration git ;
5. crée le builder `buildx` `boiste` ;
6. copie la clé de la CA gRPC pour `boiste-agent` ;
7. lance `boiste-agent _ serve` en arrière-plan ;
8. lance sshd au premier plan.

Une étape de préparation qui échoue n'arrête pas le démarrage.

Le contrôle de santé du conteneur vérifie que sshd écoute et qu'une route par défaut existe.

## Le shell et les dotfiles

Le shell de connexion est zsh. L'image fournit une configuration minimale : `/etc/zsh/zshenv`, `/etc/zsh/zshrc` (PATH, `mise`, historique, invite) et un `~/.zshrc` sans réglage. Le `zshrc` affiche la bannière `boiste-agent motd` à chaque session interactive.

Un dépôt de dotfiles est importé **à la construction de l'image**, pas au démarrage. La variable `DOTFILES_REPO` du fichier `.env` le désigne. Le dépôt est cloné par `mise bootstrap --only dotfiles,tools` : ses fichiers sont déployés et ses outils installés. Un dépôt privé en ssh est cloné par l'agent SSH de l'hôte, transmis à la construction. Voir [Appliquer des dotfiles](../../how-to/dotfiles.md).

## Ce qu'il ne fait pas, et pourquoi

- Il ne détient aucun identifiant. C'est sa propriété centrale.
- Il ne peut pas retirer la règle de [guard](../composants/guard.md).
- Il ne filtre pas sa sortie : internet et le réseau local restent ouverts. Seule l'adresse de `host.docker.internal` est fermée.
- Il ne pousse aucune image : pas d'identifiant de registre, et [registry](../composants/registry.md) refuse les écritures.
- Il ne s'éteint pas lui-même. C'est le [superviseur](../composants/superviseur.md).
- Aucune commande de pilotage n'existe dans son image.

## Ce qu'il peut atteindre

```mermaid
flowchart LR
  sandbox["agent-sandbox"]
  vmcp["vmcp:4483 (sans authentification)"]
  registry["registry:5000 (lecture)"]
  buildkit["buildkit:1234"]
  net["internet et réseau local"]
  hostlo["host.docker.internal (loopback de l'hôte)"]
  sshagent["agent SSH de l'hôte (pendant une session)"]
  sandbox --> vmcp
  sandbox --> registry
  sandbox --> buildkit
  sandbox --> net
  sandbox -.->|"signature, push"| sshagent
  sandbox -.->|"refusé par guard"| hostlo
```

- Il joint le vMCP, sans authentification. Il joint les MCP reliés par ce seul chemin.
- Il lit les préfixes de registre déclarés par `registry:5000`, sans jeton.
- Il construit par `buildkit:1234`.
- Il joint internet et le réseau local.
- Il ne joint pas `host.docker.internal` : la règle de `guard` le refuse.
- Un service de l'hôte lié à `0.0.0.0` reste joignable par l'IP de l'hôte sur le réseau local.

## Ce qui s'arrête à l'inactivité

Toute la pile s'arrête : `agent-sandbox`, `vmcp`, `guard`, `registry` et `buildkit`. Voir [À propos du superviseur](../composants/superviseur.md).

## Portabilité

Le code vise macOS et Linux. `guard` résout `host.docker.internal` au démarrage. L'image de `registry` est multi-architecture. L'agent SSH est celui de `$SSH_AUTH_SOCK`. Rien de cela n'est vérifié sur un Linux réel.

## Pour aller plus loin

- [À propos de guard](../composants/guard.md), [vMCP](../composants/vmcp.md), [registry](../composants/registry.md), [buildkit](../composants/buildkit.md), [du superviseur](../composants/superviseur.md)
- [À propos des deux CLI](cli.md)
- [Vue d'ensemble](../fonctionnement.md) et [Interactions entre composants](../interactions.md)
- Référence : [compose](../../reference/compose.md), [fichiers d'état](../../reference/fichiers-d-etat.md)
- Guide : [Exposer ses MCP à l'agent-sandbox](../../how-to/mcp.md)
- Tutoriel : [Premier démarrage](../../tutorial/premier-demarrage.md)
