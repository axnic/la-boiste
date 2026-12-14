# À propos des deux CLI

Deux binaires se partagent le travail : `la-boiste` sur l'hôte, `la-boiste-agent` dans l'agent-sandbox. Cette page explique pourquoi il y en a deux.

## Deux binaires pour deux rôles

| Binaire        | Source             | Où il tourne  | Commandes                                                                          |
| -------------- | ------------------ | ------------- | ---------------------------------------------------------------------------------- |
| `la-boiste`       | `cmd/la-boiste`       | hôte          | `up`, `down`, `status`, `mcp`, `registry`, `ssh`, `wake`, et `supervisor` (cachée) |
| `la-boiste-agent` | `cmd/la-boiste-agent` | agent-sandbox | `status`, `motd`, et `_` (cachée, `_ serve`)                                       |

`mise run build` construit les deux dans `bin/`. `mise run upgrade` commence par là.

L'image de l'agent-sandbox ne contient que `la-boiste-agent`, dans `/usr/local/bin/la-boiste-agent`. L'agent-sandbox n'embarque donc aucune commande qui pilote Docker ou l'hôte.

Les tâches `mise` (`install`, `upgrade`, `dotfiles:set`, `dotfiles:unset`, et les autres) ne sont pas des commandes de `la-boiste`. Voir la [référence des tâches mise](../../reference/taches-mise.md).

## Une commande qui n'existe pas dans un binaire

Chaque binaire ne contient que ses commandes. C'est ce qui sépare les deux lieux.

- Une commande de l'hôte lancée dans l'agent-sandbox est une commande inconnue : code de sortie 2.
- `motd` lancée avec `la-boiste` est une commande inconnue : code 2.
- `la-boiste-agent status` lancé sur l'hôte ne trouve pas le serveur de l'agent. Il affiche `agent injoignable` et sort avec le code 1.

Il n'y a pas de test de lieu par variable d'environnement ou par nom de machine.

La sécurité de l'agent-sandbox repose sur ce qu'il ne détient pas. Elle ne repose pas sur ce que le binaire accepte de faire. Voir [À propos de l'agent-sandbox](agent-sandbox.md).

## Deux points de vue sur le même état

Chaque CLI voit ce que voit sa machine.

- `la-boiste` agit. Il écrit la configuration, pilote Docker, détient les jetons des registres.
- `la-boiste-agent` observe. Il lit ce que le serveur de l'agent rapporte de l'intérieur. Il n'a ni accès à Docker ni accès à l'hôte.

`status` existe aux deux endroits, avec un point de vue différent :

- sur l'hôte : l'état de la pile, vu par le superviseur ;
- dans l'agent-sandbox : ce que l'agent-sandbox voit de lui-même.

## Ce que les CLI ne font pas, et pourquoi

- `la-boiste-agent` ne corrige rien. Une correction touche Docker ou l'hôte, que l'agent-sandbox ne doit pas atteindre. Elle se fait depuis l'hôte. Un agent peut donc diagnostiquer sans pouvoir se donner de nouveaux droits.
- Aucune CLI ne place de jeton dans l'agent-sandbox.
- Aucune CLI ne lance les MCP du propriétaire.
- Aucune CLI n'installe de service à l'ouverture de session de l'hôte et n'appelle `launchctl`. Tout ce qui tourne en arrière-plan démarre depuis la ligne de commande.

## Pour aller plus loin

- [À propos de la CLI utilisateur](cli-utilisateur.md)
- [À propos de la CLI de l'agent-sandbox](cli-agent-sandbox.md)
- Référence : [CLI utilisateur](../../reference/cli-utilisateur.md), [CLI de l'agent-sandbox](../../reference/cli-agent-sandbox.md)
- [À propos du superviseur](../composants/superviseur.md)
- [À propos de l'agent-sandbox](agent-sandbox.md)
- Tutoriel : [Premier démarrage](../../tutorial/premier-demarrage.md)
