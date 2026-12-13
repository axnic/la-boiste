# Tests end-to-end de boiste

## 1. À quoi servent ces tests

La suite reprend boiste comme sur une machine neuve : elle installe l'agent-sandbox dans un dossier isolé, la démarre avec
deux serveurs MCP de test, puis vérifie une à une les fonctionnalités que l'utilisateur utilise, depuis l'hôte ou
depuis l'agent-sandbox. Elle prouve que les pièces tiennent ensemble : le binaire, Docker, le vMCP, ssh, le superviseur, zot, BuildKit.

Elle ne remplace pas `go test ./...`, qui teste la logique seule. Elle ne se connecte à aucun compte réel (GitLab,
un service externe (git, Atlassian), un registry distant, gcloud, l'agent SSH de l'hôte). Quand une fonctionnalité en dépend, la suite la teste
avec un remplacement de test ; quand ce n'est pas possible, la ligne le dit dans la section 2.

Le projet a deux binaires : `boiste` (hôte) et `boiste-agent` (dans l'agent-sandbox). Les specs appellent `boiste-agent`
dans l'agent-sandbox (045, 050) et `boiste` (le binaire hôte de la copie, `E2E_BOISTE`) sur l'hôte.

La suite est isolée d'une installation live : elle tourne dans son propre projet compose, sur son propre port ssh et dans
ses propres dossiers. Elle peut donc tourner à côté d'une installation live, qu'elle ne touche pas (voir section 3).

## 2. Qu'est-ce qu'ils testent exactement

Chaque ligne est une promesse faite à l'utilisateur. L'identifiant (F02 à F47) n'a de sens que dans ce tableau ; le relais de ports n'en a pas (`-`). Statuts : `couvert` (la suite le vérifie, et il passe), `hors suite` (raison donnée).

### Installation et configuration

| ID  | Fonctionnalité         | Promesse testée                                                                                                                              | Spec                                                                  | Statut             |
| --- | ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------- | ------------------ |
| F02 | install                | `mise run install` crée les dossiers d'état, le dossier vMCP en 0700, un `mcp.json` vide en 0600 et écrit l'identité git                     | `010-install`                                                         | couvert            |
| F03 | install ssh            | `mise run install` écrit le bloc `~/.ssh/config.d/boiste` (ProxyCommand `boiste ssh`, ControlPersist)                                        | `010-install`                                                         | couvert            |
| F47 | ssh:config             | `ssh:config` écrase le bloc `config.d/boiste` et ajoute `Include config.d/*` en tête de `~/.ssh/config` une seule fois                       | `010-install`                                                         | couvert            |
| F48 | dotfiles privés en ssh | le build de l'image clone `DOTFILES_REPO` en ssh par l'agent ssh transmis (`build.ssh`), sans clé dans l'image ; sans agent, le build échoue | `087-dotfiles-ssh` (dépôt de test `E2E_DOTFILES_SSH_REPO`, non lancé) | couvert, non lancé |

### MCP : liens, configuration et vMCP

| ID  | Fonctionnalité                      | Promesse testée                                                                                                | Spec                                 | Statut                                                                                                               |
| --- | ----------------------------------- | -------------------------------------------------------------------------------------------------------------- | ------------------------------------ | -------------------------------------------------------------------------------------------------------------------- |
| F20 | mcp add                             | `mcp add` relie une URL au vMCP ; un nom invalide ou une URL avec identifiants est refusé, et rien n'est écrit | `020-mcp-config`                     | couvert                                                                                                              |
| F21 | mcp remove                          | `mcp remove` retire un backend et redémarre le vMCP ; retirer le dernier backend arrête le vMCP                | `020-mcp-config`, `095-mcp-vide`     | couvert                                                                                                              |
| F22 | validation thv                      | `vmcp.yaml` est validé par `thv` avant écriture ; un refus n'écrit rien                                        | hors suite                           | `internal/stack/validate_integration_test.go` (tag `integration`) : `thv` accepte les URL que `internal/mcp` accepte |
| F23 | fichiers de config                  | `mcp.json` et `vmcp.yaml` sont en 0600 ; le `vmcp.yaml` précédent est gardé en `.bak`                          | `020-mcp-config`                     | couvert                                                                                                              |
| F24 | entrées désactivées et stdio        | une entrée `disabled` ou stdio n'est pas reliée au vMCP, et la sortie le dit                                   | `020-mcp-config`                     | couvert                                                                                                              |
| F26 | mcp list                            | `mcp list` liste les entrées, leur état et le bilan, sans rien demander                                        | `020-mcp-config`                     | couvert                                                                                                              |
| F28 | vMCP dans l'agent-sandbox seulement | le vMCP n'a aucun port publié ; l'agent-sandbox le joint sur `http://vmcp:4483/mcp`                            | `030-sandbox-up`, `040-mcp-backends` | couvert                                                                                                              |
| F29 | état des backends                   | le superviseur lit l'état donné par le vMCP : mcp-echo `healthy`, mcp-flaky `unhealthy`                        | `040-mcp-backends`                   | couvert                                                                                                              |
| F30 | pas de relance                      | boiste ne redémarre jamais un backend défaillant, même quand le superviseur fait un tour                       | `040-mcp-backends`                   | couvert                                                                                                              |

### Démarrage et arrêt de l'agent-sandbox

| ID  | Fonctionnalité      | Promesse testée                                                                                | Spec                        | Statut  |
| --- | ------------------- | ---------------------------------------------------------------------------------------------- | --------------------------- | ------- |
| F05 | up                  | `up` construit, démarre l'agent-sandbox et le vMCP, et l'agent-sandbox devient healthy         | `030-sandbox-up`            | couvert |
| F06 | down                | `down` arrête l'agent-sandbox et le vMCP, puis tue le superviseur ; l'agent-sandbox est arrêté | `090-down`                  | couvert |
| F07 | upgrade             | `mise run upgrade` recompile les binaires, reconstruit l'image, et recrée l'agent-sandbox      | `085-upgrade`               | couvert |
| F08 | réveil à froid      | `ssh boiste` démarre un agent-sandbox arrêté, puis ouvre la session                            | `060-reveil`                | couvert |
| F09 | réveils concurrents | trois `ssh` simultanés à froid ne démarrent l'agent-sandbox qu'une fois                        | `060-reveil`                | couvert |
| F45 | volumes persistants | `down` garde les volumes ; l'identité de l'hôte ssh et la config git de l'agent survivent à un arrêt et une recréation | `090-down`, `055-identite-git` | couvert |

### Superviseur et activité

| ID  | Fonctionnalité                   | Promesse testée                                                                                                                                                                                   | Spec              | Statut  |
| --- | -------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------- | ------- |
| F13 | signaux d'activité               | une session ssh ouverte garde l'agent-sandbox debout au-delà de la limite d'inactivité                                                                                                            | `068-inactivite`  | couvert |
| F14 | arrêt à l'inactivité             | sans activité pendant `BOISTE_IDLE_MINUTES`, agent-sandbox et vMCP sont arrêtés et le superviseur sort. Le code de sortie 10 est un test unitaire (il n'est pas visible d'un superviseur détaché) | `068-inactivite`  | couvert |
| F15 | arrêt quand l'agent-sandbox sort | le superviseur sort avec le code 0 quand le conteneur agent-sandbox n'est plus running                                                                                                            | `065-superviseur` | couvert |

### Relais de ports

Toutes les 5 s, le superviseur relaie vers 127.0.0.1 de l'hôte les listeners de l'agent-sandbox sur 127.0.0.1 lancés par l'agent.

| ID  | Fonctionnalité       | Promesse testée                                                                                                                                                                                                                | Spec             | Statut              |
| --- | -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------- | ------------------- |
| -   | relais d'un listener | un listener de l'agent-sandbox sur 127.0.0.1 est relayé : l'hôte le joint en moins de 15 s                                                                                                                                     | `067-relais`     | couvert             |
| -   | listener 0.0.0.0     | un listener sur 0.0.0.0 n'est pas relayé, même après trois tours                                                                                                                                                               | `067-relais`     | couvert             |
| -   | runtime d'un client  | un processus lancé depuis un dossier que `BOISTE_RELAY_IGNORE_EXE` désigne n'est pas relayé (la suite écrit un `compose.override.yaml` de test)                                                                                | `067-relais`     | couvert             |
| -   | port 22              | le port 22 n'est jamais relayé. Garde-fou seulement : l'agent ne peut pas écouter sur 22, le test vérifie donc seulement que le journal ne le nomme pas                                                                        | `067-relais`     | couvert (garde-fou) |
| -   | port pris sur l'hôte | un port déjà pris sur l'hôte est refusé ; l'hôte garde son listener et « non relayé » n'est journalisé qu'une fois                                                                                                             | `067-relais`     | couvert             |
| -   | listener disparu     | un listener qui disparaît libère le port de l'hôte en moins de 15 s, et le journal dit « relais arrêté »                                                                                                                       | `067-relais`     | couvert             |
| -   | tunnel               | le tunnel répond sur `forward.sock`                                                                                                                                                                                            | `067-relais`     | couvert             |
| -   | pas de maintien      | un port relayé ne tient pas l'agent-sandbox debout ; à l'arrêt pour inactivité le port de l'hôte est libéré, `forward.sock` disparaît, le journal dit « relais fermé » (ou « relais arrêté ») et jamais « relais : fermeture » | `068-inactivite` | couvert             |

### État et diagnostic

| ID  | Fonctionnalité         | Promesse testée                                                                                                                    | Spec                 | Statut  |
| --- | ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------- | -------------------- | ------- |
| F17 | status                 | `status` affiche le superviseur, le vMCP, les backends, l'agent-sandbox, les sessions ssh ; il sort en erreur si un backend est KO | `045-sandbox-outils` | couvert |
| F19 | status (agent-sandbox) | `boiste-agent status` dans l'agent-sandbox donne l'état du vMCP, vu de l'intérieur                                                 | `045-sandbox-outils` | couvert |
| F34 | motd                   | la bannière de connexion affiche l'état rapporté par l'boiste-agent (vMCP, registre, BuildKit, agent ssh), le disque et la charge  | `045-sandbox-outils` | couvert |

### Sécurité, réseau et identité de l'agent-sandbox

| ID  | Fonctionnalité        | Promesse testée                                                                                                                           | Spec                       | Statut  |
| --- | --------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- | -------------------------- | ------- |
| F31 | garde réseau          | l'agent-sandbox n'a pas `NET_ADMIN` ; la règle REJECT vers le loopback de l'hôte est en place ; ssh n'est publié que sur 127.0.0.1        | `030-sandbox-up`           | couvert |
| F32 | sshd                  | sshd n'accepte que le certificat de la CA SSH, entre sous `agent`, transmet l'agent ssh, et garde la même clé d'hôte après un redémarrage | `050-ssh`, `055-identite-git` | couvert |
| F46 | durcissement          | l'agent-sandbox a `cap_drop: ALL`, `no-new-privileges`, et aucun dépôt ni scratch monté                                                   | `030-sandbox-up`           | couvert |
| F33 | config git persistante | la config git réglée par l'utilisateur (`git config`) survit à la recréation ; aucune clé de signature n'est configurée | `055-identite-git`            | couvert |
| F35 | profil géré           | le profil est dans l'image, sous `/etc/claude-code`, et appartient à root                                                                 | `045-sandbox-outils`       | couvert |

### Registry, credentials et BuildKit

| ID  | Fonctionnalité              | Promesse testée                                                                                                                                                                                                                   | Spec              | Statut  |
| --- | --------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------- | ------- |
| F37 | zot                         | `registry:5000` répond dans l'agent-sandbox, et zot n'a aucun port publié                                                                                                                                                         | `070-registry`    | couvert |
| F38 | registry list, add, remove  | un préfixe ajouté entre dans la config et dans zot ; un préfixe retiré disparaît des deux ; un joker (`*`) est refusé. Un hôte non déclaré reste accessible en anonyme : seul son token est réservé aux hôtes déclarés (voir F41) | `070-registry`    | couvert |
| F43 | isolation des tokens        | le dossier des tokens n'est monté que dans `registry`, en lecture seule ; l'agent-sandbox ne le voit pas                                                                                                                          | `070-registry`    | couvert |
| F40 | registry refresh            | `registry refresh` (sans argument, ou un hôte) écrit les tokens (gcloud de test) ; un échec garde l'ancien token ; un hôte inconnu est refusé ; la valeur n'est jamais affichée                                                   | `075-credentials` | couvert |
| F41 | registry add --creds static | le PAT se lit sur stdin, jamais en argument ; un jeton vide n'écrit rien ; il est rangé hors du dépôt en 0600 et n'est jamais affiché                                                                                             | `075-credentials` | couvert |
| F42 | registry status             | `registry status` donne module, santé et date par hôte, sans la valeur                                                                                                                                                            | `075-credentials` | couvert |
| F44 | BuildKit                    | un build via `docker buildx` (driver remote) réussit dans l'agent-sandbox, sans push ; un push vers zot est refusé                                                                                                                | `080-buildkit`    | couvert |

### Ce que la suite ne teste pas

- **F40, F41, F42** : le gcloud de la suite est un faux (`GCLOUD_BIN`). Aucun token réel n'est demandé à GCR.
- **F37, un pull réel** : zot tourne, mais sans tokens réels aucun pull d'image privée n'est tenté.
- **F33, config git persistante** : la suite règle un alias et un nom dans la config git de l'agent-sandbox, la recrée, et vérifie que les valeurs sont là.
- **Relais, port 22** : l'agent ne peut pas écouter sur 22. Le test ne peut que vérifier l'absence de la ligne dans le journal.
- **Relais, runtime d'un client** : le test suppose que `/usr/bin/perl` est copiable dans l'agent-sandbox.
- **Relais, délais** : les « moins de 15 s » sont vérifiés par le run complet.
- Les services externes (Atlassian, un proxy d'accès) ne sont pas dans la CLI : ils viennent de MCP que l'utilisateur relie lui-même.

## 3. Comment le lancer

```sh
mise run test:e2e                                     # toute la suite, depuis la racine du dépôt
tests/e2e/run.sh                                      # la même chose, sans mise
E2E_SPEC=$PWD/tests/e2e/specs/040-mcp-backends.bats tests/e2e/run.sh   # un fichier : il suppose ses dépendances passées
E2E_SPEC=$PWD/tests/e2e/specs/065-superviseur.bats E2E_FILTER='agent-sandbox arrêté' bash tests/e2e/run.sh   # un test
E2E_KEEP=1 mise run test:e2e                          # garde le dossier temporaire même après un succès
E2E_CHECK_LIVE=0 tests/e2e/run.sh                     # sans la détection de l'installation live (voir plus bas)
```

**Cibler un fichier ou un test.**

| Variable     | Effet                                                                                                                                             |
| ------------ | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `E2E_SPEC`   | Chemin absolu d'un fichier `.bats` existant : seul ce fichier est lancé. Sinon `run.sh` sort avec le code 2.                                      |
| `E2E_FILTER` | Expression régulière sur le nom du test, passée à `bats --filter`. Elle s'applique au fichier de `E2E_SPEC`, ou à tous les specs sans `E2E_SPEC`. |

**Autres variables.**

| Variable         | Effet                                                                                                                                                                                                                                 |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `E2E_CHECK_LIVE` | `1` par défaut. À `0`, `run.sh` saute seulement la détection de l'installation live et la comparaison des conteneurs et volumes avant et après (voir « Isolation »). Les refus sur le nom du projet, le port et les dossiers restent. |
| `E2E_KEEP`       | `1` garde le dossier temporaire même après un succès (il est gardé après un échec dans tous les cas).                                                                                                                                 |
| `E2E_SSH_PORT`   | Impose le port ssh du run au lieu d'un port libre tiré au hasard. Il doit être libre, et différent de 2222.                                                                                                                           |

**La suite complète dure environ 14 minutes** (105 tests) : on la lance pour une release ou un gros changement. Pour vérifier un changement, on cible le spec ou le test concerné, ou le lot `E2E_SET=quick` (59 tests, environ 2 min 40 : les specs qui ne redémarrent pas la sandbox ; `lifecycle` prend le reste). `E2E_FILES` garde la priorité sur `E2E_SET`.

**Prérequis.** Le démon Docker tourne, et le réseau sert à tirer les images de base (`alpine:3.22`, zot, BuildKit,
`debian` pour le garde). `bats` est épinglé dans `.mise.toml` ; `go` et `bats` viennent de mise et sont résolus avant
le passage au HOME isolé ; `jq` est celui du système (`/usr/bin/jq`) ; `rsync`, `perl` et `ssh-agent` sont sur l'hôte. Le run isolé n'utilise pas les shims mise : leur configuration et leur confiance ne se trouvent pas sous le HOME
temporaire.

**Durée.** Un run complet de 105 tests dure environ 820 s. Les plus longs (`bats --timing`, `run.sh` affiche aussi le
temps de chaque phase) : la session et l'attente d'arrêt du test d'inactivité (environ 80 s et 66 s, la limite est d'une
minute), les attentes de backend `flaky` dans les specs de statut (environ 60 s chacune), et les redémarrages de la sandbox
(de 30 à 100 s chacun, répétés dans plusieurs specs). Le build est en cache : il ne coûte presque rien.

**Isolation : la suite tourne à côté d'une installation live.** `run.sh` ne démarre, n'arrête et ne lit rien de l'installation live.

- **Projet compose propre.** Le projet s'appelle `boiste-e2e-<pid>` : conteneurs, réseau, volumes nommés (`claude-home`,
  `agent-work`, `ssh-hostkeys`, `registry-data`, `buildkit-cache`) et images construites portent ce nom, donc rien n'est
  partagé avec le projet live `boiste`. `compose.yaml` lit `BOISTE_PROJECT` (nom du projet et du réseau) ; `run.sh` le
  définit avec `COMPOSE_PROJECT_NAME`, et tous les appels compose des helpers passent `-p`. Avant de démarrer, `run.sh` fait
  résoudre `docker compose config` et refuse si le nom du projet, le nom du réseau ou le port publié ne sont pas ceux du run.
  L'image de validation du vMCP porte aussi un nom propre (`BOISTE_VMCP_IMAGE`) : le tag du live n'est pas retiré.
