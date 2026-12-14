# À propos de la CLI de l'agent-sandbox

La CLI de l'agent-sandbox est le binaire `la-boiste-agent`, qui tourne dans l'agent-sandbox. Cette page explique ce qu'il fait et pourquoi il est limité. Les commandes sont dans la [référence](../../reference/cli-agent-sandbox.md).

## Ce que c'est

Un binaire distinct de `la-boiste` : `la-boiste-agent` (`cmd/la-boiste-agent`). Il est construit dans une étape de `images/agent-sandbox/Dockerfile`, puis copié dans `/usr/local/bin/la-boiste-agent`.

Le dépôt n'est pas monté dans l'agent-sandbox. Quatre éléments viennent de l'hôte, tous en lecture seule : `ca.crt` (certificat de la CA gRPC), `ca.key` (clé de la CA, lisible par root seul, copiée ensuite pour l'utilisateur `la-boiste-agent`), `ssh/ca.pub` (moitié publique de la CA SSH) et le dossier `share/` (contient `status`, que l'agent-sandbox ne lit pas).

Il contient `status` et `motd`, et la commande cachée `_ serve`, que l'image lance elle-même. Une commande de l'hôte y est inconnue (code 2).

## Deux rôles

### Dire où on en est

`motd` et `status` demandent au serveur de `la-boiste-agent` les contrôles qu'il fait de l'intérieur. L'appel est un gRPC en mTLS sur `127.0.0.1:4484`.

Les contrôles : le vMCP et les outils exposés par backend, le registre, BuildKit, la connexion de Claude.

- `status` affiche une ligne par contrôle et sort avec le code 1 si un contrôle est KO.
- `motd` est la bannière de connexion. Elle ajoute le nom d'utilisateur, le disque de `~/work`, le nombre de dépôts et la charge. Elle sort toujours avec le code 0, même sans serveur joignable. Une bannière ne doit jamais empêcher une connexion.

Ce regard de l'intérieur complète `la-boiste status`, qui ne voit pas ce que voit l'agent-sandbox.

### Servir l'agent

`la-boiste-agent _ serve` est le serveur gRPC de l'agent. L'entrypoint le lance à côté de sshd, sous l'utilisateur système `la-boiste-agent`, jamais root.

Le serveur :

- émet son certificat (`la-boiste-agent`) et celui du CLI (`boiste-agent-cli`) à partir de la CA gRPC ;
- les renouvelle toutes les 4 heures ;
- écrit le certificat du CLI dans `/run/boiste-cli`, pour l'utilisateur `agent` ;
- écoute sur `:4484` (publié par `guard` sur le loopback de l'hôte) ;
- sert `Status.Get` en mTLS (TLS 1.3 au moins).

Il n'accepte que les appelants dont le nom de certificat est `boiste-supervisor` ou `boiste-agent-cli`. Une méthode absente de sa liste est refusée.

Le serveur refuse de démarrer sans la CA. Il n'écoute jamais sans TLS.

## Le profil Claude géré

Le profil Claude n'est pas posé par une commande. Il est écrit dans l'image, sous `/etc/claude-code`, à la construction. Il est en lecture seule pour l'agent. C'est une politique, pas une préférence.

- `managed-mcp.json` ne déclare que le vMCP. C'est le seul serveur MCP que voit l'agent de code.
- `CLAUDE.md` donne des consignes à l'agent.

## Ce qu'il ne fait pas, et pourquoi

- Il ne corrige rien et ne démarre ni n'arrête de service. Il n'a pas accès à Docker.
- Il ne contient aucun identifiant de registre ou de forge.
- Le CLI ne détient qu'un certificat de lecture. Il ne signe rien.
- Il n'a pas accès à l'hôte. Le superviseur l'appelle. Il n'appelle jamais le superviseur.

Ces limites permettent de laisser un agent de code lancer `la-boiste-agent status`.

## Ce qu'il voit

- les fichiers de l'agent-sandbox ;
- `/etc/boiste/pki/ca.crt`, le certificat de la CA, sans sa clé ;
- le vMCP, `registry`, `buildkit`.

Seul `_ serve`, sous son utilisateur dédié, lit la clé de la CA gRPC. C'est une copie, faite par l'entrypoint depuis `/etc/boiste/private/ca.key`. Ce dossier est en 0700 pour root : l'agent ne peut ni le lister ni l'ouvrir. La clé de la CA SSH n'est jamais dans l'agent-sandbox.

## Pour aller plus loin

- [À propos des deux CLI](cli.md)
- [À propos de la CLI utilisateur](cli-utilisateur.md)
- [À propos de l'agent-sandbox](agent-sandbox.md)
- [À propos du superviseur](../composants/superviseur.md) : il sonde `la-boiste-agent` à chaque tour
- Référence : [CLI de l'agent-sandbox](../../reference/cli-agent-sandbox.md), [statut](../../reference/statut.md)
- Guide : [Diagnostiquer](../../how-to/diagnostiquer.md)
