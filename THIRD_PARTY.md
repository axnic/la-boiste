# Logiciels tiers

Ce fichier liste les logiciels tiers dont boiste dépend ou qu'il embarque, avec leur licence, pour permettre de vérifier la conformité des licences.

Le projet boiste lui-même est sous licence MIT (voir `LICENSE`).

Important : l'image `agent-sandbox` (et les autres images du `compose.yaml`) est construite par l'utilisateur sur sa propre machine. Ce dépôt ne distribue aucune image ni aucun binaire tiers : il ne contient que les instructions pour les récupérer. Les obligations de redistribution (si vous publiez une image construite) incombent à celui qui la publie.

Les mentions « (à vérifier) » signalent une licence qui n'a pas pu être confirmée à partir d'un fichier du dépôt ou du cache de modules.

## 1. Modules Go

Source : `go.mod` et `go.sum`, licences lues dans le cache de modules (`go env GOMODCACHE`). Ces modules sont compilés dans les binaires `boiste` et `boiste-agent`.

| Module                            | Version | Type                     | Licence      | Source                               |
| --------------------------------- | ------- | ------------------------ | ------------ | ------------------------------------ |
| `github.com/alecthomas/kong`      | v1.17.0 | direct                   | MIT          | <https://github.com/alecthomas/kong>   |
| `golang.org/x/sys`                | v0.47.0 | direct                   | BSD-3-Clause | <https://pkg.go.dev/golang.org/x/sys>  |
| `github.com/alecthomas/assert/v2` | v2.11.0 | test uniquement (go.sum) | MIT          | <https://github.com/alecthomas/assert> |
| `github.com/alecthomas/repr`      | v0.5.2  | test uniquement (go.sum) | MIT          | <https://github.com/alecthomas/repr>   |
| `github.com/hexops/gotextdiff`    | v1.0.3  | test uniquement (go.sum) | BSD-3-Clause | <https://github.com/hexops/gotextdiff> |

Notes :

- Dépendances indirectes : `go list -m all` ne liste que les cinq modules ci-dessus. `assert/v2`, `repr` et `gotextdiff` sont tirés par les dépendances de test de `kong` et ne sont pas liés dans les binaires livrés.
- Les licences ont été identifiées d'après l'en-tête des fichiers `COPYING` / `LICENSE` du cache de modules (MIT pour les modules `alecthomas`, texte BSD « The Go Authors » pour `golang.org/x/sys` et `hexops/gotextdiff`). Le numéro de clause BSD (3) est déduit du texte standard de Go (à vérifier pour `gotextdiff`, dont seul le début du fichier a été lu).
- La chaîne de compilation Go (image `golang`, licence BSD-3-Clause) est listée en section 2.

## 2. Images et logiciels de l'image

### 2.1 Images de base et services (compose)

| Logiciel                                      | Où                                                                    | Version                        | Licence                                                                                                             | Amont                                                            |
| --------------------------------------------- | --------------------------------------------------------------------- | ------------------------------ | ------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| Debian trixie-slim                            | base de `agent-sandbox`                                               | trixie-slim (digest épinglé)   | Licences multiples par paquet (principalement GPL, LGPL, BSD, MIT) ; voir `/usr/share/doc/*/copyright` dans l'image | <https://www.debian.org/legal/licenses/>                           |
| Debian trixie (slim, datée)                   | base de `guard`                                                       | trixie-20261104-slim           | idem                                                                                                                | <https://www.debian.org/legal/licenses/>                           |
| Debian bookworm-slim                          | base de `vmcp`                                                        | bookworm-slim (digest épinglé) | idem                                                                                                                | <https://www.debian.org/legal/licenses/>                           |
| Image Go `golang`                             | étape de build (`agent-sandbox` 1.26.12-trixie, `vmcp` 1.27-bookworm) | voir Dockerfile                | BSD-3-Clause (Go) ; l'image contient aussi des paquets Debian                                                       | <https://github.com/docker-library/golang,> <https://go.dev/LICENSE> |
| zot (`ghcr.io/project-zot/zot`)               | service de registre, `compose.yaml`                                   | v2.1.23                        | Apache-2.0                                                                                                          | <https://github.com/project-zot/zot>                               |
| BuildKit (`moby/buildkit`, variante rootless) | service de build, `compose.yaml`                                      | v0.35.1                        | Apache-2.0                                                                                                          | <https://github.com/moby/buildkit>                                 |
| ToolHive `thv` (stacklok/toolhive)            | binaire du `vmcp`, compilé depuis le module                           | v0.68.0                        | Apache-2.0                                                                                                          | <https://github.com/stacklok/toolhive>                             |
| iptables                                      | installé dans `guard` (apt)                                           | version de Debian trixie       | GPL-2.0-or-later                                                                                                    | <https://www.netfilter.org/>                                       |

### 2.2 Paquets installés dans `agent-sandbox` (apt)

Installés depuis les dépôts Debian (sauf mention) ; chacun garde sa licence d'origine.

