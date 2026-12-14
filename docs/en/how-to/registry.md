# Add a registry and refresh its credentials

This page explains how to declare the OCI registries that the agent-sandbox can read, and how to renew their tokens.

An OCI registry is a server that stores images and charts. zot is the registry of the *la-boiste*: it acts as a read-only cache in front of the registries you declare. A token is a temporary access key.

Related pages: [the zot registry](../explanation/composants/registry.md), [the host CLI](../reference/cli-utilisateur.md), [the state files](../reference/fichiers-d-etat.md).

These commands run on the host.

## Before you start

- With a running supervisor, `registry` already runs (`la-boiste up`). Without a supervisor, `add` and `remove` write the files and the change is picked up at the next `la-boiste up`.
- For GCR or Artifact Registry: `gcloud` is installed and logged in (`gcloud auth login`).
- For ghcr.io with the `gh` module: `gh` is installed and logged in.

The `gcloud` or `gh` program is looked up in `/opt/homebrew/bin`, `/usr/local/bin`, `/usr/bin` and `/bin`. The `PATH` is not read. For another path, set `GCLOUD_BIN` or `GH_BIN`.

## Add a GCR or Artifact Registry prefix

```sh
la-boiste registry add europe-west9-docker.pkg.dev/<project>/<repository>
la-boiste registry refresh europe-west9-docker.pkg.dev
```

The `gcr` module is chosen automatically for the hosts `gcr.io`, `<region>.gcr.io` and `<region>-docker.pkg.dev`.

A prefix is a full path: `<project>` or `<project>/<repository>`. Wildcards are refused.

## Add a public prefix

With no option, a host that is not GCR is read without authentication:

```sh
la-boiste registry add <host>/<prefix>
```

## Add ghcr.io with the GitHub account

```sh
la-boiste registry add ghcr.io/<org> --creds gh
la-boiste registry refresh ghcr.io
```

The token comes from `gh auth token`. It carries the rights of the whole GitHub account. For narrower access, use a fine-grained personal token with `--creds static`.

## Add a registry with a personal token

```sh
la-boiste registry add ghcr.io/<org> --creds static < token-file
```

The command reads the token on standard input. It refuses:

- a token passed as an argument;
- a terminal (what you type would be displayed);
- an empty token.

The token is stored in `~/.config/boiste/creds/<host>` (mode 600, folder 700). The command then writes `credentials.json` for zot.

Once the token is saved, a second prefix on the same host does not read it again.

To replace the token:

```sh
la-boiste registry token ghcr.io < new-token-file
```

## Refresh the tokens

Tokens are never renewed automatically, by choice. No *la-boiste* process does it. You run the command:

```sh
la-boiste registry refresh
```

The `gcr` token lasts about an hour. Run the command again when it expires.

- With no argument: all hosts.
- With `<host>` or `<host>/<prefix>`: that host only. An undeclared host is refused.

A failure keeps the old token and makes the command exit with code 1. The cause is printed, for example `gcloud auth login on the host`.

zot rereads its tokens within a few seconds. `refresh` does not recreate the service.

## Check

```sh
la-boiste registry list
la-boiste registry status
```

`registry status` prints, per host: the module, `token obtained` or the reason, the token date and whether it is present in `credentials.json`. It never prints a token.

## Remove a prefix

```sh
la-boiste registry remove <host>/<prefix>
```

When the last prefix of a host is removed, the host is removed too, along with its token in `credentials.json` and its personal token `~/.config/boiste/creds/<host>`, which is deleted.

After `add` or `remove`, the supervisor recreates the `registry` and `buildkit` services. If a session is open, the recreation waits for the last session to close. Without a supervisor, the change is picked up at the next `la-boiste up`.

## Read an image from the agent-sandbox

In the agent-sandbox, the registry is called `registry:5000`. It speaks plain HTTP. The reference has the form `registry:5000/<upstream host>/<path>`.

| Tool            | Required option                                   |
| --------------- | ------------------------------------------------- |
| `helm`          | `--plain-http`                                    |
| `crane`         | `--insecure`                                      |
| `docker buildx` | none (BuildKit is configured for `registry:5000`) |

A host declared with a prefix is also a BuildKit mirror. A `FROM <host>/<path>` then goes through zot, without you writing `registry:5000`.

The agent-sandbox cannot push anything. No registry identity exists there.
