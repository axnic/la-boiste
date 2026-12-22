<!-- markdownlint-disable MD033 MD041 -->

<p align="center"><a href="README.md">English</a> · <a href="README.fr.md">Français</a></p>

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo.full.dark.png">
  <img src="docs/assets/logo.full.png" alt="la boiste" width="260">
</picture>
</p>

<p align="center"><strong>Des agents de code veillent dans une boîte scellée, où nul jeton ni clé ne dort. Franc de tribut, libre et local.</strong></p>

<p align="center">
<a href="go.mod"><img alt="Version de Go" src="https://img.shields.io/github/go-mod/go-version/axnic/la-boiste"></a>
<a href="LICENSE"><img alt="Licence : MIT" src="https://img.shields.io/github/license/axnic/la-boiste"></a>
<a href="https://github.com/axnic/la-boiste/actions/workflows/merge_group%2Cpull_request%2Cpush.qa.yaml"><img alt="CI : Quality Assurance" src="https://img.shields.io/github/actions/workflow/status/axnic/la-boiste/merge_group%2Cpull_request%2Cpush.qa.yaml?label=CI"></a>
<a href="https://github.com/axnic/la-boiste/releases"><img alt="Version publiée" src="https://img.shields.io/github/v/release/axnic/la-boiste?include_prereleases"></a>
<a href="docs/README.md"><img alt="Documentation" src="https://img.shields.io/badge/docs-docs%2F-blue"></a>
</p>

La *boiste* fait tourner un agent de code (Claude Code, Codex, Gemini CLI et cinq autres) dans une MicroVM sur votre Mac.
Vous décrivez le sandbox dans un seul fichier, `Boistefile.cue`. Vous vous y connectez en SSH depuis votre terminal ou
depuis un ADE comme Orca. L'agent travaille dans le sandbox, et vos identifiants restent sur votre Mac.

- **Une vraie frontière de noyau.** Chaque sandbox est une MicroVM avec son propre noyau, pas un conteneur. Son réseau
  est fermé : seuls les domaines que vous listez sont joignables.
- **Les secrets restent sur le Mac.** Un jeton d'API entre dans le sandbox sous forme de substitut. La vraie valeur est
  ajoutée à la requête hors du sandbox, et seulement pour les hôtes que vous nommez.
- **Un fichier, relu avant de s'exécuter.** La configuration est en CUE, validée par un schéma. `start` montre ce qui
  change et vous demande d'approuver chaque commande et chaque build.

Voici un `Boistefile.cue` minimal. Il place Claude Code dans un sandbox qui joint Claude et GitHub, et rien d'autre.

```cue
package lb

import (
	"list"
	"la-boiste.dev/boiste"
)

name: "demo"

volumes: {
	work:   {kind: "dir"} // vos clones
	claude: {kind: "dir"} // connexion et historique de Claude Code
}

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out
	mounts: "/home/agent/work": volumes.work
	allowOutbound: list.Concat([boiste.claude.outbounds, boiste.github.outbounds])
}
```

La sortie de la CLI reste en anglais, comme elle l'est à l'écran.

```console
$ la-boiste check
Checking demo  Boistefile.cue

  ✓ Configuration  parsed, valid against the schema
  ✓ Volumes        2 declared, 2 mounted
  ✓ Network        6 rules, none opens the local network
  ✓ Secrets        none
  ✓ Commands       none
  ✓ Image          sandbox: managed (claude)
  ✓ MCP servers    none
  – Host keys      no "auto" host key
  ✓ Host           msb 0.8.5, ssh, git

Result: 8 passed, 1 skipped. demo is ready: la-boiste start
```

