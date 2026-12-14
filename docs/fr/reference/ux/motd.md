# Interface : `la-boiste-agent motd`

Cette fiche décrit la bannière que `la-boiste-agent motd` écrit à chaque ouverture de session interactive dans l'agent-sandbox.

Lieu : agent-sandbox. Titre : `Bienvenue dans` / `l'agent-sandbox la-boiste`. La bannière est toujours en couleur et ne fait jamais échouer la connexion (code 0).

Pages liées : [règles communes](../ux.md), [commande](../cli-agent-sandbox.md#motd), [lignes de contrôle](../statut.md).

## Forme

La bannière n'a pas de résumé. Elle contient, dans l'ordre :

1. l'en-tête ;
2. la ligne `Utilisateur` ;
3. une ligne par contrôle de l'agent ;
4. une ligne `│` seule, puis les informations (`Disque (~/work)`, `Dépôts`, `Charge`) ;
5. un `└` seul.

La jauge sous `Disque (~/work)` est une ligne de 20 cellules `━` : la part utilisée en magenta, le reste en gris foncé. Le chiffre après `/` est la taille du volume. Si aucune information n'est lisible, ni la ligne `│` ni les informations ne sont écrites.

## Vues

### V1 : aucun défaut

Le serveur de l'agent répond et tous les contrôles sont `✓`.

```text
   ⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀   │ Bienvenue dans
   ⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭   │ l'agent-sandbox la-boiste
┌─────────────────────┘
│
●  Utilisateur     agent@boiste
✓  vMCP            répond, 3 outil(s)
✓  MCP gitlab      2 outil(s)
✓  MCP memex       1 outil(s)
✓  registre        zot registry:5000 (lecture seule)
✓  BuildKit        buildkit:1234
✓  Claude MCP      la-boiste connecté
│
●  Disque (~/work) 12.3G utilisés, 40.1G libres
│                  ━━━━━━━━━━━━━━━━━━━━  / 52.4G
●  Dépôts          7 dans ~/work
●  Charge          0.42 0.38 0.35
└
```

### V2 : contrôles en défaut

Au moins un contrôle est `✗` ou `▲` (vMCP injoignable, BuildKit injoignable, Claude non connecté). La bannière s'affiche quand même.

```text
●  Utilisateur     agent@boiste
✓  vMCP            répond, 3 outil(s)
✗  BuildKit        buildkit:1234 injoignable
–  Claude MCP      claude absent du PATH
```

### V3 : serveur de l'agent injoignable

Le serveur n'est pas lancé, ou le certificat du CLI manque. Une seule ligne de contrôle, `agent`, en `✗`, avec l'erreur. Les autres contrôles sont absents.

```text
●  Utilisateur     agent@boiste
✗  agent           agent injoignable : <erreur>
```

### V4 : volume de travail illisible

`~/work` ne se lit pas. Les lignes `Disque (~/work)` et `Dépôts` sont absentes. Il reste `Charge`, si `/proc/loadavg` se lit.

### V5 : erreur d'usage

Option ou argument inconnu : message d'usage de cobra, hors enveloppe, stderr, code 2.

`la-boiste motd` n'existe pas : sur l'hôte, `motd` est une commande inconnue (code 2). `la-boiste-agent motd` lancé sur l'hôte affiche la vue V3.

## Transitions

| Condition                                   | Vue                    | Code |
| ------------------------------------------- | ---------------------- | ---- |
| serveur joignable, aucun contrôle en défaut | V1                     | 0    |
| serveur joignable, un contrôle en défaut    | V2                     | 0    |
| serveur injoignable                         | V3                     | 0    |
| `~/work` illisible                          | V4                     | 0    |
| `/proc/loadavg` illisible                   | ligne `Charge` absente | 0    |
| option inconnue                             | V5                     | 2    |
