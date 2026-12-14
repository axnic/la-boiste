# Référence : interface utilisateur

Cette page décrit les règles d'affichage communes à toutes les commandes `la-boiste` : cadre, symboles, couleurs, colonnes, étapes, codes de sortie et langue.

Le code qui dessine l'écran est dans `internal/ui/ui.go` et `internal/ui/glyphs.go`. Cette page suit ce code.

Pages liées :

- [CLI utilisateur](cli-utilisateur.md) : les commandes, leurs arguments et leurs options.
- [CLI de l'agent-sandbox](cli-agent-sandbox.md) : les commandes de `la-boiste-agent`.
- Une fiche par commande : [up](ux/up.md), [down](ux/down.md), [status](ux/status.md), [mcp](ux/mcp.md), [registry](ux/registry.md), [ssh](ux/ssh.md), [wake](ux/wake.md), [supervisor](ux/supervisor.md), [motd](ux/motd.md).

## 1. Vocabulaire

| Terme      | Définition                                                                                               |
| ---------- | -------------------------------------------------------------------------------------------------------- |
| Vue        | État de l'écran d'une commande à un instant donné.                                                       |
| Transition | Passage d'une vue à une autre : fin d'une étape, échec.                                                  |
| Étape      | Action unique d'une commande, affichée sur une seule ligne.                                              |
| Enveloppe  | Le cadre commun de la sortie : en-tête, rail, corps, résumé.                                             |
| Rail       | La ligne verticale `│` qui descend le long de l'enveloppe.                                               |
| Sous-ligne | Ligne qui commence par `│` et qui complète la ligne du dessus : détail, conseil `»`, suite d'une valeur. |
| Résumé     | Dernière ligne de l'enveloppe. Elle commence par `└─` et donne le verdict en une phrase.                 |

## 2. Enveloppe

Exemple :

```text
   ⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀   │ Arrêt de
   ⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭   │ la pile
┌─────────────────────┘
│
✓  Arrêt du superviseur
│
└─ Boiste arrêté : tous les services sont coupés, volumes conservés.
```

| Zone      | Contenu                                                                                            |
| --------- | -------------------------------------------------------------------------------------------------- |
| En-tête   | Le logo (deux lignes de six signes braille), le rail en colonne 22, puis le titre sur deux lignes. |
| Règle     | Sous l'en-tête : `┌`, 21 fois `─`, puis `┘` qui rejoint le rail.                                   |
| Rail vide | Une ligne `│` seule, juste sous la règle.                                                          |
| Corps     | Lignes avec un symbole, sous-lignes.                                                               |
| Résumé    | `└─` suivi du verdict.                                                                             |

Règles :

1. Le titre tient sur deux lignes, à droite du rail.
2. Une ligne `│` seule sépare deux groupes de lignes.
3. Le résumé commence par `└─`. Un résumé de succès n'a pas de symbole.
4. Un échec finit par `└─ ✗ <texte>` et le code de sortie 1.
5. Une étape tient sur une ligne.

### Hors enveloppe

| Sortie                   | Forme                                                                                                                                     |
| ------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------- |
| `--help`                 | Texte de cobra (la bibliothèque qui lit la ligne de commande). Code 0.                                                                    |
| Erreur d'usage           | Message de cobra sur stderr, code 2.                                                                                                      |
| `ssh`                    | stdout porte seulement les octets du relais ssh. Un échec donne une ligne `la-boiste: <message>` sur stderr. Voir [ux/ssh.md](ux/ssh.md). |
| `wake`                   | Aucune sortie. Un échec donne une ligne `<message>` sur stderr, précédée de `la-boiste:`. Voir [ux/wake.md](ux/wake.md).                  |
| `supervisor run`         | Lignes de journal datées, sans symbole, sur stderr. Voir [ux/supervisor.md](ux/supervisor.md).                                            |
| Erreur avant l'enveloppe | Une ligne `<binaire>: <message>` sur stderr, code 1. Un message qui commence déjà par `la-boiste` n'est pas précédé du nom du binaire.    |

Le décor de cobra (`Usage:`, `Flags:`, `Available Commands:`) et ses messages d'usage restent en anglais, quelle que soit la langue. Les textes d'aide des commandes suivent la langue : anglais par défaut, français avec `BOISTE_LANG=fr`.

### Bannière de `la-boiste-agent motd`

La bannière a un en-tête et un corps, sans résumé. Un `└` seul ferme le cadre. Voir [ux/motd.md](ux/motd.md).

## 3. Symboles

Le tableau suit `internal/ui/glyphs.go` et `internal/ui/ui.go`.

| Symbole     | Sens                                   | Couleur        | Code SGR |
| ----------- | -------------------------------------- | -------------- | -------- |
| `✓`         | Réussi, ou en bon état.                | vert           | `32`     |
| `▲`         | Attention : ne bloque pas, à regarder. | jaune          | `33`     |
| `✗`         | Échec : bloquant.                      | rouge          | `31`     |
| `?`         | Inconnu : la sonde n'a pas répondu.    | atténué        | `2`      |
| `●`         | Information neutre.                    | bleu           | `94`     |
| `–`         | Ignoré, sans objet.                    | atténué        | `2`      |
| `»`         | Conseil : ce qu'il faut faire ensuite. | atténué        | `2`      |
| `⠴ ⠦ ⠖ ⠲`   | Spinner : action en cours.             | cyan           | `36`     |
| `│ ┌ ┘ └ ─` | Cadre.                                 | atténué        | `2`      |
| `━`         | Cellule d'une jauge.                   | voir section 4 |          |

Chaque symbole a un seul sens. Les symboles restent distincts sans couleur.

`la-boiste` ne pose aucune question et n'a pas de menu : les glyphes `◆` et `›` et la section `◇  <titre>` n'existent pas.

### Largeur

- Toute sous-ligne (détail, aide, `More`) et toute ligne du journal de `up` est tronquée à 120 colonnes, rail compris. Une ligne plus longue finit par `…`.
- `✓ ✗ »` sont de largeur neutre.
- `◇ ● ▲ –` sont de largeur ambiguë. Un terminal en double largeur décale les colonnes.
- Les signes du spinner sont des caractères braille, de largeur 1.

## 4. Couleurs

| Élément                                                                                     | Couleur             | Code SGR   |
| ------------------------------------------------------------------------------------------- | ------------------- | ---------- |
| Logo (les deux lignes de signes braille)                                                    | blanc               | `97`       |
| Titre, à droite du rail (en entier, le mot `la-boiste` compris)                             | gris                | `90`       |
| Rail, cadre, règle, conseils `»`                                                            | atténué             | `2`        |
| Libellé d'un tableau                                                                        | bleu                | `94`       |
| Résultat (après `:` dans une ligne libre)                                                   | atténué             | `2`        |
| Commande citée dans un résumé (`Pour vérifier : la-boiste status.`, `lancer la-boiste up.`) | atténué et italique | `2;3`      |
| Date d'une ligne de `supervisor.log` montrée par `up` (`[2026-12-11 21:28:17]`)             | atténué             | `2`        |
| `✓`                                                                                         | vert                | `32`       |
| `▲`                                                                                         | jaune               | `33`       |
| `✗`                                                                                         | rouge               | `31`       |
| `●`                                                                                         | bleu                | `94`       |
| `?` et `–`                                                                                  | atténué             | `2`        |
| Spinner et `◇`                                                                              | cyan                | `36`       |
| Jauge : part utilisée                                                                       | magenta             | `35`       |
| Jauge : reste                                                                               | gris foncé          | `38;5;237` |

Règles :

- Aucune couleur si la variable `NO_COLOR` a une valeur non vide.
- Aucune couleur hors terminal (tube, journal, CI).
- La bannière de `la-boiste-agent motd` est toujours en couleur, même écrite dans un fichier.
- Les symboles `✓ ✗ ▲ ●` qui se trouvent dans une valeur sont colorés comme les symboles de ligne.

## 5. Lignes et colonnes

```text
●  Utilisateur     agent@boiste
✓  superviseur     en marche depuis 2h5m3s, 1 session(s) ouverte(s)
│                  » conseil
```

| Élément                     | Règle                                                                                                                                                                                                                          |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Ligne libre                 | Symbole en colonne 0, deux espaces, texte en colonne 3.                                                                                                                                                                        |
| Tableau                     | Libellé en colonnes 3 à 18 (16 colonnes), valeur à partir de la colonne 19.                                                                                                                                                    |
| Libellé trop long           | À partir de 16 caractères, la valeur reste sur la même ligne, deux espaces après le libellé. Dans `status`, toutes les valeurs partent d'une même colonne : le libellé le plus large plus deux espaces, sous-lignes comprises. |
| Valeur sur plusieurs lignes | `│` en colonne 0, puis la valeur en colonne 19.                                                                                                                                                                                |
| Détail                      | Sortie d'une commande, en sous-lignes à partir de la colonne 5. Dix lignes au plus : les dix dernières.                                                                                                                        |
| Conseil `»`                 | Sous-ligne : colonne 19 dans un tableau, colonne 5 sous une ligne libre.                                                                                                                                                       |
| Résultat                    | Dans une ligne libre, ce qui suit le premier `:` est écrit atténué.                                                                                                                                                            |
| Durées (`ui.Duration`)      | `18 s`, `1 min 42`, `30 min`, `2 h 05`.                                                                                                                                                                                        |
| Résumé                      | `└─ <phrase>` ou `└─ ✗ <phrase>`.                                                                                                                                                                                              |

Un détail ou un message n'affiche jamais un token ni une valeur secrète.

## 6. Étapes et spinner

Une étape tient sur une ligne : le libellé, puis `:` et le résultat.

- Sur un terminal, la ligne porte un spinner pendant l'action. Il change de signe toutes les 100 ms (`⠴ ⠦ ⠖ ⠲`).
- À la fin, la ligne est réécrite avec `✓`, `▲` ou `✗`, puis `:` et le résultat.
- Si l'étape dure plus de 5 secondes, la durée s'ajoute entre parenthèses, par exemple `(1 min 42)`.
- Hors terminal : aucune animation et aucune ligne de départ. Seule la ligne finale est écrite.
- Un échec écrit la fin de la sortie de la commande en sous-lignes (dix au plus).

Ctrl-C pendant un spinner :

1. Le spinner s'arrête.
2. La ligne est effacée et le curseur revient.
3. Le signal est transmis au reste du processus. Sans autre gestionnaire, le processus se termine.

Aucune ligne `Annulé` et aucun résumé ne sont écrits.

Commandes qui affichent un spinner : `up`, `down`, `ssh` (seulement quand l'agent-sandbox démarre, sur stderr), `mcp add`, `mcp remove` (ligne `Mise à jour du vMCP`), `registry refresh` (une ligne par hôte), `registry add --creds static` et `registry token` (même ligne par hôte, après l'enregistrement du token).

## 7. Lieux

Deux binaires existent : `la-boiste` sur l'hôte et `la-boiste-agent` dans l'agent-sandbox. Une commande d'un binaire n'existe pas dans l'autre : c'est une commande inconnue, avec une erreur d'usage et le code 2.

| Lieu                              | Commandes                                                                           |
| --------------------------------- | ----------------------------------------------------------------------------------- |
| Hôte (`la-boiste`)                | `up`, `down`, `status`, `mcp`, `registry`, `ssh`, `wake`, `supervisor run` (cachée) |
| Agent-sandbox (`la-boiste-agent`) | `status`, `motd`, `_ serve` (cachée)                                                |

## 8. Codes de sortie

Les codes sont décidés dans `internal/clirun/run.go`.

| Code | Cas                                                          |
| ---- | ------------------------------------------------------------ |
| 0    | Succès.                                                      |
| 1    | Toute autre erreur, y compris une ligne KO de `status`.      |
| 2    | Erreur d'usage : commande, argument ou option inconnu.       |
| 10   | `supervisor run` : arrêt de l'agent-sandbox pour inactivité. |

`--help` et l'absence d'argument affichent l'aide avec le code 0.

Formes du résumé :

| Situation           | Forme                                        |
| ------------------- | -------------------------------------------- |
| Succès              | `└─ <phrase>`                                |
| Succès avec suite   | `└─ Pour vérifier : la-boiste status.`       |
| Succès avec chiffre | `└─ 2 préfixe(s) déclaré(s).`                |
| Échec               | `└─ ✗ <commande> a échoué : voir ci-dessus.` |
| État KO             | `└─ ✗ État KO : voir ci-dessus.`             |

## 9. Titres par commande

| Commande                              | Ligne 1                                          | Ligne 2                   |
| ------------------------------------- | ------------------------------------------------ | ------------------------- |
| `up`                                  | Démarrage de (`Mise à jour de` avec `--upgrade`) | l'agent-sandbox           |
| `down`                                | Arrêt de                                         | la pile                   |
| `status`, `la-boiste-agent status`    | État de                                          | l'agent-sandbox           |
| `mcp list`                            | Serveurs MCP                                     | reliés au vMCP            |
| `mcp add`                             | Ajout                                            | d'un serveur MCP          |
| `mcp remove`                          | Retrait                                          | d'un serveur MCP          |
| `registry list`, `add`, `remove`      | Registres OCI                                    | lus par zot               |
| `registry refresh`, `status`, `token` | Tokens                                           | des registres             |
| `la-boiste-agent motd`                | Bienvenue dans                                   | l'agent-sandbox la-boiste |
| `ssh`, `wake`, `supervisor run`       | pas d'en-tête                                    |                           |

## 10. Langue

La langue est l'anglais par défaut. `BOISTE_LANG=fr` passe l'affichage en français : libellés, résumés, erreurs. La langue se lit une fois, au lancement de la commande, dans l'ordre `BOISTE_LANG`, `LC_ALL`, `LANG` : la première variable définie décide. Seul le préfixe compte (`fr_FR.UTF-8` est français). Toute autre valeur, non définie comprise, donne l'anglais.

Un message sans traduction française s'affiche en anglais. Restent tels quels, dans toutes les langues :

- les noms techniques (docker, zot, vMCP, BuildKit, ssh) ;
- les sorties des outils externes ;
- les noms de commandes, de fichiers et de variables.
