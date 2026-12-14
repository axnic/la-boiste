# Interface : `la-boiste mcp`

Cette fiche décrit ce que `la-boiste mcp list`, `mcp add` et `mcp remove` écrivent à l'écran.

Lieu : hôte. Aucune de ces commandes ne pose de question. `la-boiste mcp` seul affiche l'aide du groupe.

Pages liées : [règles communes](../ux.md), [commandes](../cli-utilisateur.md#mcp), [exposer ses MCP](../../how-to/mcp.md), [vMCP](../../explanation/composants/vmcp.md).

Les erreurs sont écrites dans l'enveloppe, sur stdout. Seules les erreurs d'usage de cobra sont hors enveloppe (code 2).

## mcp list

Titre : `Serveurs MCP` / `reliés au vMCP`. La commande n'écrit aucun fichier.

Une ligne par entrée de `mcp.json`, triée par nom. Le libellé est le nom de l'entrée.

| Cas                                                                                              | Symbole | Texte                                                 |
| ------------------------------------------------------------------------------------------------ | ------- | ----------------------------------------------------- |
| Le vMCP rapporte l'entrée saine                                                                  | `✓`     | l'URL                                                 |
| Le vMCP rapporte l'entrée en échec                                                               | `✗`     | la raison (`défaillant` si elle est vide)             |
| Entrée `url` valide que le vMCP ne rapporte pas (superviseur arrêté, ou backend pas encore relu) | `✓`     | l'URL                                                 |
| Entrée stdio                                                                                     | `▲`     | `ignoré : serveur stdio, seules les URL sont reliées` |
| Entrée désactivée                                                                                | `▲`     | `ignoré, désactivé`                                   |
| Entrée refusée par les règles (nom, URL, en-têtes)                                               | `▲`     | la raison                                             |

Une entrée qui n'est pas une entrée `url` valide reste en `▲` même si l'état du superviseur la cite.

Résumé : `└─ N MCP joignable(s), M en échec.` avec `, K sans statut` si K > 0. N compte les entrées saines, M les entrées en échec, K les entrées valides sans état. Les entrées ignorées ne sont pas comptées. Sans entrée : une ligne `●  Aucune entrée dans mcp.json`, puis `0 MCP joignable(s), 0 en échec.`

```text
✓  gitlab          https://gitlab.example/mcp
✗  web             timeout
▲  k8s             ignoré : serveur stdio, seules les URL sont reliées
│
└─ 1 MCP joignable(s), 1 en échec.
```

Code 0. Si `mcp.json` ne se lit pas : une ligne `✗` avec la cause, puis `└─ ✗ mcp a échoué : voir ci-dessus.`, code 1.

## mcp add

`la-boiste mcp add <nom> <url>`. Titre : `Ajout` / `d'un serveur MCP`.

Lignes, dans l'ordre :

| Ligne                                                                                                                    | Sens                                             |
| ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------ |
| `✓  Validation de vmcp.yaml : valide`                                                                                    | `thv vmcp validate` a accepté le fichier généré. |
| `✓  Écriture de mcp.json : <nom> ajouté`                                                                                 | Les fichiers sont écrits.                        |
| `▲  Mise à jour du vMCP : relu par le superviseur, les sessions MCP en cours sont coupées ; les clients se reconnectent` | Le superviseur a reçu la demande.                |

Résumé : `└─ <nom> relié au vMCP.`

Échecs :

- Nom ou URL refusés, doublon, `mcp.json` illisible : une ligne `✗ Ajout de <nom> : <raison>`, rien n'est écrit.
- Validation refusée : `✗  Validation de vmcp.yaml : refusée`, la sortie de `thv` en sous-lignes, rien n'est écrit.
- Mise à jour du vMCP en échec : `✗  Mise à jour du vMCP : échec, <erreur>`. Les fichiers sont déjà écrits.

Résumé d'échec : `└─ ✗ mcp add a échoué : voir ci-dessus.` Code 1.

Si l'image manque, la ligne de validation est refusée avec `image <image> absente : lancer mise run image:build`. La validation utilise l'image `boiste-vmcp:0.68.0`, que `mise run install` construit (tâche `image:build`), puis `la-boiste up` reconstruit (voir [cli-utilisateur.md](../cli-utilisateur.md#mcp)).

## mcp remove

`la-boiste mcp remove <nom>`. Titre : `Retrait` / `d'un serveur MCP`. Les lignes sont celles de `mcp add`, avec `Écriture de mcp.json : <nom> retiré`, ou `<nom> retiré, aucun serveur MCP relié` pour le dernier. Sans backend restant, la ligne de validation n'est pas écrite.

Résumé : `└─ <nom> retiré.` Pour le dernier backend : `└─ <nom> retiré. Aucun serveur MCP relié : le vMCP garde son backend intégré.` Le superviseur recrée alors le service `vmcp` (voir [cli-utilisateur.md](../cli-utilisateur.md#mcp)).

Un nom absent de `mcp.json` donne `✗  Retrait de <nom> : pas de backend "<nom>" dans mcp.json`, rien n'est écrit, `└─ ✗ mcp remove a échoué : voir ci-dessus.`, code 1.

## Transitions

| Commande        | Condition                              | Résultat                            | Code |
| --------------- | -------------------------------------- | ----------------------------------- | ---- |
| `list`          | `mcp.json` lisible                     | lignes et bilan                     | 0    |
| `list`          | `mcp.json` illisible                   | `✗` et résumé d'échec               | 1    |
| `add`, `remove` | règle refusée                          | `✗` et résumé d'échec, rien d'écrit | 1    |
| `add`, `remove` | validation refusée                     | `✗` avec le détail, rien d'écrit    | 1    |
| `add`, `remove` | écritures faites, vMCP mis à jour      | résumé de succès                    | 0    |
| `add`, `remove` | écritures faites, mise à jour en échec | `✗` et résumé d'échec               | 1    |
| toutes          | argument manquant                      | erreur d'usage de cobra             | 2    |