- **Port ssh éphémère.** `run.sh` tire un port libre sur 127.0.0.1 (jamais 2222, ni 47000 à 47010 que le relais utilise) et le passe
  à `compose.yaml` par `BOISTE_SSH_PORT`. Le bloc ssh écrit par `mise run install`, `boiste ssh` et les helpers le suivent.
- **Dossiers propres.** `HOME`, `XDG_CONFIG_HOME`, `XDG_STATE_HOME`, `BOISTE_STATE`, `BOISTE_MCP_CONFIG`, `BOISTE_CONFIG`,
  `BOISTE_ZOT_DIR`, `BOISTE_CREDS_DIR` et `BOISTE_ROOT` pointent dans un dossier temporaire `/tmp/boiste-e2e.*`. Le dépôt
  y est copié (sans `.git`, `bin/`, `.env`). `~/.config/boiste`, `~/.local/state/boiste` et `~/.ssh` ne sont ni lus
  ni écrits ; `run.sh` refuse de démarrer si l'un de ces chemins est dans un dossier de l'installation réelle (ou des variables
  `BOISTE_*` de votre shell). L'agent ssh est un agent de test avec une clé générée pour le run, et `run.sh` exporte une
  identité git de test (`GIT_USER_NAME`, `GIT_USER_EMAIL`). Seuls `~/.docker` (greffons buildx, lecture) et les caches Go sont lus
  ou écrits dans le vrai `$HOME`.
