# Référence : sortie de `status`

Cette page donne les lignes que `la-boiste status` (sur l'hôte) et `la-boiste-agent status` (dans l'agent-sandbox) affichent, avec leur sens.

Les deux commandes lisent l'état et ne changent rien. Pour interpréter une ligne en défaut : [diagnostiquer.md](../how-to/diagnostiquer.md).

Pages liées : [CLI utilisateur](cli-utilisateur.md), [CLI de l'agent-sandbox](cli-agent-sandbox.md), [fiche de `status`](ux/status.md), [fiche de `motd`](ux/motd.md).

## Format

Une ligne par contrôle : un symbole, un libellé, puis un détail. Un conseil `»` peut suivre sur une sous-ligne.

| Verdict      | Symbole           |
| ------------ | ----------------- |
| ok           | `✓`               |
| warn         | `▲`               |
| skip         | `–`               |
| ko           | `✗`               |
| sans verdict | `✗` (lu comme KO) |

```text
✓  superviseur     en marche depuis 2h5m3s, 1 session(s) ouverte(s)
✓  agent-sandbox   en marche
✓  registry        en marche
–  relais          aucun port relayé
✓  inactivité      1 session(s) ouverte(s) : pas d'arrêt
✓  mcp echo        relié
✓  la-boiste-agent    répond
✓  vMCP            répond, 1 outil(s)
✓  MCP echo        1 outil(s)
✓  registre        zot registry:5000 (lecture seule)
✓  BuildKit        buildkit:1234
✓  Claude MCP      la-boiste connecté
│
└─ État OK.
```

La durée du superviseur est écrite comme Go l'écrit : `2h5m3s`.

## Lignes de `la-boiste status` (hôte)

Le superviseur construit ces lignes à chaque appel, dans cet ordre.

| Libellé         | Valeurs                                                                                                                                                                                                                                    |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `superviseur`   | `en marche depuis <durée>, <n> session(s) ouverte(s)` (ok).                                                                                                                                                                                |
| `agent-sandbox` | `en marche` (ok) ; `arrêté` avec le conseil `lance la-boiste up` (ko) ; `état inconnu : <erreur>` (warn) quand docker ne répond pas.                                                                                                          |
| `vMCP`          | Même forme que `agent-sandbox`. La ligne existe seulement si `mcp.json` a au moins un backend relié.                                                                                                                                       |
| `registry`      | Même forme que `agent-sandbox`.                                                                                                                                                                                                            |
| `relais`        | `aucun port relayé` (skip) ; `<n> port(s) relayé(s)` (ok) ; `pas de relais` (skip) si le relais n'est pas configuré.                                                                                                                       |
| `inactivité`    | `arrêt après inactivité désactivé (BOISTE_IDLE_MINUTES=0)` (skip) ; `<n> session(s) ouverte(s) : pas d'arrêt` (ok) ; `arrêt dans <durée> sans session` (ok).                                                                               |
| `mcp <nom>`     | Un par backend, seulement quand l'agent-sandbox tourne. `relié` (ok) ; `vMCP : backend défaillant` (ko) ; `vMCP : <état>` (warn) ; `absent de l'état de santé du vMCP` (warn) ; `vMCP injoignable depuis l'agent-sandbox : <erreur>` (ko). |
| `la-boiste-agent`  | `pas encore sondé` (skip) ; `répond` (ok) ; `<n> échec(s) : <erreur>` (warn, moins de 10 échecs de suite) ; `la-boiste-agent KO : <n> échecs : <erreur>` (ko, 10 échecs de suite).                                                            |

Quand `la-boiste-agent` répond, ses propres lignes suivent (section suivante).

Les lignes `mcp <nom>` viennent de la santé du vMCP. Le superviseur la lit depuis l'agent-sandbox (`curl http://vmcp:4483/api/backends/health`), parce que l'hôte ne joint pas le vMCP. États du vMCP : `healthy`, `degraded`, `unhealthy`, `unknown`.

## Lignes de `la-boiste-agent status` (agent-sandbox)

Le serveur de l'agent les calcule dans l'agent-sandbox.

| Libellé         | Valeurs                                                                                                                                                       |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `vMCP`          | `répond, <n> outil(s)` (ok) ; `injoignable sur vmcp:4483 : <erreur>`, `tools/list : <erreur>` ou `aucun outil exposé` (ko).                                   |
| `MCP <backend>` | `<n> outil(s)` (ok). Une ligne par backend, d'après le préfixe des noms d'outils (`<backend>_<outil>`).                                                       |
| `registre`      | `zot registry:5000 (lecture seule)` (ok, HTTP 200) ; `zot registry:5000 joignable, authentification requise` (ok, HTTP 401) ; `HTTP <code>` ou l'erreur (ko). |
| `BuildKit`      | `buildkit:1234` (ok) ; `buildkit:1234 injoignable` (ko).                                                                                                      |
| `Claude MCP`    | `la-boiste connecté` (ok) ; `la-boiste non connecté (claude mcp add)` (warn) ; `claude absent du PATH` (skip) ; l'erreur d'exécution (ko).                          |

Sans MCP relié, la ligne `vMCP` de `la-boiste status` est sautée : `–  vMCP  aucun MCP relié`. C'est le superviseur qui la saute. `la-boiste-agent status`, lancé dans l'agent-sandbox, ne la saute pas : sa sonde affiche `✗  vMCP  injoignable sur vmcp:4483 : <erreur>`.

Délais des sondes : 5 secondes pour le vMCP, le registre et BuildKit (1 seconde pour la connexion BuildKit), 60 secondes pour `claude mcp list`.

Le registre répond 401 à un client sans identifiant : c'est la réponse attendue, car l'agent-sandbox n'a aucun identifiant.

## Superviseur arrêté

Sur l'hôte, un superviseur arrêté n'est pas un KO. La commande écrit l'en-tête, puis `└─ Superviseur arrêté : lancer la-boiste up.` avec le code 0.

## Code de sortie

| Code | Cas                                                                                                                    |
| ---- | ---------------------------------------------------------------------------------------------------------------------- |
| 0    | Aucune ligne KO. Les lignes warn et skip ne comptent pas.                                                              |
| 1    | Au moins une ligne ko ou sans verdict. Résumé `└─ ✗ État KO : voir ci-dessus.` Ou erreur de l'appel : `└─ ✗ <erreur>`. |

## Fichier d'état écrit par le superviseur

Le superviseur écrit aussi `<état>/share/status`, à chaque tour (toutes les 15 secondes) et après chaque `Refresh`. Personne ne le lit : l'agent-sandbox ne l'ouvre pas. Format : [fichiers-d-etat.md](fichiers-d-etat.md#sharestatus).
