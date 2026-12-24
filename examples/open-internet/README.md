# Open Internet

An environment with no list of hosts: the sandbox reaches every public address and name, except the sites that you deny. The local network stays closed.

## What it shows

- `"@public": true` opens every public address, and every name resolves ([Profile](../../docs/sandbox/network-reference.md#profile)).
- `"@private": false` says that the local network stays closed. It is the default: the line only documents it.
- A rule at `false` is a deny. It wins over `"@public"` and over every allow rule, so `pastebin.com` and the other sites of the file stay closed.
- `null` erases a rule that a wider level or the library wrote ([Values of a rule](../../docs/sandbox/network-reference.md#values-of-a-rule)).

## Cost

The agent can send data to any server that is not denied. A list of hosts is safer: use this file only when the list costs more than the risk. `check` warns about `@public`.

## Run

```sh
la-boiste check
la-boiste plan    # shows the Internet node, and each deny as a dotted line (red when unchanged)
la-boiste start
la-boiste ssh
```

In the sandbox, `curl -I https://example.org` works and `curl -I https://pastebin.com` fails. Not known: this file on a real MicroVM with Claude Code (the `@public` result was verified at the msb layer only, see [Verification status](../../docs/verification.md)).
