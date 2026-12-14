# Cycle de vie de l'agent-sandbox

Cette page décrit les états de l'agent-sandbox, ce qui le fait passer de l'un à l'autre, ce qui l'empêche de s'arrêter, et ce qui survit à chaque changement.

L'agent-sandbox ne tourne pas en permanence. Il s'allume quand on se connecte. Il s'éteint quand plus personne ne s'en sert.

Cette page parle du conteneur de travail. Pour l'ensemble des composants, voir la [vue d'ensemble](fonctionnement.md).

## Deux états

Docker connaît « en marche » et « arrêté ». Ces pages distinguent deux états, qui portent sur la pile entière.

| État        | Ce qui tourne                                                                                                                         | Superviseur |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------- | ----------- |
| **Allumée** | `agent-sandbox` en marche, sshd répond. `guard` et `buildkit` tournent aussi. `registry` tourne. `vmcp` tourne s'il y a des backends. | oui         |
| **Éteinte** | plus aucun service du projet ne tourne                                                                                                | non         |

Le délai d'inactivité ne garde rien allumé : quand il expire, la pile entière s'éteint.

Se rallumer ne demande ni reconstruction ni réinstallation : les conteneurs et les volumes existent encore.

`la-boiste status` répond `Superviseur arrêté : lancer la-boiste up.` quand la pile est éteinte.

L'inactivité et `la-boiste down` mènent tous deux à l'état éteinte : ils coupent tous les services du projet.

```mermaid
stateDiagram-v2
  [*] --> Eteinte
  Eteinte --> Allumee: ssh la-boiste ou la-boiste up
  Allumee --> Eteinte: inactivité ou la-boiste down
  Allumee --> Allumee: la-boiste up (conteneurs recréés)
  Allumee --> Eteinte: arrêt de Docker ou de l'hôte
```

Si le conteneur `agent-sandbox` s'arrête seul, le superviseur sort avec le code 0. Il n'arrête ni `guard`, ni `registry`, ni `buildkit`, ni `vmcp`.

## Ce qui allume

Deux gestes allument la pile.

### Une connexion SSH

L'alias `la-boiste` passe par `la-boiste ssh` (le ProxyCommand). Cette commande :

1. vérifie le certificat SSH ;
2. démarre le superviseur s'il ne tourne pas ;
3. ouvre une session sur le superviseur pour toute la connexion ;
4. attend que le superviseur dise « prêt » ;
5. relaie la connexion vers sshd.

Si sshd ne répond pas, le superviseur démarre `guard`, `agent-sandbox`, `registry`, `buildkit`, et `vmcp` quand il y a des backends. Le superviseur attend sshd, 180 secondes au plus.

`la-boiste ssh` montre ces étapes sur stderr, avec un spinner par étape, dans cet ordre : `Démarrage de l'agent-sandbox`, puis `Attente de sshd`. stdout reste réservé au flux SSH. Rien ne s'affiche si l'agent-sandbox tourne déjà.

`la-boiste ssh` ne construit jamais d'image.

Deux connexions en même temps ne démarrent la pile qu'une fois. Le superviseur est unique : un verrou sur son socket l'impose.

### `la-boiste up`

`la-boiste up` démarre le superviseur au besoin. Il lui demande ensuite de construire les images et de recréer les services.

`la-boiste up` refuse tant que des sessions sont ouvertes. L'option `--force` passe outre.

Après `la-boiste up`, un superviseur existe. Il arrêtera la pile à l'inactivité.

### Pourquoi la session compte dès son ouverture

Entre le démarrage du conteneur et la première connexion, le superviseur pourrait voir une pile inutilisée et l'arrêter. La session ouverte par `la-boiste ssh` existe déjà à ce moment. Elle couvre cette fenêtre.

`la-boiste wake` ne démarre que le superviseur et relance son horloge d'inactivité.

## Ce qui éteint

### L'inactivité

Le superviseur fait un tour toutes les 15 secondes. Si rien n'est actif depuis le délai d'inactivité (30 minutes par défaut), il :

1. ferme le relais de ports ;
2. arrête toute la pile : `agent-sandbox`, `vmcp`, `guard`, `registry` et `buildkit` ;
3. sort avec le code 10.

Le superviseur vit donc aussi longtemps que l'agent-sandbox allumée.

Le délai se règle avec `BOISTE_IDLE_MINUTES`. La valeur `0` désactive l'arrêt. Voir [Régler le délai d'inactivité](../how-to/delai-d-inactivite.md).

Il n'y a pas de plafond de durée. Un processus de l'agent-sandbox ne décide pas de son propre arrêt. La décision est sur l'hôte.

### `la-boiste down`

