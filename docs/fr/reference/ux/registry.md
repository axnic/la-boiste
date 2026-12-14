# Interface : `la-boiste registry`

Cette fiche décrit ce que les six sous-commandes de `la-boiste registry` écrivent à l'écran.

Lieu : hôte. Aucune sous-commande ne pose de question. Les erreurs sont écrites dans l'enveloppe, sur stdout. Une erreur d'usage de cobra est hors enveloppe, avec le code 2.

Pages liées : [règles communes](../ux.md), [commandes](../cli-utilisateur.md#registry), [ajouter un registre](../../how-to/registry.md), [composant registre](../../explanation/composants/registry.md).

Titres :

| Sous-commandes               | Ligne 1         | Ligne 2         |
| ---------------------------- | --------------- | --------------- |
| `list`, `add`, `remove`      | `Registres OCI` | `lus par zot`   |
| `refresh`, `status`, `token` | `Tokens`        | `des registres` |

Dans les blocs ci-dessous, `… en-tête …` remplace l'en-tête et le rail.

## list

`la-boiste registry list` : un préfixe par ligne, avec son mode d'accès entre crochets. Le mode est `anonyme` ou `token <module>`.

```text
… en-tête …
●  europe-west9-docker.pkg.dev/projet/depot  [token gcr]
●  example.invalid/team                      [anonyme]
│
└─ 2 préfixe(s) déclaré(s).
```

Sans registre : `●  Aucun registre : zot ne sert rien`, puis `└─ 0 préfixe(s) déclaré(s).` Code 0.

Si `config.json` est invalide : `✗  Lecture de config.json : invalide`, l'erreur en sous-ligne, puis `└─ ✗ Registres illisibles.` Code 1.

## add

`la-boiste registry add <hôte>/<préfixe> [--creds <module>]`.

| Cas                                       | Écran                                                                                                                                                                                                            | Code |
| ----------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---- |
| Préfixe nouveau                           | `✓  Ajout de <hôte>/<préfixe> : ajouté, accès anonyme` (ou `ajouté, token <module>`), conseil `» le superviseur recrée le registre, à la fermeture des sessions si une est ouverte.`, puis `└─ Registre ajouté.` | 0    |
| Préfixe déjà déclaré                      | `●  <hôte>/<préfixe> : déjà présent`, puis `└─ Rien à écrire.`                                                                                                                                                   | 0    |
| Préfixe couvert par un préfixe plus court | `●  <hôte>/<préfixe> : déjà couvert par <hôte>/<préfixe plus court>`, puis `└─ Rien à écrire.`                                                                                                                   | 0    |
| Spécification, module ou écriture refusés | `✗  Ajout de <spéc> : <raison>`, puis `└─ ✗ Registre non ajouté.`                                                                                                                                                | 1    |
| `config.json` invalide                    | `✗  Lecture de config.json : invalide`, détail, `└─ ✗ Registre non ajouté.`                                                                                                                                      | 1    |

Avec `--creds static`, le token est lu sur stdin avant tout le reste. Un terminal ou un token vide est refusé : `✗  Ajout de <spéc> : le token se lit sur stdin, pas dans un terminal (...)` ou `token vide, rien écrit`, puis `└─ ✗ Registre non ajouté.` Rien n'est écrit. Avec un token valide, la commande enregistre le token (`✓  Token de <hôte> : enregistré hors du dépôt (mode 600)`), le rafraîchit (voir `refresh`), et finit par `└─ Registre ajouté, token enregistré.`

## remove

`la-boiste registry remove <hôte>/<préfixe>`.

| Cas                                         | Écran                                                                                   | Code |
| ------------------------------------------- | --------------------------------------------------------------------------------------- | ---- |
| Préfixe retiré                              | `✓  Retrait de <spéc> : retiré`, le même conseil de rechargement, `└─ Registre retiré.` | 0    |
| Préfixe absent                              | `●  <spéc> : absent`, `└─ Rien à retirer.`                                              | 0    |
| Spécification invalide ou écriture en échec | `✗  Retrait de <spéc> : <raison>`, `└─ ✗ Registre non retiré.`                          | 1    |
| `config.json` invalide                      | `✗  Lecture de config.json : invalide`, détail, `└─ ✗ Registre non retiré.`             | 1    |

## refresh

`la-boiste registry refresh [<hôte>|<hôte>/<préfixe>]`. Chaque hôte demandé a une ligne avec spinner : `Token de <hôte>`.

| Résultat d'un hôte        | Ligne                                                                                         |
| ------------------------- | --------------------------------------------------------------------------------------------- |
| Token obtenu              | `✓  Token de <hôte> : écrit`                                                                  |
| Échec, ancien token gardé | `▲  Token de <hôte> : token précédent gardé`, puis `✗  Token de <hôte> (<module>) : <raison>` |
| Échec, pas d'ancien token | `✗  Token de <hôte> (<module>) : <raison>`                                                    |

Résumés :

- Tout est écrit : `└─ <n> token(s) écrit(s).` Code 0.
- Au moins un échec : `└─ ✗ <n> hôte(s) sans token rafraîchi.` Code 1.
- Aucun hôte avec token : `●  Aucun hôte avec token : les registres sont lus sans authentification`, puis `└─ 0 token(s) écrit(s).` Code 0.
- Hôte non déclaré : `✗  Hôte non déclaré : <hôte>`, conseil `» la-boiste registry list`, `└─ ✗ Aucun token rafraîchi.` Code 1. Rien n'est écrit.

Aucune valeur de token n'est affichée.

## status

`la-boiste registry status` : une ligne par hôte qui a un module de token. Lecture seule.

```text
✓  ghcr.io         [static] token obtenu — token du 2026-12-01 — credentials.json du 2026-12-01 10:32
✗  gcr.io          [gcr] pas de token (gcloud auth login sur l'hôte) — absent de credentials.json : lancer registry refresh
│
└─ ✗ 1 hôte(s) sans token.
```

- `token du <date>` apparaît pour un module `static` dont le fichier existe.
- Sans hôte avec token : `●  Aucun hôte avec token : les registres sont lus sans authentification`, `└─ 0 hôte(s) avec token.` Code 0.
- Tout va bien : `└─ <n> hôte(s) avec token.` Code 0.
- Au moins un hôte sans token : `└─ ✗ <n> hôte(s) sans token.` Code 1.
- Lecture impossible : `└─ ✗ État des tokens illisible.` Code 1.

## token

`la-boiste registry token <hôte>` : remplace le token d'un hôte déclaré avec `--creds static`. Le token se lit sur stdin.

| Cas                                                  | Écran                                                                                                                    | Code |
| ---------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ | ---- |
| Succès                                               | `✓  Token de <hôte> : enregistré hors du dépôt (mode 600)`, la ligne de rafraîchissement, `└─ Token de <hôte> remplacé.` | 0    |
| Terminal, token vide, hôte non déclaré avec `static` | `✗  Token de <hôte> : <raison>`, `└─ ✗ Aucun token enregistré.`                                                          | 1    |
