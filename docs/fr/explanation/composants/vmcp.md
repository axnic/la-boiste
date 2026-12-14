# À propos de vMCP

`vmcp` (service compose `vmcp`) est l'unique point d'accès MCP de l'agent-sandbox : une seule URL, qui regroupe les MCP que le propriétaire a reliés.

## Pourquoi un point d'accès unique

Les MCP du propriétaire tournent sur l'hôte. Ils détiennent ses identifiants (Kubernetes, GitLab, et d'autres).

Les donner à l'agent-sandbox, ce serait lui donner ces identifiants.

Le vMCP est la frontière. L'agent-sandbox ne voit qu'une URL : `http://vmcp:4483/mcp`. Ce que chaque MCP détient reste dans le MCP, sur l'hôte.

Le vMCP est le serveur `thv vmcp` de ToolHive, en version v0.68.0 (image `images/vmcp`). Il n'a aucun port publié. Il est joignable sur le réseau compose seulement.

L'agent de code n'a pas d'autre configuration MCP. Le fichier géré `/etc/claude-code/managed-mcp.json` déclare un seul serveur, `la-boiste`, qui pointe vers cette URL. Il est en lecture seule pour l'agent.

## Comment il fonctionne

Le vMCP regroupe les backends reliés derrière une seule adresse. Il préfixe chaque outil par le nom de son backend (`<nom>_<outil>`).

Sa configuration `vmcp.yaml` est générée sur l'hôte. `mcp add` et `mcp remove` la produisent à partir des entrées `url` de `mcp.json`. Le dossier `<état>/vmcp` est monté en lecture seule sur `/etc/boiste`.

Seules les entrées `url` sont reliées. Une entrée stdio n'est pas un service réseau : il faut d'abord l'exposer en HTTP. Voir [Exposer ses MCP](../../how-to/mcp.md).

Le vMCP joint chaque backend par `host.docker.internal`. Il n'est pas dans l'espace réseau de [guard](guard.md). Il atteint donc ce que `guard` refuse à l'agent-sandbox. C'est pour cela qu'il est le seul chemin.

Le vMCP expose un contrôle de santé de ses backends : `/api/backends/health`. Le [superviseur](superviseur.md) le lit (donc `la-boiste status`). `la-boiste-agent` sonde aussi le vMCP (donc `la-boiste-agent status`).

### Une recréation à chaque changement

`mcp add` et `mcp remove` régénèrent `vmcp.yaml`. Le superviseur recrée alors le service `vmcp`.

La recréation attend qu'aucune session SSH ne soit ouverte. Quand elle a lieu, elle coupe les connexions MCP encore ouvertes, par exemple celles d'un agent lancé sans session SSH. Le client MCP refait son initialisation.

- Sans session ssh ouverte, la recréation est immédiate.
- Avec une session ouverte, elle a lieu au premier tour sans session (un tour dure 15 secondes).
- Sans superviseur, rien n'est envoyé. Le prochain `la-boiste up` recrée le vMCP.

Un backend tout juste relié peut apparaître KO le temps que le vMCP démarre. Le tour suivant le corrige.

### Pas de backend, pas de vMCP

Le service `vmcp` ne démarre que si `vmcp.yaml` existe. Ce fichier n'existe que s'il y a au moins un backend.

Quand le dernier backend est retiré, `vmcp.yaml` garde le backend intégré (`builtin`, le service `mcp-boiste`) : le vMCP reste debout, et Claude se connecte sans `mcp add`.

Sans superviseur, le conteneur `vmcp` en marche n'est pas arrêté. Il l'est à l'arrêt suivant (`la-boiste down`, ou inactivité).

Tant qu'il n'y a aucun backend, le contrôle `vMCP` de `la-boiste status` est sauté (`aucun MCP relié`), pas KO. La sonde de `la-boiste-agent status` affiche `✗ injoignable sur vmcp:4483`.

## Ce qu'il ne fait pas, et pourquoi

- **Il n'authentifie pas ses appelants.** `vmcp.yaml` déclare `incomingAuth: anonymous`. Tout processus de l'agent-sandbox peut appeler les MCP reliés. Tout ce qui est sur le réseau compose le peut aussi. La borne est la liste des backends reliés. C'est un risque connu et voulu.
- Il ne filtre ni les outils ni les droits. Le propriétaire choisit ses MCP et leurs droits (par exemple un MCP Kubernetes en lecture seule). la-boiste ne gère pas de droits.
- Il n'a ni journal d'audit, ni socket Docker, ni port publié.
- Il ne lance pas les MCP. Ils tournent sur l'hôte, lancés par le propriétaire. Un backend en panne est signalé, jamais relancé.
- L'identité derrière un MCP (sessions, jetons) est celle du propriétaire.

Une règle à connaître : un MCP relié doit écouter sur `127.0.0.1` côté hôte. Un MCP lié à `0.0.0.0` est joignable directement par l'agent-sandbox, par l'IP de l'hôte sur le réseau local, sans passer par `vmcp`.

## Les droits du conteneur

| Réglage                | Valeur                                                 |
| ---------------------- | ------------------------------------------------------ |
| `cap_drop`             | `ALL`                                                  |
| `security_opt`         | `no-new-privileges:true`                               |
| utilisateur de l'image | `agent`, uid 1000 (pas root)                           |
| `extra_hosts`          | `host.docker.internal:host-gateway`                    |
| volume                 | `<état>/vmcp` monté en lecture seule sur `/etc/boiste` |
| mise à jour de `thv`   | désactivée (`TOOLHIVE_SKIP_UPDATE_CHECK=true`)         |

## Fonctionnement

```mermaid
flowchart LR
  claude["agent de code (agent-sandbox)"] -->|"http://vmcp:4483/mcp"| vmcp["vmcp"]
  vmcp -->|"host.docker.internal:PORT1"| mcpa["MCP 1 (hôte, 127.0.0.1)"]
  vmcp -->|"host.docker.internal:PORT2"| mcpb["MCP 2 (hôte, 127.0.0.1)"]
  mcpjson["mcp.json (hôte)"] -->|"mcp add, mcp remove"| vmcpyaml["vmcp.yaml"]
  vmcpyaml -->|"le superviseur recrée vmcp"| vmcp
  sup["superviseur (hôte)"] -->|"compose exec dans l'agent-sandbox"| health["curl vmcp:4483/api/backends/health"]
  health --> status["la-boiste status"]
```

Le diagramme de séquence de `mcp add` est dans [Interactions](../interactions.md#un-mcp-ajouté--boiste-mcp-add).

## Pour aller plus loin

- [À propos de l'agent-sandbox](../lieux/agent-sandbox.md)
- [À propos de guard](guard.md)
- [À propos du superviseur](superviseur.md)
- [À propos de la CLI utilisateur](../lieux/cli-utilisateur.md)
- Guide : [Exposer ses MCP à l'agent-sandbox](../../how-to/mcp.md)
- Référence : [CLI utilisateur](../../reference/cli-utilisateur.md), [statut](../../reference/statut.md)
