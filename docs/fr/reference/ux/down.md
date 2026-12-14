# Interface : `la-boiste down`

Cette fiche décrit ce que `la-boiste down` écrit à l'écran.

Lieu : hôte. Titre : `Arrêt de` / `la pile`.

Pages liées : [règles communes](../ux.md), [commande](../cli-utilisateur.md#down).

## Étapes

`down` coupe tous les services du projet, dans cet ordre : agent-sandbox, vmcp (s'il est présent), guard, registry, buildkit. Les volumes restent.

Avec un superviseur en marche, il y a une étape : `Arrêt du superviseur`. Le superviseur arrête lui-même toute la pile avant de sortir. La ligne est écrite quand son processus a fini (2 minutes au plus).

Sans superviseur, il y a une étape : `Arrêt des conteneurs`. La commande lance le même `docker compose stop`.

## Vues

### V1 : arrêt en cours

```text
   ⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀   │ Arrêt de
   ⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭   │ la pile
┌─────────────────────┘
│
⠴  Arrêt du superviseur
```

### V2 : succès avec superviseur

```text
✓  Arrêt du superviseur
│
└─ Boiste arrêté : tous les services sont coupés, volumes conservés.
```

Code 0.

### V3 : succès sans superviseur

```text
✓  Arrêt des conteneurs
│
└─ Boiste arrêté : tous les services sont coupés, volumes conservés.
```

Code 0.

### V4 : échec de l'arrêt des conteneurs

```text
✗  Arrêt des conteneurs : échec (docker, code 1)
│    Error response from daemon: …
│
└─ ✗ down a échoué : voir ci-dessus.
```

Code 1.

### V5 : échec de l'arrêt du superviseur

L'appel d'arrêt échoue, ou le superviseur ne sort pas dans les 2 minutes.

```text
✗  Arrêt du superviseur : délai de 2 min dépassé
│
└─ ✗ down a échoué : voir ci-dessus.
```

Code 1.

### V6 : échec avant l'étape

Docker introuvable :

```text
✗  <message d'erreur>
│
└─ ✗ down a échoué : voir ci-dessus.
```

Code 1.

## Transitions

| De     | Condition                                      | Vers | Code     |
| ------ | ---------------------------------------------- | ---- | -------- |
| départ | docker introuvable                             | V6   | 1        |
| départ | arrêt lancé                                    | V1   | en cours |
| V1     | le superviseur s'arrête                        | V2   | 0        |
| V1     | pas de superviseur, conteneurs arrêtés         | V3   | 0        |
| V1     | pas de superviseur, arrêt en échec             | V4   | 1        |
| V1     | appel d'arrêt en échec, ou 2 minutes dépassées | V5   | 1        |
