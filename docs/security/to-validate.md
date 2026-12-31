# To validate

La boiste is before 1.0 and largely vibe-coded. The owner reviewed a good part of the code, not all of it. Sandboxes ran
on macOS only, on one Apple Silicon Mac, and no CI job starts one. Do not trust an unchecked line below.

Each line links to the [test records](https://github.com/axnic/la-boiste/tree/experimentations/verification).

## Code and isolation

- [ ] Line-by-line review and fuzz test of the MCP service, the registry proxy and the SSH agent filter
      ([record][daemon]).
- [ ] MicroVM escape: msb and the hypervisor are not audited, and no test tries one ([records][all]).
- [ ] No other path to root for the agent user with Podman ([record][daemon]).
- [ ] Approval IDs of commands on a real start: unit tests only ([record][cli]).

## Platforms and tools

- [ ] A sandbox on Linux, arm64 or x64. The CLI alone ran, in containers ([record][platforms]).
- [ ] A declared [`user`](../configuration/image.md#user) in a real MicroVM: login, owners and stop. Unit tests only.
- [ ] A second Host, and msb versions other than the tested ones ([record][platforms]).
- [ ] An ADE other than Orca, for example VS Code Remote-SSH, and the Orca desktop application ([record][platforms]).

## Network

- [ ] Direct IP, changed resolver, forged `Host`, domain fronting, UDP and QUIC: tried with a prototype, not with
      la boiste ([record][network]).
- [ ] No route to the Host, metadata address or MCP MicroVM: same prototype only ([record][network]).
- [ ] `"@private"`, and `"@public"` in strict mode or in an MCP server ([record][network]).
- [ ] Wildcard rules ([record][network]).
- [ ] IPv6 on Linux, or on a Host with an IPv6 network ([record][network]).
- [ ] DNS names that are not declared, with strict mode off ([record][network]).
- [ ] What an open build reaches on the Host and the local network ([record][build]).
- [ ] Ports that msb and the builder open on the Host, checked with `lsof` ([record][network]).
- [ ] Loopback ports and `~/.microsandbox`, from a second user account ([records][all]).
- [ ] A change of the network rules applied to a real MicroVM ([records][all]).

## Secrets

- [ ] A real agent session with a placeholder for a real token ([record][secrets]).
- [ ] An agent CLI that accepts an API key placeholder, and the sign-in of Codex ([record][secrets]).
- [ ] HTTP/2, and a wildcard in `sendTo` ([record][secrets]).
- [ ] The real value in the binaries, cache and SSH files of msb ([record][secrets]).
- [ ] Keychain items after `la-boiste remove` or a change of a value ([record][secrets]).
- [ ] Where msb keeps the values on Linux ([records][all]).
- [ ] A private container registry with a credential ([record][agents]).

[all]: https://github.com/axnic/la-boiste/tree/experimentations/verification
[platforms]: https://github.com/axnic/la-boiste/blob/experimentations/verification/platforms.md
[network]: https://github.com/axnic/la-boiste/blob/experimentations/verification/network.md
[secrets]: https://github.com/axnic/la-boiste/blob/experimentations/verification/secrets.md
[daemon]: https://github.com/axnic/la-boiste/blob/experimentations/verification/daemon.md
[build]: https://github.com/axnic/la-boiste/blob/experimentations/verification/build.md
[agents]: https://github.com/axnic/la-boiste/blob/experimentations/verification/agents.md
[cli]: https://github.com/axnic/la-boiste/blob/experimentations/verification/cli.md
