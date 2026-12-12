# À propos de docker

`docker` (service compose `docker`) fait tourner un démon Docker sans root, dans un conteneur. L'agent-sandbox y lance ses propres conteneurs, par le socket `DOCKER_HOST`. `docker-guard` possède son réseau et lui ferme l'accès à l'hôte.

## Le problème

L'agent doit pouvoir lancer des conteneurs : tester une image, faire tourner une base, construire avec un outil qui exige un démon. Le socket Docker de l'hôte lui donnerait tout l'hôte. Un tel socket est un accès root au poste.

`docker` donne un démon à l'agent, distinct de celui de l'hôte. Il n'a aucun montage de l'hôte et aucun port publié. Ses conteneurs ne voient ni le socket de l'hôte, ni les services de la pile.

## Ce que c'est

Deux conteneurs, dans le même espace réseau :

- `docker-guard` : l'image de [guard](guard.md). Il possède l'espace réseau, pose la règle `REJECT` vers `host.docker.internal`, puis signale qu'il est prêt.
- `docker` : l'image `docker:28-dind-rootless`, fixée par empreinte. Son démon tourne sans root. Il rejoint l'espace réseau de `docker-guard` (`network_mode: service:docker-guard`), et démarre seulement quand la règle est en place.

Le socket du démon vit dans le volume `docker-sock`. Il appartient à l'uid 1000, l'utilisateur `agent`. Seul l'agent-sandbox le monte, sur `/run/boiste-docker`, avec `DOCKER_HOST` pointé dessus.

```mermaid
flowchart LR
  guard["docker-guard<br/>(possède la netns, règle REJECT)"] -->|"netns partagée"| daemon["docker<br/>(démon rootless)"]
  daemon -->|"conteneurs imbriqués"| nested["conteneurs de l'agent"]
  sandbox["agent-sandbox"] -->|"socket dans docker-sock"| daemon
  nested -.->|"host.docker.internal : REJECT"| host["hôte"]
```

## Ce que la règle couvre

La règle `docker-guard` pose deux `REJECT` vers l'adresse de `host.docker.internal` : une sur `OUTPUT`, pour le démon lui-même, une sur `FORWARD`, pour les conteneurs imbriqués. Le trafic des conteneurs imbriqués passe par `FORWARD`, pas par `OUTPUT`. Une règle sur `OUTPUT` seule laisserait donc passer ces conteneurs.

Vérifié avec Docker Desktop (macOS) : un conteneur imbriqué sur le réseau par défaut, ou en `--network host`, n'atteint plus l'hôte à cette adresse. Le démon non plus. Sans la règle, les deux l'atteignent.

## Pourquoi des privilèges élevés

Le démon rootless ne tourne pas sans ces réglages. Chacun a une raison.

| Réglage                 | Valeur                       | Raison                                                                                                                                                                  |
| ----------------------- | ---------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `seccomp`               | `unconfined`                 | le démon crée des espaces de noms d'utilisateur, que le profil par défaut bloque                                                                                       |
| `apparmor`              | `unconfined`                 | même raison                                                                                                                                                             |
| `systempaths`           | `unconfined`                 | sans lui, `/proc` reste masqué dans le démon, et le montage de `/proc` d'un conteneur imbriqué échoue                                                                   |
| `devices`               | `/dev/net/tun`               | rootlesskit crée une interface `tap0` pour le réseau du démon                                                                                                           |
| `no-new-privileges`     | absent                       | rootlesskit lance `newuidmap`, un binaire setuid, que cette option empêche                                                                                              |
| `cap_drop`              | absent                       | le démon garde les capacités par défaut de Docker                                                                                                                       |
| `privileged`            | jamais                       | non nécessaire : les réglages ci-dessus suffisent                                                                                                                       |

`docker-guard`, lui, garde son profil : `cap_drop: ALL`, `cap_add: NET_ADMIN` seul, `no-new-privileges`.

## Ce que ça ouvre

Ces réglages affaiblissent l'isolation du démon, par rapport à un démon sans privilège étendu.

- Un conteneur imbriqué sort de son espace de noms par une faille du noyau ou du démon. Il se retrouve alors dans le conteneur `docker`, avec ses capacités par défaut. Le conteneur `docker` n'a ni montage de l'hôte ni port publié, mais il n'est pas un bac à sable du noyau.
- Sous Docker Desktop, le démon tourne dans la VM Linux de Docker, pas sur macOS. Une faille du démon touche la VM, pas le poste directement. Sous Linux, le démon rootless reste sans root sur l'hôte, mais le noyau reste partagé.
- Les conteneurs imbriqués atteignent Internet et le réseau local. Seule l'adresse de `host.docker.internal` est refusée.
- Les images tirées sont dans le volume `docker-data`. Elles survivent à une recréation du conteneur, mais un `boiste down -v` les supprime.

Le choix est accepté : l'agent a besoin de conteneurs, et ce démon est la voie la moins risquée qu'on a trouvée. Le socket de l'hôte n'est jamais monté.

## Ce qui n'est pas vérifié

- Le chemin Linux n'a pas été testé sur un Linux réel. Le démon et la règle ont été vérifiés avec Docker Desktop seulement.
- Les réglages sont ceux de l'image `docker:28-dind-rootless` à l'empreinte donnée. Une autre version peut exiger d'autres réglages.
- Le test d'isolation reproduit la topologie de compose avec `docker run`, pas la pile complète.

## Pour aller plus loin

- [À propos de guard](guard.md) : la même image, pour l'agent-sandbox
- [À propos de l'agent-sandbox](../lieux/agent-sandbox.md)
- [Vue d'ensemble](../fonctionnement.md)
- Référence : [compose](../../reference/compose.md)
