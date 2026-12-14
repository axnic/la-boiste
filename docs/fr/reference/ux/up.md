# Interface : `la-boiste up`

Cette fiche décrit ce que `la-boiste up` écrit à l'écran, vue par vue.

Lieu : hôte. Titre : `Démarrage de` / `l'agent-sandbox`, ou `Mise à jour de` / `l'agent-sandbox` avec `--upgrade`.

Pages liées : [règles communes](../ux.md), [options et codes de sortie](../cli-utilisateur.md#up), [mettre à jour la-boiste](../../how-to/mettre-a-jour.md).

## Étapes

1. Contrôle de l'état et de docker. Un échec écrit une ligne `✗` sans libellé d'étape.
2. `Préparation des fichiers du registre` : écrit les fichiers de zot s'il en manque.
3. `Démarrage de l'agent-sandbox` : un seul appel au superviseur. Il construit les images puis démarre les services. Une seule ligne couvre les deux.

Avec `--upgrade`, l'étape 3 reconstruit d'abord les images avec `--pull`. `up --upgrade` ne compile pas les binaires : voir [taches-mise.md](../taches-mise.md) (`upgrade`).

## Vues

### V1 : démarrage en cours

```text
   ⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀   │ Démarrage de
   ⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭   │ l'agent-sandbox
┌─────────────────────┘
│
✓  Préparation des fichiers du registre : prêts
⠴  Démarrage de l'agent-sandbox
```

Pas de résumé : la commande n'est pas finie.

### V2 : succès

```text
✓  Préparation des fichiers du registre : prêts
✓  Démarrage de l'agent-sandbox : en marche (22 s)
│
└─ Pour vérifier : la-boiste status.
```

Avec `--upgrade`, le résumé est `└─ Mise à jour terminée.` Code 0.

### V3 : échec du démarrage

Docker échoue, ou le superviseur refuse. Le message du superviseur ou la fin de la sortie de docker est en sous-ligne.

```text
✗  Démarrage de l'agent-sandbox : échoué
│    <message du superviseur>
│
└─ ✗ up a échoué : voir ci-dessus.
```

Avec des sessions ouvertes : `<n> session(s) ouverte(s) : up refusé (--force pour forcer)`. Code 1.

Si le superviseur ne répond pas dans le délai, `up` montre aussi les 8 dernières lignes de `<état>/supervisor.log`. La date de chaque ligne est entre crochets, atténuée, au format `[AAAA-MM-JJ HH:MM:SS]`. Une ligne du journal sans date est montrée telle quelle. Si le journal est illisible, `up` écrit `journal illisible : <chemin>`.

```text
✗  Démarrage de l'agent-sandbox : échoué
│    le superviseur n'a pas démarré dans le délai de <durée>
│    [2026-12-11 21:28:17] <message du journal>
│    ...
│
└─ ✗ up a échoué : voir ci-dessus.
```

### V4 : échec avant les étapes

Docker introuvable ou dossier d'état non absolu :

```text
✗  <message d'erreur>
│
└─ ✗ up a échoué : voir ci-dessus.
```

Fichiers de zot non écrits :

```text
✗  Préparation des fichiers du registre : échec
│    <message d'erreur>
│
└─ ✗ up a échoué : voir ci-dessus.
```

Code 1.

### V5 : délai dépassé

Une commande docker ou l'appel au superviseur dépasse 20 minutes.

```text
✗  Démarrage de l'agent-sandbox : délai de 20 min dépassé
│
└─ ✗ up a échoué : voir ci-dessus.
```

Code 1.

### V6 : sortie sans terminal

Pas d'animation, pas de ligne de départ, pas de couleur. Seules les lignes finales sont écrites.

## Transitions

| De     | Condition                            | Vers | Code     |
| ------ | ------------------------------------ | ---- | -------- |
| départ | docker introuvable, état non absolu  | V4   | 1        |
| départ | fichiers de zot non écrits           | V4   | 1        |
| départ | préparation réussie                  | V1   | en cours |
| V1     | services démarrés                    | V2   | 0        |
| V1     | superviseur refuse, ou docker échoue | V3   | 1        |
| V1     | 20 minutes dépassées                 | V5   | 1        |
