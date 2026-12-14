# Renouveler le certificat SSH

Cette page explique comment renouveler le certificat qui vous connecte à l'agent-sandbox.

L'agent-sandbox n'accepte aucune clé ordinaire. Son sshd fait confiance à une seule autorité : la CA SSH de l'hôte. Votre certificat est signé par elle, pour 365 jours, avec le nom `agent`.

Pages liées : [les fichiers d'état](../reference/fichiers-d-etat.md), [les tâches mise](../reference/taches-mise.md), [l'agent-sandbox](../explanation/lieux/agent-sandbox.md).

## Quand renouveler

`la-boiste ssh` vérifie le certificat à chaque connexion. Il ne le signe jamais. Il refuse la connexion dans trois cas :

| Cas                           | Message                                                           |
| ----------------------------- | ----------------------------------------------------------------- |
| Certificat absent             | `certificat SSH absent : lancer mise run ssh:certificate:renew`   |
| Certificat expiré             | `certificat SSH expiré le <date> : ...`                           |
| Moins de 30 jours de validité | `certificat SSH valable jusqu'au <date>, moins de 30 jours : ...` |

## Renouveler

Depuis le dépôt :

```sh
mise run ssh:certificate:renew
```

La tâche :

1. crée la CA SSH si elle manque ;
2. crée la clé utilisateur si elle manque ;
3. signe un nouveau certificat de 365 jours, seulement s'il manque ou s'il reste moins de 30 jours ;
4. sinon, affiche `SSH certificate still valid until <date>: nothing to do`.

Le certificat autorise : un terminal, le transfert de l'agent SSH et le transfert de ports. Rien d'autre.

## Où sont les fichiers

Dans `~/.local/state/boiste` :

| Fichier               | Rôle                                                   |
| --------------------- | ------------------------------------------------------ |
| `secrets/ssh-ca`      | Clé privée de la CA. Elle ne quitte jamais l'hôte.     |
| `ssh/ca.pub`          | Moitié publique de la CA. Montée dans l'agent-sandbox. |
| `ssh/boiste`          | Votre clé privée.                                      |
| `ssh/boiste-cert.pub` | Votre certificat.                                      |

## Si vous perdez la CA

Aucune commande ne régénère une CA existante. Pour repartir de zéro, supprime `secrets/ssh-ca`, `ssh/ca.pub`, `ssh/boiste` et `ssh/boiste-cert.pub`, puis lance `mise run install` et `la-boiste up`.