- **Nettoyage.** Un `trap` sur la sortie, `INT` et `TERM` lance `boiste down` (état du run), puis
  `docker compose -p boiste-e2e-<pid> down -v --remove-orphans --rmi local`, retire le tag de l'image vMCP du run, arrête l'agent
  ssh de test et supprime le dossier temporaire (gardé après un échec ou avec `E2E_KEEP=1`). Aucun appel compose sans `-p`.
- **Garde `E2E_CHECK_LIVE`** (actif par défaut). `run.sh` refuse de démarrer si le nom du projet est celui d'une installation live
  (`boiste`, ou les valeurs de `BOISTE_PROJECT` et `COMPOSE_PROJECT_NAME` de votre shell), si le port choisi est déjà en écoute
  ou est 2222, ou si un dossier du run est sous les dossiers réels. Ces trois refus ne se désactivent pas. Tant que `E2E_CHECK_LIVE` n'est pas
  `0`, il liste aussi (`docker ps`, lecture seule) les projets live détectés, dit qu'il ne les touchera pas, puis compare à la fin les
  conteneurs et volumes hors du projet du run : toute différence fait échouer le run.

Les ports 47001 à 47006 du relais sont ceux de l'hôte : `host_port_free` échoue si l'un est déjà pris.

**Une remise à zéro à la main**, si un run a été tué par `SIGKILL` : `docker compose -p boiste-e2e-<pid> down -v` (le nom est affiché au
début du run et dans `docker ps`). Jamais `-p boiste`.

