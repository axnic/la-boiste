<!-- markdownlint-disable MD033 MD041 -->

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo.full.dark.png">
  <img src="docs/assets/logo.full.png" alt="la la-boiste" width="260">
</picture>
</p>

<p align="center"><strong>Des agents de code veillent dans une boîte scellée, où nul jeton ni clé ne dort. Franc de tribut, libre et local.</strong></p>

La *la-boiste* fait tourner Claude Code (ou un autre agent) dans un conteneur Docker. Vous vous y connectez en SSH depuis votre
terminal, votre IDE ou un orchestrateur. L'agent travaille dans le conteneur, et vos identifiants restent sur votre poste.

- **Pas de secrets dans le conteneur.** Aucun token cloud, de forge ou de tickets, aucune clé privée de votre poste.
  Les signatures de commit passent par l'agent SSH de votre poste, et la clé ne le quitte jamais.
- **Les outils passent par un seul point.** Vos serveurs MCP sont reliés à un vMCP, et l'agent ne voit qu'une URL.
- **Tout tourne sur votre poste.** Pas de service distant, pas de compte, pas de télémétrie.

> [!NOTE]
> Le projet est en préparation pour sa publication. Le dépôt n'est pas encore public.

## Démarrage rapide

Il faut Docker et [mise](https://mise.jdx.dev/) sur le poste. Puis, depuis un terminal :

```sh
git clone https://github.com/axnic/la-boiste ~/.local/share/la-boiste && cd ~/.local/share/la-boiste
mise trust
mise install
mise run build
mise run install
ssh la-boiste
```

- `git clone` récupère le dépôt dans `~/.local/share/la-boiste`, l'emplacement standard des données d'applications sous Linux et macOS. `cd` s'y place.
- `mise trust` autorise mise à lancer les tâches de ce dépôt. Sans cela, mise refuse.
- `mise install` installe les outils aux versions fixées dans `.mise.toml` (Go, gitleaks, bats, et le reste).
- `mise run build` compile les deux binaires : `bin/la-boiste`, qui gère la connexion SSH, et `bin/la-boiste-agent`, qui tourne
  dans le conteneur.
- `mise run install` prépare le poste : dossiers d'état, autorités de certificats (gRPC et SSH), certificat, identité
  git, puis construit l'image du conteneur. Il crée le lien `~/.local/bin/la-boiste` vers `bin/la-boiste`, qui met la commande sur le PATH. Il écrit l'alias `la-boiste` dans `~/.ssh/config.d/la-boiste` et ajoute
  `Include config.d/*` en tête de `~/.ssh/config` s'il manque. C'est la seule étape qui touche à votre configuration SSH.
  Elle peut être relancée.
- `ssh la-boiste` ouvre une session dans l'agent. Si la pile n'est pas démarrée, la commande la démarre avant de se
  connecter.

Le parcours pas à pas, avec ce qu'il faut vérifier à chaque étape, est dans le [tutoriel](docs/fr/tutorial/premier-demarrage.md).

## Ce que la *la-boiste* protège

L'agent est un programme comme un autre : il peut lire tout ce à quoi il a accès, et agir avec tout ce qu'on lui confie.
La *la-boiste* limite ce qu'il peut atteindre. Il couvre quatre risques.

| Risque                                                                                              | Ce que fait la *la-boiste*                                                                                                                                                                                                                                            |
| --------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Accéder au système de fichiers de votre poste                                                       | Le conteneur ne voit que les fichiers que la *la-boiste* lui monte : le certificat de l'autorité gRPC, la clé publique de l'autorité SSH, et un dossier partagé en lecture seule. Votre dossier personnel n'est pas monté, et les dépôts vivent dans un volume dédié. |
| Utiliser des identifiants que vous ne voudriez pas lui donner                                       | Aucune clé privée de votre poste n'est dans le conteneur, et il ne peut pas se connecter par mot de passe ni en root. Les tokens de registre ne sont visibles que du service qui les utilise. Les signatures passent par l'agent SSH de votre poste.               |
| Exploiter des services qui écoutent sur le localhost de votre poste                                 | Le conteneur ne peut pas joindre votre poste par `host.docker.internal` : une règle de pare-feu bloque cette adresse, et l'agent n'a pas les droits pour la retirer.                                                                                               |
| Agir à l'extérieur sans permission explicite (pousser des images, agir sur des clusters Kubernetes) | La *la-boiste* ne filtre pas le trafic sortant. L'agent peut agir avec tout identifiant que vous lui confiez, par exemple un serveur MCP que vous reliez. Ne reliez et ne fournissez que ce que vous voulez qu'il utilise.                                            |

Ce qui reste ouvert :

- **Internet et le réseau local.** Aucun filtrage de sortie : l'agent peut joindre n'importe quel service.
- **Les serveurs MCP.** Le vMCP n'a pas d'authentification, et la *la-boiste* ne filtre pas les outils. Tout processus du
  conteneur peut appeler les MCP reliés.
- **La signature.** Tant qu'une session est ouverte, l'agent peut demander une signature à l'agent SSH de votre poste.
  Gardez la confirmation de chaque signature activée dans cet agent.
- **Le démon Docker de l'agent.** L'agent lance ses conteneurs dans un démon Docker sans root, qui tourne avec des réglages de sécurité relâchés (`seccomp`, `apparmor`, `systempaths`). Le socket de l'hôte n'est jamais monté. Ses conteneurs n'atteignent pas l'adresse de votre poste, mais ils joignent Internet et le réseau local. Voir [le démon Docker](docs/fr/explanation/composants/docker.md).
- **Le noyau partagé.** Le conteneur n'est pas une machine virtuelle : une faille du noyau touche votre poste. BuildKit
  tourne avec `seccomp` et `apparmor` en `unconfined`, ce que BuildKit sans root demande pour créer ses espaces de noms.

Le détail et les décisions derrière sont dans [les explications](docs/fr/explanation/README.md). Les commandes sont décrites
dans la [référence du CLI](docs/fr/reference/cli-utilisateur.md), et `la-boiste --help` les liste.

## Alternatives

Deux projets font le même type de chose. Ils ne visent pas le même besoin.

|                         | **la *la-boiste***                                               | [coop](https://github.com/trailofbits/coop)                                      | [paddock](https://github.com/vakovalskii/paddock)                        |
| ----------------------- | ------------------------------------------------------------- | -------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| Licence                 | MIT                                                           | Apache-2.0                                                                       | MIT                                                                      |
| Isolation               | Conteneur, noyau partagé                                      | Machine virtuelle par projet                                                     | Conteneur par utilisateur, `cap_drop: ALL`                               |
| Où tourne l'agent       | Votre poste                                                   | Votre poste (VM)                                                                 | Un serveur (VPS), accès par navigateur                                   |
| Comment on s'y connecte | SSH, depuis n'importe quel client                             | CLI `coop claude` ou `coop codex`                                                | Interface web, mot de passe et 2FA                                       |
| Identifiants            | Aucun dans le conteneur ; signatures via l'agent SSH du poste | Transmission directe optionnelle, ou proxy qui garde les identifiants sur l'hôte | Token du harness par utilisateur, sortie réseau par une chaîne de proxys |
| Plusieurs personnes     | Non                                                           | Non                                                                              | Oui                                                                      |
| Agents                  | Claude Code par défaut                                        | Claude Code, Codex, Grok Build                                                   | Codex aujourd'hui, d'autres prévus                                       |
| Serveurs MCP            | Reliés à un vMCP, lancés par vous                             | Selon la VM                                                                      | Outils intégrés (CLI et skill)                                           |

Ce que coop fait mieux : une VM isole le noyau, donc une faille du conteneur ne touche pas le poste. Ce que paddock fait
mieux : il sert plusieurs personnes depuis un serveur, avec un navigateur et une chaîne de proxys pour les API bloquées.

### Pourquoi la *la-boiste*

J'utilise Orca, qui se connecte à ses remotes en SSH. La *la-boiste* reprend ce modèle : l'agent tourne dans un conteneur, et on
s'y connecte comme sur un remote. Je n'avais pas de gestionnaire de VM sur mon Mac, mais Docker était déjà installé, et je
n'avais pas envie d'en ajouter un second. D'où le conteneur plutôt que la VM. Le prix est un isolement plus faible que
celui de coop.

Ce projet est en grande partie vibe-codé. J'y ai beaucoup travaillé et relu une bonne partie du code, mais il n'a pas
l'épreuve du temps d'un logiciel écrit à la main. Traitez-le en conséquence.

## Documentation

Toute la documentation est en français, classée selon [Diátaxis](https://diataxis.fr/) : [docs/fr](docs/fr/README.md).

- [Tutoriel : premier démarrage](docs/fr/tutorial/premier-demarrage.md)
- [Guides pratiques](docs/fr/how-to/README.md) : MCP, registres, dotfiles, relais de ports, mise à jour, diagnostic
- [Référence](docs/fr/reference/README.md) : commandes, fichiers d'état, compose, réseau et télémétrie, interface
- [Explications](docs/fr/explanation/README.md) : architecture et fonctionnement

## Contribuer

Voir [CONTRIBUTING.md](CONTRIBUTING.md), le [code de conduite](CODE_OF_CONDUCT.md) et la [politique de sécurité](SECURITY.md).

## Licence

[MIT](LICENSE).
