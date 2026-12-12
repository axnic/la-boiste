# À propos de buildkit

`buildkit` (service compose `buildkit`) construit les images demandées depuis l'agent-sandbox. L'agent-sandbox n'a ni socket Docker de l'hôte ni identifiant.

## Pourquoi un moteur de construction séparé

Un agent de code doit pouvoir construire des images sans accès au socket Docker, qui reviendrait à donner un accès root à la machine.

Ici, l'agent-sandbox n'a que le client `docker buildx`. Le moteur tourne dans un service à part, en mode rootless (sans démon root).

## Comment ça fonctionne

1. **Le démon.** Un démon BuildKit écoute sur `tcp://0.0.0.0:1234`, dans le réseau compose. L'agent-sandbox le joint par `buildkit:1234`.
2. **Le contexte.** L'agent-sandbox envoie son contexte de construction. `buildkit` exécute les étapes, puis renvoie le résultat.
3. **Les images de base**, du plus générique au plus précis :
   - une image d'un hôte sans préfixe déclaré, ou une image publique : `buildkit` la tire directement sur l'hôte, sans identifiants ;
   - une image d'un hôte qui a au moins un préfixe déclaré : `FROM <hôte>/<chemin>`. BuildKit demande d'abord à [zot](registry.md), grâce au miroir `registry:5000/<hôte>` de cet hôte ;
   - une image demandée explicitement à zot : `FROM registry:5000/<hôte>/<chemin>` ;
   - en dernier, le repli : si zot ne répond pas, BuildKit retombe sur l'hôte d'origine. Un préfixe oublié coûte le cache, pas la construction.
4. **Le fichier `buildkitd.toml`.** `boiste` le génère à partir de `config.json` dans `<config>/buildkit/` (`BOISTE_BUILDKIT_DIR`). Le dossier est monté en lecture seule sur `/etc/buildkit`. BuildKit est recréé à chaque `boiste up` et à chaque `registry add` ou `registry remove`.

`registry:5000` reste en HTTP. Un miroir sans chemin d'hôte (`registry:5000` seul) ne sert à rien : zot ne résout pas le nom sans l'hôte.

Le parcours complet d'une image privée (agent-sandbox, buildkit, zot, registre externe) n'a pas de test de bout en bout avec un registre privé réel.

## Ce qu'il ne fait pas

- Il ne pousse rien. Il n'a pas d'identifiant de registre, et `registry` refuse les écritures. Une construction produit un cache local ou une archive OCI.
- Il n'a pas le socket Docker de l'hôte.
- À l'inactivité, il est arrêté avec toute la pile. Son cache est dans le volume `buildkit-cache`, qui est conservé.
- Il n'est pas dans le réseau de [guard](guard.md). Les règles de `guard` ne s'appliquent pas aux étapes de construction. Elles peuvent joindre internet. Le chemin de ces étapes vers le loopback de l'hôte n'est pas testé.
- Il n'a pas d'authentification et pas de TLS. Tout conteneur du réseau compose peut le joindre.

## Sécurité

Les droits et les limites de `guard`, `registry` et `buildkit`.

### Droits de buildkit

| Réglage                         | Valeur                                                       | Raison                                                                                                           |
| ------------------------------- | ------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------- |
| image                           | `moby/buildkit:v0.35.1-rootless`, épinglée par son empreinte | version fixe                                                                                                     |
| `security_opt`                  | `seccomp=unconfined`, `apparmor=unconfined`                  | BuildKit rootless doit créer ses propres espaces d'utilisateurs. Les profils par défaut de Docker l'en empêchent |
| `command`                       | `--oci-worker-no-process-sandbox`                            | mode rootless                                                                                                    |
| volume                          | `buildkit-cache` sur `/home/user/.local/share/buildkit`      | cache de construction                                                                                            |
| `cap_drop`, `no-new-privileges` | non réglés dans `compose.yaml`                               |                                                                                                                  |

Les profils `seccomp` et `apparmor` sont désactivés pour ce seul service. C'est le prix d'un moteur sans démon root. Ce conteneur est donc moins isolé que les autres.

### Chaque composant

| Composant               | Ce qui le protège                                                                                                                                   | Ce qui reste ouvert                                                                                                                                              |
| ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [guard](guard.md)       | `cap_drop: ALL`, seule capacité ajoutée `NET_ADMIN`, `no-new-privileges`. Il pose la règle de refus vers l'hôte, hors de portée de l'agent-sandbox. | Il ne filtre que l'adresse de `host.docker.internal`.                                                                                                            |
| [registry](registry.md) | Lecture seule : personne n'a d'identifiant pour écrire. Les jetons restent sur l'hôte, dans un dossier monté dans ce seul service.                  | Pas de `cap_drop` ni de `no-new-privileges` dans `compose.yaml`.                                                                                                 |
| buildkit                | Rootless. Aucun identifiant de registre, pas de socket Docker de l'hôte.                                                                                      | `seccomp` et `apparmor` désactivés. Pas d'authentification ni de TLS : tout conteneur du réseau compose peut le joindre. Il n'est pas dans le réseau de `guard`. |

## Fonctionnement

```mermaid
sequenceDiagram
  participant S as agent-sandbox
  participant B as buildkit
  participant R as registry
  participant E as registre externe
  participant I as internet
  S->>B: docker buildx build, builder boiste (tcp://buildkit:1234)
  alt FROM registry:5000/hôte/chemin
    B->>R: tire hôte/chemin
    R->>E: https, jeton de l'hôte (côté zot)
    E-->>R: image
    R-->>B: image
  else FROM image publique
    B->>I: tire l'image
    I-->>B: image
  end
  B-->>S: résultat : cache local ou archive OCI, sans push
```

Le diagramme complet, avec les cas d'erreur, est dans [Interactions](../interactions.md#la-construction-dune-image).

## Pour aller plus loin

- [À propos de l'agent-sandbox](../lieux/agent-sandbox.md)
- [À propos de registry](registry.md)
- [À propos de guard](guard.md)
- Référence : [compose](../../reference/compose.md)