| Paquet                                     | Licence                                                        | Amont                                          |
| ------------------------------------------ | -------------------------------------------------------------- | ---------------------------------------------- |
| openssh-server                             | BSD (OpenSSH, mélange de licences permissives)                 | <https://www.openssh.com/>                       |
| git                                        | GPL-2.0-only                                                   | <https://git-scm.com/>                           |
| curl                                       | curl (style MIT/X)                                             | <https://curl.se/docs/copyright.html>            |
| ca-certificates                            | MPL-2.0 (bundle Mozilla) et GPL-2.0-or-later (scripts Debian)  | <https://tracker.debian.org/pkg/ca-certificates> |
| gnupg                                      | GPL-3.0-or-later                                               | <https://gnupg.org/>                             |
| unzip                                      | Info-ZIP (BSD-like)                                            | <https://infozip.sourceforge.net/>               |
| xz-utils                                   | 0BSD / GPL-2.0-or-later / LGPL-2.1-or-later selon les fichiers | <https://tukaani.org/xz/>                        |
| procps                                     | GPL-2.0-or-later / LGPL-2.1-or-later                           | <https://gitlab.com/procps-ng/procps>            |
| less                                       | GPL-3.0-or-later ou licence « less »                           | <https://www.greenwoodsoftware.com/less/>        |
| jq                                         | MIT                                                            | <https://github.com/jqlang/jq>                   |
| libatomic1                                 | GPL-3.0-or-later avec exception GCC Runtime Library            | <https://gcc.gnu.org/>                           |
| perl                                       | Artistic-1.0 ou GPL-1.0-or-later                               | <https://dev.perl.org/licenses/>                 |
| zsh                                        | MIT-like (licence zsh)                                         | <https://www.zsh.org/>                           |
| docker-ce-cli (dépôt apt de Docker)        | Apache-2.0                                                     | <https://github.com/docker/cli>                  |
| docker-buildx-plugin (dépôt apt de Docker) | Apache-2.0                                                     | <https://github.com/docker/buildx>               |

Les licences des paquets Debian ci-dessus sont données de mémoire, sans vérification dans l'image (à vérifier si un audit formel est nécessaire ; la source de vérité est `/usr/share/doc/<paquet>/copyright` dans l'image construite).

### 2.3 Outils installés par mise dans `agent-sandbox`

Installés à la construction par `mise install` (versions « latest » sauf mention) ; les licences sont celles des projets amont, de mémoire.

| Outil                        | Version                               | Licence                                                                                                                             | Amont                                            |
| ---------------------------- | ------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------ |
| mise                         | v2026.11.8 (épinglée, `MISE_VERSION`) | MIT                                                                                                                                 | <https://github.com/jdx/mise>                      |
| Claude Code (`claude`)       | 2.1.341 (épinglée, `CLAUDE_VERSION`)  | Propriétaire, Anthropic (voir ci-dessous)                                                                                           | <https://www.anthropic.com/legal/commercial-terms> |
| Node.js (`node`)             | 26.15.0 (épinglée, `NODE_VERSION`)    | MIT (avec composants tiers sous licences permissives)                                                                               | <https://github.com/nodejs/node>                   |
| fzf                          | 0.75.0 (épinglée, `FZF_VERSION`)      | MIT                                                                                                                                 | <https://github.com/junegunn/fzf>                  |
| kubectl                      | 1.37.4 (épinglée, `KUBECTL_VERSION`)  | Apache-2.0                                                                                                                          | <https://github.com/kubernetes/kubernetes>         |
| gitleaks                     | 8.30.1 (épinglée, `GITLEAKS_VERSION`) | MIT                                                                                                                                 | <https://github.com/gitleaks/gitleaks>             |
| rtk                          | 1.3.0 (épinglée, `RTK_VERSION`)       | Apache-2.0 (dépôt `rtk-ai/rtk`, résolu par mise : `aqua:rtk-ai/rtk`) ; la licence Apache-2.0 impose de joindre le texte et les avis | <https://github.com/rtk-ai/rtk>                    |
| crane (go-containerregistry) | 0.22.1 (épinglée, `CRANE_VERSION`)    | Apache-2.0                                                                                                                          | <https://github.com/google/go-containerregistry>   |
| helm                         | 4.3.3 (épinglée, `HELM_VERSION`)      | Apache-2.0                                                                                                                          | <https://github.com/helm/helm>                     |

#### Claude Code

Claude Code est un logiciel propriétaire d'Anthropic, soumis aux conditions commerciales ou aux conditions d'utilisation d'Anthropic. Il est installé dans l'image au moment de sa construction par l'utilisateur, mais il n'est pas redistribué par ce dépôt : la licence MIT du projet ne couvre pas Claude Code, et aucun de ses fichiers n'est versionné ici. Quiconque construit l'image est lié par les conditions d'Anthropic pour son usage. Redistribuer une image contenant Claude Code demande d'abord de vérifier ces conditions.

## 3. Skills

Aucun skill n'est versionné ni embarqué dans l'image. `.gitignore` exclut `skills/`, et aucun fichier suivi par git n'en contient. Les répertoires locaux de skills (`agent/skills/`, `.claude/skills/`) restent sur la machine de développement et ne sont pas redistribués.

- Skills Go de samber (`golang-*`, dépôt <https://github.com/samber/cc-skills-golang>) : licence MIT, vérifiée sur le dépôt amont (fichier `LICENSE`, champ `license: MIT` de chaque `SKILL.md`). Non redistribués.
- Skill Diataxis : licence MIT à la date de la dernière vérification (copyright 2025 Josh Thomas). Le fichier `LICENSE` local n'est plus présent, et le skill n'est pas redistribué.
- Skill `gitsym-commit` : retiré de l'image. Le format des messages est décrit dans `CONTRIBUTING.md`.

## 4. Récapitulatif des points à vérifier

- Clause BSD exacte de `hexops/gotextdiff`.
- Licences des paquets Debian : à relire dans l'image construite.