**Dépendances entre specs.** Un spec lancé seul suppose l'état laissé par ceux dont il dépend.

| Spec                                                                          | Dépend de                                                                                                         |
| ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| `010-install`                                                                 | rien : tous les autres en dépendent (binaire, bloc ssh)                                                           |
| `020-mcp-config`                                                              | `010` ; il relie les serveurs de test `echo` et `flaky`                                                           |
| `030-sandbox-up`                                                              | `010`                                                                                                             |
| `040-mcp-backends`, `095-mcp-vide`                                            | `020` (`echo`, `flaky`) ; `040` aussi `030`                                                                       |
| `045-sandbox-outils`, `065-superviseur`                                       | `030` ; ils lisent aussi `echo` et `flaky`, donc `020`                                                            |
| `055-identite-git`, `060-reveil`                                                 | `030`                                                                                                             |
| `067-relais`, `068-inactivite`, `070-registry`, `080-buildkit`, `085-upgrade` | `010` seulement : ils démarrent eux-mêmes l'agent-sandbox (`ensure_sandbox_up`) ou, pour `085`, la reconstruisent |

Dans un spec, les tests suivants lisent le rapport écrit par le premier : filtrer le premier test fait échouer les autres.

**Ordre des specs.** Les fichiers se suivent (`bats` les lance dans l'ordre des noms) : l'agent-sandbox est installé, puis
démarré, puis arrêté et redémarré par les specs de démarrage. `lib/common.bash` donne les helpers (dont `box_listen`, `box_unlisten`, `host_answer`, `host_reaches` et `host_port_free` pour le relais) ; `lib/vmcp-rpc.sh`
est exécuté dans l'agent-sandbox et fait une vraie session MCP sur `http://vmcp:4483/mcp`.

| Spec                 | Couvre                                                 |
| -------------------- | ------------------------------------------------------ |
| `010-install`        | F02, F03, F47                                          |
| `020-mcp-config`     | F20 à F24, F26                                         |
| `030-sandbox-up`     | F05, F28 (port), F31, F46                              |
| `040-mcp-backends`   | F28, F29, F30                                          |
| `045-sandbox-outils` | F17, F19, F34, F35                                     |
| `050-ssh`            | F32, F45 (identité)                                    |
| `055-identite-git`      | F32 (clé d'hôte), F33 (config git), F45 (identité après recréation) |
| `060-reveil`         | F08, F09                                               |
| `065-superviseur`    | F15                                                    |
| `067-relais`         | relais de ports (7 tests, ports 47001 à 47005)         |
| `068-inactivite`     | F13, F14, relais (port 47006)                          |
| `070-registry`       | F37, F38, F43                                          |
| `075-credentials`    | F40, F41, F42                                          |
| `080-buildkit`       | F44                                                    |
| `085-upgrade`        | F07                                                    |
| `090-down`           | F06, F45 (volumes)                                     |
| `095-mcp-vide`       | F21 (dernier backend)                                  |

**Ajouter un test.** Un MCP de test : un service dans `fixtures/compose.mcp.yaml` (port distinct), son `mcp add` dans
`specs/020-mcp-config.bats`, ses vérifications dans `040-mcp-backends.bats`, et son nom dans `run.sh` (le
`up -d --wait`).
