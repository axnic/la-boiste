# À propos de la CLI utilisateur

La CLI utilisateur est `la-boiste`, le binaire que le propriétaire lance sur l'hôte pour démarrer, arrêter et régler l'agent-sandbox. Cette page explique son rôle et ses choix. Les commandes sont dans la [référence](../../reference/cli-utilisateur.md).

## Le rôle

L'agent-sandbox n'a aucun identifiant et ne corrige rien de lui-même. Tout ce qui touche à sa vie passe par un outil du côté du propriétaire. `la-boiste` est cet outil.

Ses commandes se rangent en trois familles :

| Famille                              | Commandes                                                                                                                                        |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| faire vivre                          | `up`, `down`, `status`                                                                                                                           |
| relier ce que le propriétaire expose | `mcp add`, `mcp list`, `mcp remove`, `registry list`, `registry add`, `registry remove`, `registry refresh`, `registry status`, `registry token` |
| internes, lancées par ssh            | `ssh`, `wake`, `supervisor run` (cachée)                                                                                                         |

La mise en place et les mises à jour sont des tâches `mise`, pas des commandes de `la-boiste` : `mise run install`, `mise run upgrade`, `mise run dotfiles:set`, `mise run dotfiles:unset`, `mise run ssh:certificate:renew`. Voir la [référence des tâches mise](../../reference/taches-mise.md).

`la-boiste` trouve `compose.yaml` et les images dans le dépôt. Il remonte les dossiers depuis son binaire jusqu'à `compose.yaml`. La variable `BOISTE_ROOT` donne la racine directement.

## Ce qu'elle choisit de ne pas faire

`la-boiste` fait le lien entre ce que le propriétaire possède et l'agent-sandbox. Il ne possède rien à sa place.

- Il ne lance jamais les MCP du propriétaire. Il les relie au vMCP et affiche leur état.
- Il ne met aucun jeton dans l'agent-sandbox ni dans le dépôt. Les jetons des registres restent sur l'hôte.
- Il n'installe pas de service au démarrage de l'hôte.
- `mise run upgrade` ne fait pas de `git pull`. Mettre à jour le dépôt reste un geste du propriétaire.

## Comment la connexion SSH démarre tout

Le bloc ssh de `~/.ssh/config.d/la-boiste` définit deux alias :

| Alias           | Chemin                                                                                   | Usage                             |
| --------------- | ---------------------------------------------------------------------------------------- | --------------------------------- |
| `la-boiste`        | passe par `la-boiste ssh` (ProxyCommand), avec `ControlMaster auto` et `ControlPersist 10m` | l'usage courant                   |
| `la-boiste-direct` | même cible, sans ProxyCommand ni multiplexage                                            | le relais de ports du superviseur |

Les deux ont la même identité : la clé `ssh/boiste` et le certificat `ssh/boiste-cert.pub`, dans le dossier d'état.

`la-boiste ssh` vérifie le certificat. Il ne le signe jamais. Il échoue si le certificat est absent, expiré, ou s'il lui reste moins de 30 jours. Le message demande de lancer `mise run ssh:certificate:renew`.

Les deux alias transmettent l'agent SSH de l'hôte (`ForwardAgent yes`). Il sert à pousser.

À chaque connexion, `la-boiste ssh` démarre le superviseur au besoin et ouvre une session sur lui. Le superviseur démarre la pile si besoin. Ensuite `la-boiste ssh` relaie la connexion.

Rien ne démarre hors d'une connexion SSH ou d'une commande `la-boiste`. Après un redémarrage de l'hôte, aucun processus de la-boiste ne repart seul. Voir [Cycle de vie](../cycle-de-vie.md#après-un-redémarrage-de-lhôte).

## `up`, `down` et la mise à jour

`la-boiste up` :

1. prépare les fichiers de zot ;
2. démarre le superviseur au besoin ;
3. lui demande d'écrire `buildkitd.toml`, de construire les images et de recréer les services.

Le superviseur nomme tous les services dans la commande compose : `guard`, `agent-sandbox`, `registry`, `buildkit` et, s'il y a des backends, `vmcp`.

`la-boiste up` refuse tant que des sessions sont ouvertes, sauf avec `--force`.

`la-boiste up` construit les images à chaque appel. `--upgrade` ajoute seulement `--pull` : les images de base sont retéléchargées. Il ne recompile pas les binaires : `mise run upgrade` le fait d'abord.

`la-boiste down` arrête le superviseur, puis coupe tous les services du projet : `agent-sandbox`, `vmcp` (s'il est présent), `guard`, `registry`, `buildkit`. Les volumes sont conservés.

## Ce qui change quand on relie ou retire un MCP

`mcp add` et `mcp remove` :

1. valident la configuration ;
2. écrivent `vmcp.yaml` puis `mcp.json` ;
3. demandent au superviseur de recréer le vMCP.

La recréation du vMCP coupe les connexions MCP encore ouvertes, mais elle attend qu'aucune session SSH ne soit ouverte. Le client se reconnecte.

Le superviseur lui-même n'est pas redémarré. Il relit la liste des backends, puis recrée le service `vmcp`. Sans session ouverte, c'est immédiat. Sinon, c'est au premier tour sans session. Sans superviseur, le prochain `la-boiste up` recrée le vMCP.

Voir [À propos de vMCP](../composants/vmcp.md).

## Ce qu'elle lit et ce qu'elle garde

| Dossier                            | Contenu                                                                                     |
| ---------------------------------- | ------------------------------------------------------------------------------------------- |
| `<config>` (`~/.config/boiste`)    | `mcp.json`, `config.json`, `zot/`, `buildkit/`, `creds/`                                    |
| `<état>` (`~/.local/state/boiste`) | socket, verrou et journal du superviseur, `vmcp/`, `share/`, `run/pki/`, `ssh/`, `secrets/` |
| `~/.ssh/config.d/la-boiste`           | le bloc ssh                                                                                 |

`la-boiste` pilote Docker avec `docker compose`. Il cherche `docker` à des emplacements fixes, pas dans le `PATH`. Il appelle `gcloud` ou `gh` pour les jetons des registres. Il lance `thv vmcp validate` dans un conteneur jetable pour valider `vmcp.yaml`.

`la-boiste` est le seul à détenir les jetons des registres. Les formats et les chemins sont dans la [référence des fichiers d'état](../../reference/fichiers-d-etat.md).

## Pour aller plus loin

- [À propos des deux CLI](cli.md)
- [À propos de la CLI de l'agent-sandbox](cli-agent-sandbox.md)
- [À propos du superviseur](../composants/superviseur.md)
- [À propos de l'agent-sandbox](agent-sandbox.md)
- Référence : [CLI utilisateur](../../reference/cli-utilisateur.md), [fichiers d'état](../../reference/fichiers-d-etat.md), [statut](../../reference/statut.md), [tâches mise](../../reference/taches-mise.md)
- Guides : [relier un MCP](../../how-to/mcp.md), [gérer les registres](../../how-to/registry.md), [diagnostiquer](../../how-to/diagnostiquer.md), [mettre à jour](../../how-to/mettre-a-jour.md)
- Tutoriel : [Premier démarrage](../../tutorial/premier-demarrage.md)
