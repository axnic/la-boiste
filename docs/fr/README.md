# Documentation de boiste

Cette page est l'index de la documentation en français.

La documentation suit [Diátaxis](https://diataxis.fr/) : un document, un type. Les pages d'explication sont dans `explanation/`. Leur type les décrit, pas leur sujet.

| Je veux             | Aller à                                                        |
| ------------------- | -------------------------------------------------------------- |
| Apprendre           | [tutorial/premier-demarrage.md](tutorial/premier-demarrage.md) |
| Faire une tâche     | [how-to/](how-to/)                                             |
| Chercher une valeur | [reference/](reference/)                                       |
| Comprendre          | [explanation/](explanation/)                                   |

## Apprendre

- [Du clone à une première session SSH](tutorial/premier-demarrage.md)

## Faire une tâche

- [Exposer ses MCP à l'agent-sandbox](how-to/mcp.md)
- [Ajouter un registre et rafraîchir ses identifiants](how-to/registry.md)
- [Appliquer un dépôt de dotfiles à l'agent-sandbox](how-to/dotfiles.md)
- [Régler l'identité git de l'agent-sandbox](how-to/identite-git.md)
- [Renouveler le certificat SSH](how-to/certificat-ssh.md)
- [Ouvrir sur l'hôte un serveur lancé dans l'agent-sandbox](how-to/relais-de-ports.md)
- [Régler le délai d'inactivité](how-to/delai-d-inactivite.md)
- [Mettre à jour boiste](how-to/mettre-a-jour.md)
- [Remettre à zéro et désinstaller](how-to/remise-a-zero-et-desinstallation.md)
- [Diagnostiquer un problème](how-to/diagnostiquer.md)

## Chercher une valeur

- [CLI utilisateur (`boiste`)](reference/cli-utilisateur.md)
- [CLI de l'agent-sandbox (`boiste-agent`)](reference/cli-agent-sandbox.md)
- [Tâches mise](reference/taches-mise.md)
- [Variables d'environnement](reference/variables-d-environnement.md)
- [compose.yaml](reference/compose.md)
- [Fichiers lus et écrits](reference/fichiers-d-etat.md)
- [Sortie de `status`](reference/statut.md)
- [Interface utilisateur : règles communes](reference/ux.md)
- Interface utilisateur : une fiche par commande
  - [`up`](reference/ux/up.md)
  - [`down`](reference/ux/down.md)
  - [`status`](reference/ux/status.md)
  - [`ssh`](reference/ux/ssh.md)
  - [`wake`](reference/ux/wake.md)
  - [`supervisor`](reference/ux/supervisor.md)
  - [`mcp`](reference/ux/mcp.md)
  - [`registry`](reference/ux/registry.md)
  - [`motd`](reference/ux/motd.md)

## Comprendre

### Le système

- [Vue d'ensemble](explanation/fonctionnement.md) : les composants, qui possède quoi, comment une commande atteint l'agent-sandbox
- [Interactions entre composants](explanation/interactions.md) : les flux, avec un diagramme de séquence par flux
- [Cycle de vie de l'agent-sandbox](explanation/cycle-de-vie.md) : états, allumage, arrêt, certificats
- [Différence entre up, wake et ssh](explanation/up-wake-ssh.md) : ce que fait chaque commande, et ce qu'elle ne fait pas

### Les lieux

- [L'agent-sandbox](explanation/lieux/agent-sandbox.md)
- [Les deux CLI](explanation/lieux/cli.md)
- [La CLI utilisateur](explanation/lieux/cli-utilisateur.md)
- [La CLI de l'agent-sandbox](explanation/lieux/cli-agent-sandbox.md)

### Les composants

- [guard](explanation/composants/guard.md)
- [vMCP](explanation/composants/vmcp.md)
- [registry](explanation/composants/registry.md)
- [buildkit](explanation/composants/buildkit.md)
- [superviseur](explanation/composants/superviseur.md)

## Autres documents du dépôt

- [README du dépôt](../../README.md)
- [Contribuer](../../CONTRIBUTING.md)
- [Tests de bout en bout](../../tests/e2e/README.md)
- [Exemple de client externe](../../examples/orca/README.md)
