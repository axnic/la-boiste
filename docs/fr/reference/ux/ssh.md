# Interface : `la-boiste ssh`

Cette fiche décrit ce que `la-boiste ssh` écrit : rien sur stdout sauf les octets du relais, et une ligne sur stderr en cas d'échec.

Lieu : hôte. Pas d'en-tête et pas de symbole. Quand l'agent-sandbox démarre, un spinner par étape s'affiche sur stderr.

`la-boiste ssh` est le `ProxyCommand` du bloc ssh. Il vérifie le certificat, démarre le superviseur s'il ne tourne pas, ouvre une session sur lui pour toute la connexion, puis relaie ssh vers sshd. Si sshd ne répond pas, le superviseur démarre la pile (`guard`, l'agent-sandbox, `registry`, `buildkit`, et `vmcp` si `vmcp.yaml` existe) et attend que sshd écoute, jusqu'à 180 secondes. Ces deux étapes sont affichées sur stderr (voir « Agent-sandbox en démarrage »).

Pages liées : [règles communes](../ux.md), [commande](../cli-utilisateur.md#ssh), [tâches mise](../taches-mise.md), [cycle de vie](../../explanation/cycle-de-vie.md).

## Vérification du certificat

La commande lit `<état>/ssh/boiste-cert.pub`. Elle ne signe jamais. Elle échoue si le certificat est absent, expiré ou valable moins de 30 jours. Un certificat récent n'entraîne aucune écriture.

## Vues

### Relais en cours

Le superviseur répond, la session est ouverte, sshd répond (si l'agent-sandbox vient de démarrer, les deux étapes ci-dessous ont été affichées sur stderr). La commande copie stdin vers sshd et la réponse de sshd vers stdout. Code 0 à la fin de la connexion. La session se ferme avec elle. Si c'était la dernière, l'horloge d'inactivité repart.

### Certificat absent, expiré ou bientôt expiré

Le superviseur n'est pas démarré et le relais ne commence pas. Une seule de ces lignes sur stderr, code 1 :

```text
la-boiste: certificat SSH absent : lancer `mise run ssh:certificate:renew`
la-boiste: certificat SSH expiré le <date> : lancer `mise run ssh:certificate:renew`
la-boiste: certificat SSH valable jusqu'au <date>, moins de 30 jours : lancer `mise run ssh:certificate:renew`
```

Autres messages possibles : `la-boiste: certificat SSH illisible : <détail>`.

### Agent-sandbox en démarrage

sshd ne répond pas. Le superviseur envoie à la commande chaque étape commencée (champ `step` de l'événement de session). La commande l'affiche sur stderr, avec un spinner par étape. stdout reste réservé au flux SSH. Les deux étapes se suivent dans cet ordre :

1. `Démarrage de l'agent-sandbox` : le superviseur lance la pile ;
2. `Attente de sshd` : le superviseur attend que sshd réponde, 180 secondes au plus.

Chaque spinner se termine par `fait` quand l'étape suivante commence, ou quand l'agent-sandbox est prêt. Si le démarrage échoue, le spinner en cours se termine en échec (`✗`), puis le message de la vue suivante est écrit.

Si l'agent-sandbox tourne déjà et que sshd répond, rien n'est affiché.

### Agent-sandbox pas prêt

Après 180 secondes sans sshd, ou si le démarrage échoue. Une ligne sur stderr, code 1 :

```text
la-boiste: superviseur : agent-sandbox pas prêt : <erreur du superviseur>
```

### Superviseur non démarré

Aucune réponse au bout de 5 secondes. Une ligne sur stderr, code 1 :

```text
la-boiste: le superviseur n'a pas démarré dans le délai de 5s : lire <état>/supervisor.log
```

### Relais impossible

La connexion à sshd échoue au moment du relais. Une ligne `la-boiste: <erreur de connexion>` sur stderr, code 1.

## Transitions

| De                         | Condition                                        | Vers                       | Code |
| -------------------------- | ------------------------------------------------ | -------------------------- | ---- |
| départ                     | certificat absent, expiré ou à moins de 30 jours | certificat refusé          | 1    |
| départ                     | pas de réponse du superviseur au bout de 5 s     | superviseur non démarré    | 1    |
| départ                     | superviseur joint, sshd répond                   | relais en cours            |      |
| départ                     | superviseur joint, sshd ne répond pas            | agent-sandbox en démarrage |      |
| agent-sandbox en démarrage | sshd répond dans les 180 s                       | relais en cours            |      |
| agent-sandbox en démarrage | délai dépassé ou démarrage en échec              | agent-sandbox pas prêt     | 1    |
| relais en cours            | connexion à sshd refusée                         | relais impossible          | 1    |
| relais en cours            | fin de la connexion ssh                          | fin                        | 0    |
