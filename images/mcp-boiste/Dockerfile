# Image of the built-in MCP server (internal/mcpbuiltin): the backend the vMCP always links. See compose.yaml.
#
# It publishes NO port: compose.yaml must not declare `ports:` for it. It is reached only on the compose network, as
# http://mcp-boiste:4486/mcp. It runs as uid 1000, with a read-only root.

FROM golang:1.27.5-bookworm@sha256:d4287285014a0f2664e06158c254c19ac707abbdc2120e66cf6a5b6b6d29ed8f AS build
WORKDIR /src
# Named paths only: never COPY . . here.
COPY go.mod go.sum ./
COPY cmd/boiste-mcp/ cmd/boiste-mcp/
COPY internal/ internal/
COPY pkg/ pkg/
RUN CGO_ENABLED=0 go build -trimpath -o /out/boiste-mcp ./cmd/boiste-mcp

FROM debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e
RUN groupadd --gid 1000 agent && useradd --uid 1000 --gid 1000 --no-create-home agent
COPY --from=build /out/boiste-mcp /usr/local/bin/boiste-mcp
USER 1000:1000
ENTRYPOINT ["/usr/local/bin/boiste-mcp"]
