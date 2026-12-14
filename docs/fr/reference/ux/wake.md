# Interface : `la-boiste wake`

Cette fiche décrit ce que `la-boiste wake` écrit : rien en fonctionnement normal.

Lieu : hôte. Pas d'en-tête, pas de symbole.

`wake` démarre le superviseur s'il ne tourne pas, puis l'interroge. L'appel relance l'horloge d'inactivité. La commande ne démarre pas l'agent-sandbox et ne relaie rien : c'est le rôle de [`la-boiste ssh`](ssh.md).

Pages liées : [règles communes](../ux.md), [commande](../cli-utilisateur.md#wake), [régler le délai d'inactivité](../../how-to/delai-d-inactivite.md).

## Vues

### Minuteur relancé

Le superviseur répond, déjà en marche ou démarré par la commande dans les 5 secondes. Rien sur stdout, rien sur stderr. Code 0.

### Superviseur non démarré

Aucune réponse au bout de 5 secondes. Une ligne sur stderr, code 1 :

```text
la-boiste: le superviseur n'a pas démarré dans le délai de 5s : lire <état>/supervisor.log
```

### Échec de lancement

Le chemin de `la-boiste` ou le dossier d'état n'est pas absolu, ou le lancement échoue. Une ligne `la-boiste: <message>` sur stderr, code 1.

## Transitions

| De     | Condition                                  | Vers                    | Code |
| ------ | ------------------------------------------ | ----------------------- | ---- |
| départ | le superviseur répond                      | minuteur relancé        | 0    |
| départ | pas de superviseur, il répond dans les 5 s | minuteur relancé        | 0    |
| départ | pas de réponse au bout de 5 s              | superviseur non démarré | 1    |
| départ | lancement refusé                           | échec de lancement      | 1    |
