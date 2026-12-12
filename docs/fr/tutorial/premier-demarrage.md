# Tutoriel : du clone à une première session SSH

Ce tutoriel mène du dépôt cloné à une session SSH ouverte dans l'agent-sandbox, avec un `boiste status` lu ligne par ligne.

L'agent-sandbox est le conteneur Docker où travaille l'agent de code. L'hôte est votre machine. Les commandes ci-dessous se lancent sur l'hôte, sauf mention contraire.

Pages liées : [l'agent-sandbox](../explanation/lieux/agent-sandbox.md), [le CLI de l'hôte](../explanation/lieux/cli-utilisateur.md), [la référence des commandes](../reference/cli-utilisateur.md), [les tâches mise](../reference/taches-mise.md).

Ce parcours est écrit pour macOS. Sous Linux, il n'est pas vérifié.

## Avant de commencer

Il faut :

- Docker qui répond (OrbStack, par exemple) ;
- `mise` installé ;
- un agent SSH avec au moins une clé chargée. Pour le vérifier : `ssh-add -L` affiche une ligne ;
- le dépôt cloné : `git clone <url-du-dépôt> boiste`.

## 1. Installer les outils et construire les binaires

Dans le dossier du dépôt :

```sh
cd boiste
mise trust
mise install
mise run build
```

La tâche `build` crée deux binaires : `bin/boiste` (le CLI de l'hôte) et `bin/boiste-agent` (le CLI de l'agent-sandbox).

Vérifiez que le premier existe :

```sh
ls bin/boiste
```

La commande affiche `bin/boiste`.

## 2. Préparer l'hôte

```sh
mise run install
```

Cette tâche lance les étapes ci-dessous. Le fichier de tâches ne fixe pas leur ordre, sauf `ssh:certificate:renew` après `ssh:ca`, puis `git:identity` et `image:build` en dernier :

1. `setup:dirs` : crée les dossiers d'état et un `mcp.json` vide ;
2. `grpc:ca` : crée l'autorité de certification du lien entre le superviseur et l'agent ;
3. `ssh:ca` : crée l'autorité de certification SSH de l'hôte ;
4. `ssh:certificate:renew` : crée votre clé SSH et signe un certificat de 365 jours ;
5. `ssh:config` : écrit le bloc `~/.ssh/config.d/boiste` ;
6. `git:identity` : écrit votre identité git dans `.env` ;
7. `image:build` : construit les images de la pile (`docker compose build`), celle du vMCP comprise. Cette étape peut durer plusieurs minutes.

Sur un terminal, `git:identity` pose quatre questions :

- votre nom ;
- votre email ;
- la clé publique qui signe les commits ;
- la clé publique qui pousse (laisse vide pour utiliser les clés de l'agent SSH transmis).

Les trois premières ont une valeur par défaut, lue dans la config git. Appuyez sur Entrée pour la garder.

Le message suivant s'affiche avant `git:identity` et `image:build`, qui tournent après lui :

```text
Installation done. Next: mise run build, then bin/boiste up
```

Les questions de `git:identity` et la construction des images (`image:build`) viennent donc après ce message.

Chaque étape peut être relancée sans risque : ce qui existe est gardé.

## 3. Démarrer l'agent-sandbox

```sh
bin/boiste up
```

Les images sont déjà construites par `mise run install`. La commande se termine par :

```text
└─ Pour vérifier : boiste status.
```

Si elle échoue, lis le message au-dessus du résumé. Le journal du superviseur est dans `~/.local/state/boiste/supervisor.log`.

## 4. Lire l'état

```sh
bin/boiste status
```

Le superviseur répond. Vous lisez une ligne par contrôle :

```text
✓  superviseur     en marche depuis 1m2s, 0 session(s) ouverte(s)
✓  agent-sandbox   en marche
✓  registry        en marche
–  relais          aucun port relayé
✓  inactivité      arrêt dans 29m50s sans session
✓  boiste-agent    répond
–  vMCP            aucun MCP relié
✓  registre        zot registry:5000 joignable, authentification requise
✓  BuildKit        buildkit:1234
✓  Claude MCP      boiste connecté
```

La dernière ligne, `Claude MCP`, dépend de Claude dans l'agent-sandbox : voir [le statut](../reference/statut.md).

Le vMCP est un service qui regroupe vos serveurs MCP. Tant que vous n'avez relié aucun serveur MCP, ce service ne démarre pas. La ligne `vMCP` est donc `–` (sautée) avec `aucun MCP relié`. Ce n'est pas une erreur : `boiste status` ne sort pas en code 1 pour cette ligne. Pour la corriger, reliez un serveur : [Exposer ses MCP à l'agent-sandbox](../how-to/mcp.md).

Si vous lisez `Superviseur arrêté : lancer boiste up.`, l'étape 3 n'a pas abouti.

## 5. Ouvrir la session SSH

```sh
ssh boiste
```

Que se passe-t-il ?

1. `boiste ssh` vérifie votre certificat SSH.
2. Il ouvre une session sur le superviseur.
3. Le superviseur démarre l'agent-sandbox si besoin. Dans ce cas, `boiste ssh` affiche deux étapes sur stderr, chacune avec un spinner : `Démarrage de l'agent-sandbox`, puis `Attente de sshd`. Si l'agent-sandbox tourne déjà, rien ne s'affiche.
4. La connexion est relayée vers sshd.

Vous voyez la bannière d'accueil, avec la ligne :

```text
Utilisateur     agent@boiste
```

Vous êtes dans l'agent-sandbox, sous l'utilisateur `agent`.

Laissez cette session ouverte.

## 6. Voir la session depuis l'hôte

Ouvrez un second terminal sur l'hôte :

```sh
bin/boiste status
```

La ligne `superviseur` indique `1 session(s) ouverte(s)`. La ligne `inactivité` indique `1 session(s) ouverte(s) : pas d'arrêt`.

## 7. Fermer la session

Dans le premier terminal :

```sh
exit
```

Si plus aucune session ne reste, l'agent-sandbox s'arrête seule après 30 minutes sans activité. Pour changer ce délai : [Régler le délai d'inactivité](../how-to/delai-d-inactivite.md).

Pour tout arrêter tout de suite : `bin/boiste down`.

## Pour aller plus loin

- [Exposer ses MCP à l'agent-sandbox](../how-to/mcp.md)
- [Diagnostiquer un problème](../how-to/diagnostiquer.md)
- [Mettre à jour boiste](../how-to/mettre-a-jour.md)
