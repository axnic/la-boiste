# Private network

An MCP server reads a Kubernetes cluster on your local network.

## What it shows

- A rule for one private address and one port.
- A file of the Host (`kind: "file"`), mounted read-only in one MCP server.
- An agent that uses the cluster with no network access and no credential.

## Files

| File | Use |
|---|---|
| `la-boiste.cue` | The environment |
| `rbac-readonly.yaml` | A read-only ServiceAccount |
| `kubeconfig.example` | The shape of the credential file |

## Prepare

```sh
kubectl apply -f rbac-readonly.yaml
kubectl create token mcp-readonly --duration=24h
cp kubeconfig.example ~/.kube/mcp-readonly   # then fill it in
chmod 600 ~/.kube/mcp-readonly
```

Set the address of your cluster in `la-boiste.cue` and in the kubeconfig. Replace the image with your Kubernetes MCP server.

## Run

```sh
la-boiste check
la-boiste plan    # read the private network warning
la-boiste start
```

## Not tested

- A private address in `allowOutbound`. The network filter blocks private addresses by default.
- TLS of the cluster API through the network filter, with a private CA.
- The owner of the mounted file: a file with mode 0600 belongs to root in the MicroVM.
