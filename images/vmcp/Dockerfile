# Image of the vMCP. See README.md.
#
# This service publishes NO port: no EXPOSE, and compose.yaml must not
# declare `ports:` for it. It is reachable only on the compose network.
# No Docker socket in the image nor at runtime. The config comes from a mount
# read-only on /etc/boiste.

# thv v0.68.0 built from the module. The module requires go 1.27 (its go.mod).
FROM golang:1.27.5-bookworm@sha256:d4287285014a0f2664e06158c254c19ac707abbdc2120e66cf6a5b6b6d29ed8f AS build
# Without -X, `thv version` prints "dev": the version is set at link time, as in the releases.
RUN CGO_ENABLED=0 go install -trimpath \
      -ldflags "-X github.com/stacklok/toolhive/pkg/versions.Version=v0.68.0" \
      github.com/stacklok/toolhive/cmd/thv@v0.68.0

FROM debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e
# ca-certificates: for the backends over HTTPS (without it, Go finds no CA).
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && groupadd --gid 1000 agent \
 && useradd --uid 1000 --gid 1000 --create-home agent
COPY --from=build /go/bin/thv /usr/local/bin/thv
USER 1000:1000
WORKDIR /home/agent
# No update check at startup: otherwise thv calls an external server.
ENV TOOLHIVE_SKIP_UPDATE_CHECK=true
# --host 0.0.0.0 is required: the default value (127.0.0.1) makes the vMCP
# unreachable from the other containers.
CMD ["thv", "vmcp", "serve", "--config", "/etc/boiste/vmcp.yaml", "--host", "0.0.0.0", "--port", "4483"]
