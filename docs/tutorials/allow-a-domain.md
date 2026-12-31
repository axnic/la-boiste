# Allow a domain

Let the sandbox reach one more host; all others stay blocked.

## Find the name

A refused name fails in the sandbox with `Could not resolve host`. A tool can need several names, such as a download
host: add them one by one. `la-boiste logs` does not show refused requests.

## Add it

Add at the end of `Boistefile.cue`:

```cue
sandbox: allowOutbound: {
	"pypi.org:443":               true
	"files.pythonhosted.org:443": true
}
```

A name does not cover its subdomains: declare each one. The products (`claude`, `github`) open their own hosts.
The syntax of a rule is in [network](../configuration/network.md).

## Check

```sh
la-boiste check
la-boiste plan
la-boiste start
la-boiste ssh
```

[`plan`](../cli/changes.md#check-and-plan) lists the new rules. `start` replaces the MicroVM and keeps the volumes. In the sandbox:

```sh
curl -sS -o /dev/null -w '%{http_code}\n' https://pypi.org/simple/
curl -sS https://example.com/
```

The first prints `200`. The second fails with `Could not resolve host`.

## A database or a local service

Write the port. A rule with a name and a port other than 443 turns off
[strict mode](../security/network.md#strict-mode) for this sandbox, and `check` warns.

| The server | Rule |
|---|---|
| A public name, not HTTPS | `"db.example.com:5432": true` |
| A name with a private address | The same rule, and `allowPrivateDomains: true` |
| An address, no name | `"192.168.1.20:5432": true`, then connect by address |

```cue
sandbox: {
	allowOutbound: "db.corp.example.com:5432": true
	allowPrivateDomains: true
}
```

- A service on the Host itself is not reachable. Run it in the sandbox, with [containers](containers.md).
- An HTTPS server needs a certificate of a public CA.
- A database password cannot be a [secret](../security/secrets.md#secrets): it goes in `env`, and the agent reads it.
  Use an account with few rights.
- Private addresses open your local network: see [the risk](../security/network.md#network).
