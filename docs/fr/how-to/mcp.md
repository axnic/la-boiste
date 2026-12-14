# Exposer ses MCP à l'agent-sandbox

Cette page explique comment relier un serveur MCP, déjà démarré sur l'hôte, au vMCP que l'agent-sandbox appelle.

Un serveur MCP donne des outils à l'agent. Le vMCP est un service de la-boiste qui regroupe tous vos serveurs MCP derrière une seule URL : `http://vmcp:4483/mcp`.

la-boiste ne lance pas vos serveurs MCP. Il relie leur URL au vMCP.

Pages liées : [le vMCP](../explanation/composants/vmcp.md), [le CLI de l'hôte](../reference/cli-utilisateur.md), [diagnostiquer](diagnostiquer.md), [les fichiers d'état](../reference/fichiers-d-etat.md).

Ces commandes se lancent sur l'hôte, jamais dans l'agent-sandbox.

## Avant de commencer

- `mise run install` a été lancé : il crée `mcp.json`.
- Docker répond.
- Le serveur MCP répond en HTTP ou en HTTPS.
- Le serveur écoute sur `127.0.0.1`, pas sur `0.0.0.0`. Voir « À savoir » plus bas.
- L'image du vMCP existe. Compose la nomme (`${BOISTE_VMCP_IMAGE:-boiste-vmcp:0.68.0}`). `mise run install` la construit (tâche `image:build`), donc `mcp add` marche après `install`, avant le premier `up`. `la-boiste up` reconstruit ensuite toutes les images à chaque appel, même sans backend. `mcp add` et `mcp remove` valident `vmcp.yaml` dans un conteneur jetable de cette image. Si elle manque, la commande écrit `image <image> absente : lancer mise run image:build`.

## Relier un serveur

1. Choisissez un nom : minuscules, chiffres et `-`.
2. Trouvez l'URL vue par le vMCP. Pour un service de l'hôte sur `127.0.0.1:<port>`, c'est `http://host.docker.internal:<port>/mcp`.
3. Lancez :

   ```sh
   la-boiste mcp add <nom> <url>
   ```

Que fait la commande ?

1. Elle vérifie le nom et l'URL.
2. Elle génère `vmcp.yaml`.
3. Elle valide `vmcp.yaml` dans un conteneur jetable (sans réseau).
4. Elle écrit `vmcp.yaml`, puis `mcp.json`.
5. Elle demande au superviseur de recréer le vMCP.

Le superviseur recrée le vMCP tout de suite s'il n'y a aucune session SSH. Sinon, il attend la fermeture de la dernière session. Quand la recréation a lieu, elle coupe les connexions MCP encore ouvertes. Les clients se reconnectent.

Sans superviseur en marche, rien n'est envoyé. Le prochain `la-boiste up` recrée le vMCP.

La commande refuse :

- un nom déjà présent dans `mcp.json` ;
- un nom invalide ;
- une URL avec identifiants (`user:pass@`) ;
- une URL avec un paramètre au nom sensible (`token`, `key`, `secret`, `password`, ...) ;
- un schéma autre que `http` ou `https`.

Quand une commande est refusée, rien n'est écrit.

## Vérifier

```sh
la-boiste mcp list
la-boiste status
```

`mcp list` donne une ligne par entrée et un bilan : `N MCP joignable(s), M en échec.` Un backend tout juste relié peut être KO quelques secondes. Relancez `la-boiste status` un peu plus tard.

## Retirer un serveur

```sh
la-boiste mcp remove <nom>
```

Le superviseur recrée le vMCP. Quand le dernier serveur est retiré :

- `vmcp.yaml` est renommé en `vmcp.yaml.bak` ;
- le superviseur arrête le service `vmcp` ;
- sans superviseur en marche, rien n'est arrêté.

La commande affiche `Aucun serveur MCP relié : le vMCP garde son backend intégré.`

Pour renommer un serveur ou changer son URL, retirez-le, puis reliez-le :

```sh
la-boiste mcp remove <nom>
la-boiste mcp add <nouveau-nom> <url>
```

## Un serveur stdio

Un serveur stdio est un programme qui parle sur son entrée et sa sortie, sans URL. la-boiste ne le relie pas. `la-boiste mcp list` le signale comme ignoré.

Pour le relier, exposez-le d'abord en HTTP avec un outil que vous lancez vous-même, puis reliez l'URL obtenue. Le code de la-boiste ne fournit aucune commande pour cela.

Exemple avec `mcp-proxy`, qui expose un serveur stdio en HTTP. Exemple à valider : les options viennent de `mcp-proxy --help`, pas d'un test avec la-boiste.

```sh
mcp-proxy --host 127.0.0.1 --port 8080 -- uvx mcp-server-fetch
```

`--host 127.0.0.1` garde le serveur sur le loopback de l'hôte, `--port` fixe le port, et ce qui suit `--` est la commande stdio. Reliez ensuite l'URL vue par le vMCP :

```sh
la-boiste mcp add fetch http://host.docker.internal:8080/mcp
```

Le chemin de l'URL (`/mcp` ou `/sse`) dépend du transport de `mcp-proxy` : à valider.

## À savoir

- Seules les entrées avec une `url` sont reliées. Les entrées avec `command` sont ignorées. Les en-têtes (`headers`) sont refusés.
- Le vMCP n'a aucune authentification (`incomingAuth: anonymous`). Tout processus de l'agent-sandbox peut l'appeler.
- L'agent-sandbox a donc les droits de tous les serveurs reliés. Reliez seulement ce que vous acceptez de lui confier.
- la-boiste n'impose aucune politique de droits (lecture seule, par exemple). Elle se règle côté serveur MCP.
- Le garde de l'agent-sandbox refuse l'adresse de l'hôte `host.docker.internal`. Il agit sur cette adresse seulement. Un service lié à `0.0.0.0` reste joignable par l'adresse du réseau local. Gardez les serveurs sur `127.0.0.1`.
- Si un serveur demande une connexion (une session expirée, par exemple), renouvelez-la sur l'hôte. la-boiste ne le détecte pas.