`la-boiste down` coupe tous les services du projet, dans cet ordre : `agent-sandbox`, `vmcp` (s'il est présent), `guard`, `registry`, `buildkit`. Les volumes sont conservés.

Il demande d'abord au superviseur d'arrêter la pile, puis de sortir. Sans superviseur, il coupe directement tous les services.

Le message de fin est : `Boiste arrêté : tous les services sont coupés, volumes conservés.`

L'arrêt à l'inactivité coupe les mêmes services.

### La mise à jour

`mise run upgrade` recompile les binaires. Il lance ensuite `la-boiste up --upgrade`, qui reconstruit les images (`--pull`) et recrée les conteneurs.

Les conteneurs sont recréés. Les sessions ouvertes sont coupées. C'est pourquoi `la-boiste up` refuse tant que des sessions sont ouvertes, sauf `--force`.

La commande ne fait pas de `git pull`. Voir [Mettre à jour la-boiste](../how-to/mettre-a-jour.md).

### Le conteneur s'arrête seul

Si le conteneur `agent-sandbox` n'est plus en marche à un tour, le superviseur journalise le fait et sort avec le code 0. Il n'arrête rien.

## Ce qui empêche l'arrêt

Une seule chose garde l'agent-sandbox allumée : une session ouverte, c'est-à-dire une connexion `la-boiste ssh`.

Un port relayé vers l'hôte ne la garde pas allumée.

Une commande reçue par le superviseur (`la-boiste status`, `la-boiste wake`, et les autres) relance aussi l'horloge.

Un piège : un `ControlMaster` ssh garde sa connexion jusqu'à la fin de `ControlPersist`. Il compte comme une session tout ce temps. Le bloc ssh fixe `ControlPersist` à 10 minutes, sous le délai par défaut. Ne montez pas cette valeur au-dessus de `BOISTE_IDLE_MINUTES`.

Mode d'emploi du relais : [Relayer un port](../how-to/relais-de-ports.md).

## Ce qui survit à chaque changement

| Changement                       | Ce qui survit                                                       | Ce qui est perdu                                                                             |
| -------------------------------- | ------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| Allumée vers éteinte             | volumes, conteneurs et leur système de fichiers, dossiers de l'hôte | processus et sessions de l'agent-sandbox, relais de ports, superviseur, tout ce qui tournait |
| Éteinte vers allumée             | tout ce qui précède                                                 | rien de plus ; l'entrypoint relance `la-boiste-agent`                                           |
| `la-boiste up` (conteneurs recréés) | volumes                                                             | ce qui est écrit hors des volumes, les sessions                                              |

Le travail de l'agent est dans des volumes, pas dans le conteneur. Ne comptez pas sur le système de fichiers du conteneur : un conteneur recréé repart d'une couche vierge.

À chaque démarrage, l'entrypoint :

1. remet le `machine-id` gardé sur le volume `ssh-hostkeys` ;
2. crée le builder `buildx` ;
3. copie la clé de la CA gRPC pour `la-boiste-agent` ;
4. lance `la-boiste-agent _ serve` en arrière-plan ;
5. lance sshd.

Une étape de préparation qui échoue n'arrête pas le démarrage. Un conteneur joignable et partiellement réglé vaut mieux qu'un conteneur qui ne démarre pas.

Le profil Claude géré et le dépôt de dotfiles font partie de l'image. Ils sont écrits à la construction, pas au démarrage.

Les MCP du propriétaire ne suivent pas ce cycle. la-boiste ne les lance ni ne les arrête.

## Après un redémarrage de l'hôte

Aucun processus de la-boiste ne repart avec l'hôte. Il n'y a pas de superviseur.

la-boiste ne lance rien à l'ouverture de session de l'hôte. Il n'installe pas de service. Il n'appelle pas `launchctl`. La pile démarre à la première connexion SSH, ou à `la-boiste up`. Cette première connexion paie le démarrage complet.

Docker, de son côté, a une règle. Les services de `compose.yaml` portent `restart: unless-stopped`. Quand le démon Docker repart, il relance les conteneurs qui n'avaient pas été arrêtés explicitement.

- Un conteneur arrêté par `compose stop` (arrêt à l'inactivité, `down`) reste arrêté.
- Un conteneur qui tournait quand l'hôte s'est éteint peut repartir seul, sans superviseur.

Si c'est `agent-sandbox`, la pile est allumée sans personne pour l'arrêter à l'inactivité. Elle le sera de nouveau après la première connexion ou le prochain `la-boiste wake`, qui relancent le superviseur.

Ce comportement dépend du démon Docker. Il n'est pas observé dans le dépôt.

## Le renouvellement des certificats

Deux familles de certificats vivent pendant ce cycle.

| Certificat                      | Durée     | Qui le renouvelle                                     | Quand                                                             |
| ------------------------------- | --------- | ----------------------------------------------------- | ----------------------------------------------------------------- |
| certificat SSH de l'utilisateur | 365 jours | le propriétaire, par `mise run ssh:certificate:renew` | `la-boiste ssh` refuse un certificat qui a moins de 30 jours à vivre |
| certificats du lien gRPC        | 6 heures  | le superviseur et `la-boiste-agent`, chacun pour soi     | toutes les 4 heures, nouvel essai après 1 minute en cas d'échec   |

Les deux diagrammes de séquence sont dans [Interactions entre composants](interactions.md#le-renouvellement-des-certificats).

## Pour aller plus loin

- [À propos du superviseur](composants/superviseur.md) : la boucle, le relais de ports, l'état rapporté
- [À propos de la CLI utilisateur](lieux/cli-utilisateur.md) : `ssh`, `wake`, `up`, `down`
- [Vue d'ensemble](fonctionnement.md) et [Interactions entre composants](interactions.md)
- Guides : [Régler le délai d'inactivité](../how-to/delai-d-inactivite.md), [Mettre à jour](../how-to/mettre-a-jour.md), [Diagnostiquer](../how-to/diagnostiquer.md)
- Référence : [fichiers d'état](../reference/fichiers-d-etat.md), [sortie de `status`](../reference/statut.md)
