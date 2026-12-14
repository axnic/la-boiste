# Image du vMCP

Cette image lance `thv vmcp serve` sur `debian:bookworm-slim`, avec l'utilisateur d'uid 1000 et sans socket Docker.

- Version : `thv` v0.68.0 (`github.com/stacklok/toolhive/cmd/thv@v0.68.0`), compilé avec Go 1.27 (le module l'exige).
- Construction : `compose.yaml` nomme l'image (`${BOISTE_VMCP_IMAGE:-boiste-vmcp:0.68.0}`) `mise run install` la construit (tâche `image:build`) et `la-boiste up` la reconstruit à chaque appel, même sans backend. `mcp add` et `mcp remove` valident `vmcp.yaml` dans un conteneur de cette image.
- Règle : `compose.yaml` ne publie jamais le port du vMCP (4483). Il reste sur le réseau compose.

Pages liées : [le vMCP](../../docs/fr/explanation/composants/vmcp.md), [exposer ses MCP](../../docs/fr/how-to/mcp.md).
