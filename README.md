# Experimentations of la boiste

The experiments that support the technical choices of [la boiste](https://github.com/axnic/la-boiste). This branch has no common history with `main` and holds only the experiments, one folder each. Do not merge it, and do not delete it: the documentation of `main` links to it.

The results stay as they were when they ran.

| Experiment | Subject |
|---|---|
| [00-experimentations-sdk](00-experimentations-sdk/README.md) | Experiment SDK |
| [01-sandbox-vm](01-sandbox-vm/README.md) | Comparison of microsandbox and smolvm |
| [02-build-image](02-build-image/README.md) | Build of OCI images from a Dockerfile |
| [03-registry-proxy](03-registry-proxy/README.md) | Registry proxy in Go, no registry credential in the VM |
| [04-host-channel](04-host-channel/README.md) | One vsock channel for all host services of the VM |
| [05-mcp-secrets](05-mcp-secrets/README.md) | Secrets and files of an MCP server in its own micro-VM |
| [06-managed-image](06-managed-image/README.md) | Managed image generated from one CUE file |
| [07-image-features](07-image-features/README.md) | Container engines in the managed image, behind the registry proxy |
| [08-persistence](08-persistence/README.md) | Persistent volumes across a rebuild of the managed image |
| [09-end-to-end](09-end-to-end/README.md) | The six steps of the validation plan, end to end, from one template |
| [10-sandbox-secrets](10-sandbox-secrets/README.md) | Secrets of a coding agent in the sandbox |
| [11-mcp-aggregator](11-mcp-aggregator/README.md) | MCP aggregator for servers in micro-VMs |
| [12-mcp-aggregator-full](12-mcp-aggregator-full/README.md) | Full MCP aggregator, with one backend session for each client |
| [13-update-msb](13-update-msb/README.md) | Update of msb with existing data |
| [14-keychain-item](14-keychain-item/README.md) | Keychain items of msb for secrets |

The [verification records](verification/README.md) say which statements of the documentation were tested, how, and with which version of msb.

## Run an experiment

Put this branch in the folder `docs/experimentations` of a clone of `main`. Experiments 13 and 14 need this place, because they build the CLI:

```sh
git worktree add docs/experimentations experimentations
cd docs/experimentations
mise tasks
```

After a crash or Ctrl+C, run `mise run cleanup` in the folder of the experiment.
