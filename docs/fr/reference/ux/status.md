# Interface : `la-boiste status`

Cette fiche décrit ce que `la-boiste status` écrit à l'écran. La commande lit l'état et ne change rien.

Lieu : hôte. Titre : `État de` / `l'agent-sandbox`. Dans l'agent-sandbox, `la-boiste-agent status` a le même titre et la même mise en forme, avec les contrôles de l'agent.

Pages liées : [règles communes](../ux.md), [commande](../cli-utilisateur.md#status), [commande de l'agent-sandbox](../cli-agent-sandbox.md#status), [toutes les lignes](../statut.md), [diagnostiquer](../../how-to/diagnostiquer.md).

Un seul bloc de lignes, valeurs alignées dans une seule colonne (le libellé le plus large plus deux espaces, sous-lignes comprises). Un symbole par ligne, tiré du verdict : `✓` ok, `▲` warn, `–` skip, `✗` ko. Aucune question, aucun spinner.

## Vues

### État OK

Le superviseur répond et aucune ligne n'est KO.

```text
   ⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀   │ État de
   ⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭   │ l'agent-sandbox
┌─────────────────────┘
│
✓  superviseur     en marche depuis 2h5m3s, 0 session(s) ouverte(s)
✓  agent-sandbox   en marche
✓  registry        en marche
–  relais          aucun port relayé
✓  inactivité      arrêt dans 29m30s sans session
✓  la-boiste-agent répond
✓  vMCP            répond, 2 outil(s)
✓  registre        zot registry:5000 (lecture seule)
│
└─ État OK.
```

Sans serveur MCP relié, la ligne `vMCP` de `la-boiste status` est sautée (`–`) : `–  vMCP            aucun MCP relié`. Ce n'est pas un échec.

Code 0.

### Superviseur arrêté

Aucun superviseur ne répond sur son socket. Ce n'est pas un KO.

```text
   ⣇⡀ ⢀⡀ ⠄ ⢀⣀ ⣰⡀ ⢀⡀   │ État de
   ⠧⠜ ⠣⠜ ⠇ ⠭⠕ ⠘⠤ ⠣⠭   │ l'agent-sandbox
┌─────────────────────┘
│
└─ Superviseur arrêté : lancer la-boiste up.
```

Code 0.

### Agent-sandbox arrêté

Le superviseur répond, mais le conteneur de l'agent-sandbox ne tourne pas. Les lignes `mcp <nom>` n'existent pas. La ligne `la-boiste-agent` passe de `▲` à `✗` après 10 échecs de suite.

```text
✗  agent-sandbox   arrêté
│                  » lance la-boiste up
```

Résumé `└─ ✗ État KO : voir ci-dessus.` Code 1.

### Backend ou la-boiste-agent KO

```text
✗  mcp flaky       vMCP : backend défaillant
│
└─ ✗ État KO : voir ci-dessus.
```

Code 1.

### Échec de l'appel

Le superviseur répond à la connexion mais pas à l'appel :

```text
└─ ✗ <erreur>
```

Code 1.

## Transitions

| De     | Condition                          | Vers               | Code |
| ------ | ---------------------------------- | ------------------ | ---- |
| départ | aucun superviseur sur le socket    | superviseur arrêté | 0    |
| départ | superviseur joint, aucune ligne KO | état OK            | 0    |
| départ | au moins une ligne KO              | état KO            | 1    |
| départ | l'appel échoue                     | échec de l'appel   | 1    |