`la-boiste plan` montre ce que `la-boiste start` va changer, et `start` vous demande de l'approuver. La sortie
complète de `plan` est dans le [démarrage rapide](#démarrage-rapide).

> [!NOTE]
> Le projet est avant 1.0. La configuration, la CLI et les fichiers sur le disque peuvent changer d'une version à
> l'autre. Voir [État du projet](#état-du-projet).

## Installation

Il faut un Mac avec Apple Silicon. Linux et les Mac Intel ne sont pas pris en charge. Les autres prérequis sont dans
[Platforms](docs/platforms.md) (en anglais).

Prérequis sur le Mac :

- [msb (microsandbox)](https://github.com/superradcompany/microsandbox) 0.8.5. Installez-le avec
  `brew install superradcompany/tap/microsandbox`.
- Un client SSH (`ssh`) dans le `PATH`. Celui de macOS convient.
- Environ 12 Go d'espace disque libre, et une connexion Internet pour le premier build.

Choisissez ensuite une façon d'obtenir `la-boiste`.

**Archive de release.** Téléchargez l'archive pour macOS arm64 sur la
[page des releases](https://github.com/axnic/la-boiste/releases), vérifiez-la comme le décrit
[SECURITY.md](SECURITY.md), puis copiez le binaire `la-boiste` dans un dossier de votre `PATH`.

**mise.**

```sh
mise use -g github:axnic/la-boiste@latest
```

**Depuis les sources.** Il faut [mise](https://mise.jdx.dev/), qui installe Go.

```sh
git clone https://github.com/axnic/la-boiste && cd la-boiste
mise trust && mise install
mise run build            # produit bin/la-boiste
```

La tâche `build` compile d'abord le programme invité `lbguest` dans `internal/runtime/sandbox`, puis la CLI. Copiez
`bin/la-boiste` dans un dossier de votre `PATH`.

Vérifiez le résultat :

```sh
la-boiste --help
```

## Démarrage rapide

Voici le chemin court. Le tutoriel [Your first sandbox with Claude Code](docs/getting-started.md) (en anglais) va plus
lentement et dit quoi regarder à chaque étape.

1. Créez un dossier pour l'environnement, et enregistrez le fichier ci-dessus sous le nom `Boistefile.cue`. Vous pouvez
   aussi copier [`examples/quickstart/Boistefile.cue`](examples/quickstart/Boistefile.cue).

   ```sh
   mkdir ~/demo && cd ~/demo
   ```

2. Vérifiez le fichier et le poste.

   ```sh
   la-boiste check
   ```

   `check` affiche une ligne par contrôle : le schéma, les volumes, les règles réseau, les secrets, les commandes,
   l'image, les serveurs MCP, les clés d'hôte et le poste (msb, `ssh`, `git`). Si un contrôle échoue, il montre la ligne
   fautive et la raison, pour toutes les erreurs à la fois. Il ne démarre rien.

3. Lisez le plan.

   ```sh
   la-boiste plan
   ```

   `plan` montre ce que `start` va faire, sous la forme des blocs ci-dessous. Lisez bien les règles réseau : c'est la
   liste des endroits où l'agent peut envoyer des données.

   <details>
   <summary>Sortie de <code>la-boiste plan</code></summary>

   ```text
   la-boiste will make these changes to demo:
   Legend: + add  ~ change  - remove

     # volume.claude will be created
     + volume "claude" {
         + kind = "dir"
       }

     # volume.work will be created
     + volume "work" {
         + kind = "dir"
       }

     # sandbox will be created
     + sandbox {
         + image          = {
             + source  = "managed"
             + harness = [
                 + "claude",
               ]
             + shell   = "zsh"
             + hash    = "9aab8b856538"   # to build
           }
         + env            = {
             + "CLAUDE_CONFIG_DIR" = literal
           }
         + mounts         = {
             + "/home/agent/.claude" = volume.claude   # writable
             + "/home/agent/work"    = volume.work   # writable
           }
         + allow_outbound = [
             + "api.anthropic.com:443",
             + "claude.ai:443",
             + "platform.claude.com:443",
             + "api.github.com:443",
             + "github.com:22",
             + "github.com:443",
           ]
       }

   Plan: 3 to add, 0 to change, 0 to remove, 1 to build.
   ```

   </details>

4. Démarrez l'environnement.

   ```sh
   la-boiste start
   ```

   Au premier lancement, `start` construit l'image, ce qui prend quelques minutes. Avant de construire, il montre les
   changements et demande `Validate N change(s) and 1 build(s)? [y/N]`. Répondez `y`. Il démarre ensuite le démon, et le
   démon démarre le sandbox. Sans terminal (un script, la CI, un agent d'IA), `start` affiche un identifiant par
   changement et sort avec le code 3. Vous validez avec `la-boiste start --allow-<id>`. Aucun drapeau ne valide tout.
   Voir [Validation of changes](docs/cli/commands.md#validation-of-changes).

5. Ouvrez un shell dans le sandbox.

   ```sh
   la-boiste ssh
   ```

   Vous êtes l'utilisateur `agent`. Clonez un projet dans `~/work`, lancez `claude` et connectez-vous. La connexion reste
   dans le volume `claude`, y compris après un rebuild. Pour utiliser un ADE plutôt qu'un shell, voir
   [How to connect an ADE to a sandbox](docs/sandbox/how-to-connect-an-ade.md).

6. Arrêtez l'environnement.

   ```sh
   la-boiste stop
   ```

   Le prochain `start` ne reconstruit pas l'image. `la-boiste remove` supprime le sandbox, ses images et son état.

## Ce que la boiste protège

L'agent est un programme qui exécute des commandes que personne ne relit avant qu'elles ne s'exécutent. Un fichier, une
page web ou une dépendance peut lui donner des instructions hostiles. La *boiste* ne rend pas l'agent sûr. Elle limite
ce qu'il peut atteindre.

| Risque                                         | Ce que fait la boiste                                                                                                                                           |
| ---------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Accéder à vos fichiers                         | Le sandbox tourne dans une MicroVM avec son propre noyau. Il ne voit que les volumes et les fichiers que vous déclarez.                                         |
| Envoyer des données à n'importe quel serveur   | Le réseau est fermé par défaut. msb le filtre hors du sandbox, donc root dans le sandbox ne peut pas changer le filtre.                                         |
| Joindre des services de votre Mac ou du réseau | Le sandbox n'a aucune route réseau vers l'hôte. Il a un seul canal vsock vers le démon, qui ne relaie que les services qu'il choisit.                           |
| Voler un jeton                                 | Un secret de `secrets` entre sous forme de substitut. msb ajoute la vraie valeur aux en-têtes HTTP des requêtes vers les seuls hôtes de `sendTo`.               |
| Voler un identifiant de registre               | Le proxy de registre le garde sur l'hôte. Le sandbox reçoit un jeton du proxy.                                                                                  |
| Voler une clé de signature                     | Le filtre d'agent SSH laisse le sandbox demander des signatures avec les clés déclarées. La clé privée n'entre jamais.                                          |
| Exécuter une configuration hostile             | `start` montre chaque commande, build et changement réseau, et vous demande de les approuver. Le démon lit une copie figée du fichier, enregistrée par `start`. |
| Des serveurs MCP qui s'espionnent              | Chaque serveur MCP tourne dans sa propre MicroVM. Le sandbox ne l'atteint jamais par le réseau. Un secret lui parvient lui aussi sous forme de substitut.       |

Ce qui reste ouvert :

- **Les domaines déclarés sont de confiance.** Le filtre ne lit pas le contenu des requêtes vers un domaine que vous
  déclarez. Beaucoup d'hôtes que déclarent les helpers (une forge, une API de modèle) laissent n'importe qui y garder
  des données avec son propre compte.
  [Le tableau de ces hôtes](docs/security-model.md#hosts-of-the-helpers-that-any-third-party-can-use) les classe.
- **Un secret reste utilisable tant que l'environnement tourne.** Un attaquant dans le sandbox peut demander une
  signature, ou envoyer une requête avec le jeton à l'hôte déclaré. Il ne peut pas emporter le secret. Un substitut ne
  fonctionne que dans les en-têtes HTTP : `git` sur SSH ne peut donc pas en utiliser.
- **Les valeurs de `env` et les fichiers de l'hôte montés sont lisibles** dans leur MicroVM. Avec `rw`, un montage peut
  modifier le fichier sur le Mac.
- **Root dans le sandbox.** L'agent peut être root, par le groupe `docker`. La frontière est la MicroVM, pas les droits
  de l'utilisateur.
- **msb déchiffre le HTTPS du sandbox** pour vérifier le domaine. Un client qui épingle un certificat peut échouer.
- **Le proxy de registre est ouvert par défaut à tous les registres publics.** C'est un choix de produit. C'est un
  second canal vers l'extérieur, qui n'accepte que les chemins de l'API de registre.
- **L'agrégateur MCP n'a pas d'authentification sur son URL**, et il ne juge pas ce qu'un serveur renvoie. Un serveur
  hostile peut glisser des instructions dans la description d'un outil ou dans un résultat.
- **Accès local.** msb ouvre le port SSH de chaque sandbox sur `127.0.0.1`. Tout processus local peut l'essayer, mais
  msb n'accepte que ses clés enregistrées.
- **Git sur SSH** peut être bloqué, car le filtre de sortie vise HTTP et TLS.

Les décisions et les limites sont dans [About the security model](docs/security-model.md) (en anglais). L'état de
vérification de chaque affirmation est dans [Verification status](docs/verification.md).

## Comment ça marche

```mermaid
flowchart LR
    User["You"] -->|"la-boiste commands"| CLI
    ADE["ADE or terminal"] -->|"SSH"| SB

    subgraph Host["Your Mac (Host)"]
        CLI["CLI"]
        subgraph D["Daemon (one per environment)"]
            RP["Registry proxy"]
            AGG["MCP aggregator"]
            AF["SSH agent filter"]
        end
        MSB["msb<br/>network filter, secret substitution"]
        SSHA["Host SSH agent"]
        MCPVM["MCP servers<br/>(one MicroVM each)"]
        SB["Sandbox (MicroVM)<br/>agents, container engine"]
    end

    CLI -->|"starts"| D
    D -->|"creates, stops"| MSB
    MSB --- SB
    SB <-->|"one vsock channel"| D
    AF --> SSHA
    AGG --> MCPVM
    SB -->|"declared domains only"| MSB
    MSB --> Net["Internet"]
    RP -->|"registry credentials<br/>added on the Host"| Net
```

- La **CLI** lit `Boistefile.cue`, construit les images (BuildKit dans une MicroVM de construction) et démarre le démon.
- Le **démon** ne tourne que pendant que l'environnement tourne. Il démarre le sandbox par msb et porte l'unique canal
  vsock entre l'hôte et le sandbox. Ce n'est pas un service `launchd`.
- Le **sandbox** est une MicroVM avec l'agent, ses outils et, si vous le voulez, un moteur de conteneurs. Son réseau
  passe par msb, qui le filtre à l'extérieur.
- Le **proxy de registre** et l'**agrégateur MCP** tournent dans le démon. L'agrégateur présente tous vos serveurs MCP
  sur une seule URL dans le sandbox.
- L'**ADE** se connecte en SSH. Le fichier `ssh_config` que la CLI écrit dans le dossier d'état a un `ProxyCommand` qui
  appelle la CLI. La CLI ne modifie pas `~/.ssh`.

Pour le détail, voir [About the components and how they communicate](docs/architecture.md), et pour les raisons de
chaque choix [About the technical choices](docs/technical-choices.md).

## Fonctionnalités

| Fonctionnalité              | Ce qu'elle fait                                                                                                                                                                        |
| --------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Huit CLI d'agents           | Claude Code, Codex, Gemini CLI, Copilot CLI, Qwen Code, OpenCode, goose et auggie, dans un catalogue fermé. Voir la [référence du sandbox](docs/sandbox/reference.md#harness-catalog). |
| Trois formes d'image        | Une image gérée (Wolfi et mise : outils, paquets, shell, dotfiles), votre propre Dockerfile, ou une image existante.                                                                   |
| Réseau fermé                | Refus par défaut, avec une règle de domaine ou d'IP et un port facultatif. Le build a sa propre liste, séparée de celle du sandbox.                                                    |
| Substituts de secrets       | `secrets` et `sendTo` : la vraie valeur est ajoutée hors du sandbox.                                                                                                                   |
| Approbation par identifiant | `start`, `build` et `rebuild` demandent avant de lancer une commande ou un build. Les scripts passent `--allow-<id>`.                                                                  |
| `check`, `plan`, `lock`     | Vérifier le fichier et le poste, prévisualiser les changements, et enregistrer les clés d'hôte SSH des forges (`"auto"`) dans `Boistefile.lock`.                                       |
| Volumes                     | Seuls les volumes déclarés survivent à un rebuild. `la-boiste volume` les liste et les supprime.                                                                                       |
| ADE par SSH                 | `la-boiste ssh` et un `ssh_config` généré. Orca est vérifié, les autres ADE non. Voir [Platforms](docs/platforms.md#ade).                                                              |
| Signature des commits       | Signer les commits avec une clé de l'agent SSH de l'hôte. La clé n'entre jamais dans le sandbox.                                                                                       |
| Toolsets MCP                | Chaque serveur MCP dans sa propre MicroVM, derrière un agrégateur qui porte toutes les fonctions MCP.                                                                                  |
| Proxy de registre           | Le moteur de conteneurs tire les images par l'hôte, qui ajoute les identifiants.                                                                                                       |
| Bibliothèque d'aide         | `la-boiste.dev/boiste` : hôtes des forges et des agents, et fonctions `#use`. Voir ci-dessous.                                                                                         |

### La bibliothèque d'aide

La CLI embarque un paquet CUE, `la-boiste.dev/boiste`. Il a un champ par produit, une forge Git ou une CLI d'agent. Le
paquet est du CUE pur : il n'accède ni au réseau ni à l'hôte.

```cue
import (
	"list"
	"la-boiste.dev/boiste"
)

sandbox: {
	(boiste.claude.#use & {#state: volumes.claude}).out // installe Claude Code, garde son état
	allowOutbound: list.Concat([boiste.claude.outbounds, boiste.github.outbounds])
}
```

`boiste.<agent>.#use` installe la CLI de l'agent dans l'image gérée et garde sa connexion et son historique dans un
volume. Pour une image à vous (un Dockerfile ou une référence), passez `#install: false`. `boiste.<forge>.outbounds`
liste les hôtes d'une forge, et `knownHosts` ses clés d'hôte SSH. Un helper ouvre un accès réseau : lisez
`la-boiste plan` pour voir les règles finales. La liste complète est dans la
[Reference of the boiste library](docs/boiste-library.md).

## Alternatives

Deux projets font un travail proche. Ils ne visent pas le même besoin. Les faits ci-dessous viennent de leurs dépôts, au
22 décembre 2026.

|                     | **la boiste**                                                                   | [coop](https://github.com/trailofbits/coop)                                                     | [paddock](https://github.com/vakovalskii/paddock)                    |
| ------------------- | ------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| Licence             | MIT                                                                             | Apache-2.0                                                                                      | MIT                                                                  |
| Isolation           | MicroVM (msb), réseau fermé par défaut                                          | Une VM par projet (Lima sur macOS, Firecracker sur Linux)                                       | Un conteneur par utilisateur, `cap_drop: ALL`, pas d'Internet direct |
| Où ça tourne        | Votre Mac (Apple Silicon)                                                       | Votre poste (macOS ou Linux)                                                                    | Un serveur, utilisé depuis un navigateur                             |
| Connexion           | SSH depuis n'importe quel client, `la-boiste ssh`                               | `coop claude`, `coop codex`, `coop grok`                                                        | Interface web avec mot de passe et 2FA                               |
| Identifiants        | Substituts de secrets, proxy de registre, filtre d'agent SSH                    | Proxy facultatif qui garde les clés Anthropic et OpenAI sur l'hôte. Sinon, transmission directe | Un jeton de harness par utilisateur, sortie par une chaîne de proxys |
| Plusieurs personnes | Non                                                                             | Plusieurs VM, une par projet                                                                    | Oui                                                                  |
| Agents              | Claude Code, Codex, Gemini CLI, Copilot CLI, Qwen Code, OpenCode, goose, auggie | Claude Code, Codex, Grok Build                                                                  | Codex aujourd'hui, d'autres annoncés                                 |
| Serveurs MCP        | Une MicroVM chacun, un agrégateur                                               | Non documenté dans son README                                                                   | Outils intégrés (une CLI et un skill)                                |

Ce qu'ils font mieux :

- **coop** tourne aussi sur Linux (Firecracker), et ses VM sont jetables. Son proxy d'identifiants est facultatif et
  couvre les clés Anthropic et OpenAI.
- **paddock** sert plusieurs personnes depuis un serveur, avec une interface web, la 2FA et une chaîne de proxys pour
  les réseaux où les API d'IA sont bloquées.

La *boiste* apporte un réseau fermé par liste de domaines, les secrets de n'importe quel service HTTP sous forme de
substituts, l'approbation de chaque changement par identifiant, et des serveurs MCP dans leur propre MicroVM. En
échange, elle ne prend en charge que macOS sur Apple Silicon, et elle s'appuie sur msb, qui est en version 0.8.

## Pourquoi la boiste

J'utilise Orca, qui se connecte à ses remotes en SSH. La *boiste* garde ce modèle : l'agent tourne dans un sandbox, et
on s'y connecte comme sur un remote. La première version utilisait un conteneur Docker. Un conteneur partage le noyau du
Mac : une faille du noyau touche donc votre poste. Cette version utilise des MicroVM par msb, donc le sandbox a son
propre noyau. Le prix est la plateforme : Apple Silicon seulement, pour l'instant.

> [!IMPORTANT]
> Ce projet est en grande partie vibe-codé. J'y ai beaucoup travaillé et relu une bonne partie du code, mais il n'a pas
> l'épreuve du temps d'un logiciel écrit à la main. Traitez-le en conséquence : lisez le
> [modèle de sécurité](docs/security-model.md) et l'[état de vérification](docs/verification.md) avant de lui confier
> quoi que ce soit d'important.

## État du projet

La *boiste* est avant 1.0. La documentation décrit le produit tel qu'il est, et
[Verification status](docs/verification.md) dit quelles affirmations sont testées et lesquelles ne le sont pas. Les
limites connues sont dans [Platforms](docs/platforms.md#known-limits).

## Documentation

Toute la documentation est dans [docs/](docs/README.md), en anglais, classée selon [Diátaxis](https://diataxis.fr/).
Commencez par ces pages :

- **Tutoriel :** [Your first sandbox with Claude Code](docs/getting-started.md)
- **Guides pratiques :** [connecter un ADE](docs/sandbox/how-to-connect-an-ade.md),
  [autoriser un domaine](docs/sandbox/how-to-allow-a-domain.md),
  [signer des commits](docs/sandbox/how-to-sign-commits.md),
  [diagnostiquer](docs/cli/troubleshooting.md)
- **Référence :** [commandes de la CLI](docs/cli/commands.md),
  [bibliothèque boiste](docs/boiste-library.md),
  [sandbox](docs/sandbox/reference.md),
  [réseau](docs/sandbox/network-reference.md),
  [secrets](docs/sandbox/secrets.md),
  [plateformes](docs/platforms.md)
- **Explications :** [composants](docs/architecture.md),
  [modèle de sécurité](docs/security-model.md),
  [choix techniques](docs/technical-choices.md),
  [configuration](docs/configuration.md)

Les [exemples](examples/README.md) sont des fichiers `Boistefile.cue` complets, du
[démarrage rapide](examples/quickstart/README.md) à la [référence complète](examples/full-reference/README.md).

## Contribuer

Voir [CONTRIBUTING.md](CONTRIBUTING.md) pour l'environnement de développement, les tests et les conventions de commit,
le [code de conduite](CODE_OF_CONDUCT.md), et [SECURITY.md](SECURITY.md) pour signaler une vulnérabilité. Le découpage
du code est dans [Code layout](docs/code-layout.md).

## Licence

[MIT](LICENSE).

