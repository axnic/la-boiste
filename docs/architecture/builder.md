# Builder

The builder is a MicroVM, `lb-builder`, that runs [BuildKit](../choices.md#buildkit). All sandboxes of the Host share it.

```mermaid
flowchart LR
  F[Dockerfile and context] --> B[builder: BuildKit]
  C[(layer cache)] <--> B
  B --> A[image archive]
  A --> M[msb image store]
  M --> S[new MicroVM]
```

| Item | Behavior |
|---|---|
| Life | Created at the first build, stopped after each build, started again for the next one. |
| Builds | One at a time on the Host. The next one waits. It also waits for free memory, up to 10 minutes. |
| Network | `build.allowOutbound`, plus the Alpine mirrors. Without this field, the whole Internet. |
| Cache | The volume `lb-builder-cache`, 32 GiB at least. It takes only the space it uses. |
| Recreation | A change of `build.allowOutbound` or `build.resources` recreates the MicroVM. The cache stays. |
| Result | msb gets the image as `lb-<name>-<image>:<hash>`, and the replaced image is removed. |

A larger `build.resources.disk` than the current cache empties the cache once. See [`image`](../configuration/image.md#image)
for the fields, [what a build can reach](../security/mcp-builder-volumes.md#builder), and [images](../cli/README.md#data).
To remove the builder and its cache, see [clean up](../day-2/clean-up.md).

## Stale image

An image is stale when its Dockerfile, build context, target or arguments change. `la-boiste start` builds it again,
and `la-boiste start --skip-build` keeps the old one.

> [!WARNING]
> A new base image or package on the Internet does not make an image stale. Run `la-boiste rebuild --no-cache`
> to get it.
