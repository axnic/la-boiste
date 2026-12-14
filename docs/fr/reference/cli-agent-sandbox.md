# Référence : CLI de l'agent-sandbox

Cette page liste les commandes de `la-boiste-agent`, le programme qui tourne dans l'agent-sandbox.

`la-boiste-agent` est le seul binaire de l'image. Il se trouve dans `/usr/local/bin/la-boiste-agent`. `mise run build` le compile aussi sur l'hôte, dans `bin/la-boiste-agent`.

Pages liées :

- [CLI utilisateur](cli-utilisateur.md) : les commandes de l'hôte.
- [Lignes de `status`](statut.md).
- [Fiche de `motd`](ux/motd.md).
- [Rôle de `la-boiste-agent`](../explanation/lieux/cli-agent-sandbox.md) et [l'agent-sandbox](../explanation/lieux/agent-sandbox.md).

## Syntaxe

```text
la-boiste-agent <commande> [options]
```

Sans argument ou avec `--help`, la commande affiche l'aide (code 0).

## Inventaire des commandes

| Commande  | Rôle                                          | Visible dans l'aide |
| --------- | --------------------------------------------- | ------------------- |
| `status`  | Les contrôles de l'agent, vus de l'intérieur. | oui                 |
| `motd`    | La bannière de connexion.                     | oui                 |
| `_ serve` | Le serveur gRPC de l'agent.                   | non (cachée)        |

Une commande de l'hôte (`up`, `mcp`, `ssh`, `wake`, `supervisor run`, `install`...) n'existe pas ici : c'est une commande inconnue, avec le code 2 et un message qui commence par `la-boiste-agent:`.

## Codes de sortie

| Code | Cas                                                      |
| ---- | -------------------------------------------------------- |
| 0    | Succès. `motd` sort toujours avec 0.                     |
| 1    | Erreur. `status` : une ligne KO, ou serveur injoignable. |
| 2    | Erreur d'usage : commande ou option inconnue.            |

## status

`la-boiste-agent status`

Sans option. Demande au serveur de l'agent ses contrôles et les affiche, une ligne chacun, sous le titre `État de l'agent-sandbox`. Code 1 si une ligne est KO ou sans verdict, ou si le serveur est injoignable (`agent injoignable : <erreur>`). Lignes : [statut.md](statut.md).

Le client se connecte à `127.0.0.1:4484` en mTLS :

- Il vérifie le serveur avec la CA du lien, `/etc/boiste/pki/ca.crt`. Le nom attendu du serveur est `la-boiste-agent`.
- Il présente son propre certificat, `/run/boiste-cli/agent-cli.crt` et `agent-cli.key`. Le serveur écrit ces fichiers pour l'utilisateur `agent`.
- Il ne détient aucune clé capable de signer un certificat.

Lancé sur l'hôte, `la-boiste-agent status` ne joint pas le serveur et sort avec le code 1.

## motd

`la-boiste-agent motd`

Sans option. Écrit la bannière de connexion. Le fichier `/etc/zsh/zshrc` de l'image l'appelle à chaque session interactive de zsh, le shell de l'utilisateur `agent`. Le code de sortie est toujours 0. Si le serveur est injoignable, une ligne `agent` en `✗` donne l'erreur.

| Libellé            | Contenu                                                        |
| ------------------ | -------------------------------------------------------------- |
| `Utilisateur`      | `<utilisateur>@<machine>`                                      |
| lignes de contrôle | Les lignes de `status`.                                        |
| `Disque (~/work)`  | Espace utilisé et libre du volume de `~/work`, avec une jauge. |
| `Dépôts`           | Nombre d'entrées `.git` jusqu'à 3 niveaux sous `~/work`.       |
| `Charge`           | Les trois premiers champs de `/proc/loadavg`.                  |

Fiche : [ux/motd.md](ux/motd.md).

## \_ serve

`la-boiste-agent _ serve`

Commande cachée. L'entrypoint de l'image la lance en arrière-plan, à côté de sshd (qui tourne au premier plan), sous l'utilisateur système `la-boiste-agent` (jamais root). Il n'est pas fait pour un usage direct.

| Élément                 | Valeur                                                                                                                    |
| ----------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| Écoute                  | `:4484`, en TCP. `guard` publie ce port sur `127.0.0.1:4484` de l'hôte.                                                   |
| Clé de la CA            | `/run/boiste-agent/ca.key`, copiée par l'entrypoint (root) depuis `/etc/boiste/private/ca.key`.                           |
| Certificat du serveur   | Nom `la-boiste-agent`, noms alternatifs `la-boiste-agent` et `localhost`, adresse `127.0.0.1`.                                  |
| Certificat du CLI       | Nom `boiste-agent-cli`, écrit dans `/run/boiste-cli`, propriété de `agent`.                                               |
| Durée et renouvellement | Chaque certificat dure 6 heures. Il est renouvelé toutes les 4 heures. Un renouvellement raté est retenté après 1 minute. |
| Service                 | `Status.Get`, appelants permis : `boiste-supervisor` et `boiste-agent-cli`.                                               |
| TLS                     | Version 1.3 au minimum, certificat client obligatoire.                                                                    |

Sans CA, ou sans clé de CA lisible, la commande échoue avec `la-boiste-agent _ serve : <cause>` et ne se met jamais à l'écoute sans TLS. L'utilisateur `agent` ne peut pas lire la clé de la CA : le dossier `/etc/boiste/private` est en 0700, à root.

## Accès SSH

`la-boiste-agent` ne signe aucune clé SSH. sshd fait confiance à la moitié publique de la CA SSH de l'hôte (`/etc/ssh/boiste-ca.pub`, option `TrustedUserCAKeys`). Il n'y a pas de `authorized_keys` (`AuthorizedKeysFile none`) et seul l'utilisateur `agent` peut se connecter (`AllowUsers agent`). La CA et le certificat de l'utilisateur sont créés par `mise run install` : voir [taches-mise.md](taches-mise.md).

## Variables d'environnement

| Variable        | Lue par | Effet                                                                                        |
| --------------- | ------- | -------------------------------------------------------------------------------------------- |
| `BOISTE_INSIDE` | tous    | Quand elle vaut `1`, l'absence de `compose.yaml` au-dessus du binaire n'est plus une erreur. |
| `HOME`          | `motd`  | Base de `~/work`.                                                                            |

Liste complète : [variables-d-environnement.md](variables-d-environnement.md).
