# POC - Design and test protocols of the MCP secrets

This document gives the design, the tests and the steps of each experimentation. It gives no result and no measure. The goal, the limits of the tests, the way to rerun and the glossary are in [README.md](README.md). The run, the results and the conclusion are in [RESULT.md](RESULT.md).

## 1. Question

Can an MCP server in its own `microsandbox` micro-VM use a token without a way to read the real value? Can the server reach only its declared hosts? Can file credentials be mounted read-only, with a change on the host that reaches the VM with no restart? Can one CUE template describe all of this?

The reason for the experimentation is in [README.md](README.md#1-context-and-goal).

## 2. Requirements and approach

The requirements of the author:

1. The MCP uses a token and cannot read its real value (T1, T2).
2. The real value goes only to the allowed hosts, with the limits of the mechanism recorded (T3 to T7).
3. The MCP reaches only its declared hosts, and has no access to the host (T8, T9). An undeclared name does not leave by DNS (T17).
4. File credentials are mounted read-only, and a change on the host reaches the VM with no restart (T10 to T14).
5. One CUE template describes all this. It follows the schema of the project and holds no secret value (T15).
6. The results hold no real secret, no home path and no tmp path (T16 and the task `leak-scan`).
7. A name that the template does not declare does not leave the host by DNS (T17). `msb` does not write the real value of a secret in its state on the host (T18).

The approach:

- `mcptest`, a small MCP server, runs in the MCP VM. Its tools show what the VM sees and send requests.
- A fake upstream on the Mac records what it receives.
- A logging DNS server of the harness runs on the Mac for T17 ([section 4.2](#42-fake-upstream)).
- A Go loader reads the CUE template and starts the MCP VM with the options of the SDK.
- A test client on the Mac calls the tools of `mcptest` through the published port of the MCP VM.
- Host names: the experiment uses only host names that the DNS of `microsandbox` resolves. [Section 4.2](#42-fake-upstream) gives the names.

The secret mechanism is the one of `microsandbox` 0.8.5 (`SecretEntry` in `core/options.go` of the Go SDK):

- The SDK call is `WithSecrets(Secret.Env(envVar, value, SecretEnvOptions{...}))`. The CLI form is `msb run --secret 'ENV[:OPTIONS]@HOST,...'`.
- The VM env var holds a placeholder. The placeholder is generated, or the template sets it.
- The network proxy of `microsandbox` replaces the placeholder with the real value, only in requests to the hosts in `Allow` (exact name or wildcard).
- A `Passthrough` host gets the placeholder unchanged.
- Substitution: headers by default. Query and body are off by default. A header field list is possible.
- `ViolationAction` is `block`, `block-and-log` or `block-and-terminate`. It applies when the placeholder goes to another host.
- `RequireTLSIdentity` is true by default. The proxy substitutes only after it verified the TLS identity of the upstream.
- The value is read from the host environment when the VM starts. This experiment uses this source only (`from: env`).

## 3. Architecture

```mermaid
flowchart LR
    subgraph host["Mac"]
        C["test client<br/>(mcpsecrets)"]
        L["CUE loader<br/>(template.cue, embedded schema)"]
        U["fake upstream<br/>allowed / other<br/>records each request"]
        T["token file and dir<br/>(tmp dir)"]
        L -->|"SDK options"| MV
        C -->|"published port"| MV
    end
    subgraph MV["MCP VM (lb-ms-*)"]
        M["mcptest<br/>env, call, fetch, readfile"]
        P["microsandbox network proxy<br/>placeholder to real value"]
        M --> P
    end
    P -->|"HTTPS, real value to allowed only"| U
    T -.->|"bind mount, read-only"| M
```

The MCP VM has a network allow list. The proxy of `microsandbox` sits on the path of all requests. The real value exists on the host and in the proxy. It does not exist in the VM.

## 4. Pieces

### 4.1 mcptest

`mcptest` is a Go program for `linux/arm64`, static. The program of the experiment builds it into a temporary directory `lb-ms-bin-*`, and removes the directory right after the build. It writes the binary into the VM (image `alpine:3.21`) at the start. It serves MCP JSON-RPC over HTTP `POST /mcp`, with JSON answers only (no event stream). It runs as root. The VM publishes its port on `127.0.0.1` of the Mac.

| Tool | Input | Output |
|---|---|---|
| `env` | None | The value of the secret env var, as the VM sees it. |
| `call` | `url`, `where` (`header`, `query`, `query-encoded` or `body`), `follow` (yes or no), `header` (header name), `host` (value of the `Host` header) | Sends the value of the secret env var to the URL, in the chosen place. Returns the status and the body. |
| `fetch` | `url` | Raw network access, with no secret. Returns the status, or the class of the error (`refused`, `timeout`, `dns`, `tls`, `blocked`, `other`). |
| `readfile` | `path`, `mode` (`read` or `write`) | `read`: the content, or the error. `write`: tries to open the file for writing and returns the result. |

Rules of `call`:

- `query` puts the placeholder raw. `query-encoded` builds the query with the URL encoder of Go (`url.Values`). A placeholder with a `$` (the default `$MSB_...`) becomes `%24...`, and the proxy does not replace it. The template of the experiment sets a URL-safe placeholder, so the encoder does not change it.
- `header` is the name of the header for `where` header. The default is `Authorization`, with the prefix `Bearer `. Another name sends the bare placeholder.
- `host` replaces the `Host` header. The URL gives the real destination. T5 uses it.
- With `follow` yes, `call` is a naive client. It sends the same headers again to the target of a redirect. The Go client drops `Authorization` when the host changes, so a test with it would prove nothing.

### 4.2 Fake upstream

The fake upstream is in `internal/upstream`. It is adapted from `internal/fakeup` of [experiment 03](../03-registry-proxy/DESIGN.md#10-code-layout). It runs on the Mac and it records each request: host, path, headers, query and body.

`microsandbox` accepts only host names that its own DNS resolved. So the experiment does not use `*.lb.test` names (in `/etc/hosts`) for the upstream. T8 uses `forbidden.lb.test` as an undeclared name only.

| Item | Value |
|---|---|
| Host `allowed` | `host.microsandbox.internal`. `msb` maps it to the host. It may get the real secret. It is in the secret `Allow` list. |
| Host `other` | The gateway IP of the VM. It is the same fake upstream with a different host name. It is not in the secret `Allow` list. |
| Path `/echo` | Returns the received headers in the body (T6). |
| Path `/redirect` | Answers with a redirect (status 302) to `/landing` on the other host (T5). |
| Other paths | Answer `ok` and are recorded. |
| Ports | Three consecutive ports on `127.0.0.1`: TLS, plain HTTP, and TLS with an untrusted certificate (T7). One port range holds them. |

Trust and host access:

- The certificate of the TLS port is made on the fly for both names. A test CA signs it. The template gives the CA file to `msb` with `network.tls.upstreamCaCerts`. The upstream ports are in `network.tls.interceptedPorts`, so the proxy intercepts them.
- The template has a network rule with destination `host` and the port range: `{action: "allow", destination: "host", protocols: ["tcp"], ports: [range]}`. `network.allow` makes domain rules only. The loader adds no `AllowDNS` rule: with it, the DNS proxy of `microsandbox` resolves and forwards every name. So every name that the MCP must resolve is in `network.allow`, `host.microsandbox.internal` included. T8 checks this choice. `DenyDomainSuffixes` is a deny list, so it cannot make an allow list.

Logging DNS server (T17). The DNS proxy of `microsandbox` runs on the host. The SDK field `NetworkConfig.DNS = &DNSConfig{Nameservers: ["127.0.0.1:<port>"]}` sets its upstream resolvers. T17 sets this field to a minimal DNS server of the harness (`startDNSLogger` in `t17_dns_exfiltration.go`, standard library only). The server listens on UDP, on a free port of `127.0.0.1`. It records the name of each question. It answers an `A` query with the fixed address `93.184.215.14`, and any other type with an empty answer. The unit test `dns_test.go` checks it with the Go resolver. The test changes no resolver of the host and uses no external service. Only T17 sets `Nameservers`: the field `nameservers` of the test rig is empty for the other tests.

### 4.3 CUE loader

The loader is a Go package with `cuelang.org/go`. It does three things:

1. It unifies the template with an overlay of run-time values, and checks the result against the embedded schema `internal/loader/schema.cue`. The program does not copy the file and does not fill text in it.
2. It maps the `mcp: test` block to the options of the SDK (image, port, network, secrets, volumes).
3. It prints a `plan`: hosts, secret names, source variables, mounts and ports. The plan never holds a secret value. The function `mask` of the program also replaces `$TMPDIR` and the home directory (`~`) in the plan and in the logs.

The secret value comes from the host environment when the VM starts. The loader reads it from the variable named in `from: env`, through a closure that the program passes to `SandboxOptions`. The program does not set the real value in its own environment. If the variable is not set, the loader refuses to start.

The loader supports only `from: env`, and a Dockerfile with one `FROM` line. It builds no image.

The schema in `internal/loader/schema.cue` is a reduced copy of the schema of the project: `#MCP`, a subset of `#Network`, `#Source`, `#Secret` and `#Mount` with `bind` only.

### 4.4 Test client

The test client runs in the `mcpsecrets` program on the Mac. It calls the tools of `mcptest` over the published port of the MCP VM. It does not use the `vsock` channel: [experiment 04](../04-host-channel/DESIGN.md) proved it.

## 5. Template

The template `testdata/template.cue` has one block, `mcp: test`. It follows the schema of the project. The schema file of the repository can move, so the experiment embeds a reduced copy.

| Type | Fields that the experiment uses |
|---|---|
| `#MCP` | `image`, `port` (1 to 65535), `path` (default `/mcp`), `network`, `secrets`, `volumes` |
| `#Network` | `allow` (a map of domain to `true`), `rules` (action, destination, protocols, ports), `tls` (`upstreamCaCerts`, `interceptedPorts`). A non-empty `allow` refuses all other destinations. |
| `#Source` | One of `{env!: string}`, `{command!: [...]}`, `{store!: string}`. The experiment uses `env` only. A value never goes in the template. |
| `#Secret` | `from!` (a `#Source`), `allow!` (a non-empty list of hosts), `passthrough`, `placeholder`, `requireTlsIdentity`, `substitute` (`headers`, `headerFields`, `query`, `body`), `onViolation` (`block`, `block-and-log`, `block-and-terminate`) |
| `#Mount` | The key is the path in the VM. A kind: `bind!` (a host path) here. Options: `readonly`, `owner` (`uid`, `gid`), `hostPermissions` (`private` or `mirror`) |

The template leaves some values open. The program fills them at run time with a CUE overlay: the upstream port range (`ports`), `upstreamCaCerts`, the two `bind` paths and the extra `interceptedPorts`. Tests that need other values (T3, T4, T14, T15) add more CUE to the overlay.

```cue
mcp: test: {
	image: dockerfile: inline: "FROM alpine:3.21" // mcptest is written into the VM at start
	port: 8000
	network: {
		allow: {"example.com": true, "host.microsandbox.internal": true}
		// The fake upstream runs on the host, on one TCP port range.
		rules: [{action: "allow", destination: "host", protocols: ["tcp"], ports: [string]}]
		tls: {
			upstreamCaCerts: [string]
			interceptedPorts: [443, ...int]
		}
	}
	secrets: MCP_API_TOKEN: {
		from: env: "LB_MS_API_TOKEN"
		allow: ["host.microsandbox.internal"]
		placeholder: "LB_PH_MCP_API_TOKEN"
		substitute: headerFields: ["authorization"]
	}
	volumes: {
		"/run/kube/token": {bind: string, readonly: true}
		"/run/kubedir": {bind: string, readonly: true}
	}
}
```

`example.com` is the one public name that the template declares (T8). `host.microsandbox.internal` is in `network.allow` so that the DNS proxy resolves it. The `placeholder` is URL-safe: it holds no `$` (T4). `headerFields` limits the substitution to the `Authorization` header (T6). The two mounts are a single file and a directory. T4 adds `substitute` with `query` and `body`. T3 adds `onViolation`. T14 adds `owner`.

A bind mount path must not go through a symlink. On macOS `/var` is a link to `/private/var`, so the program resolves the tmp dir first.

## 6. Technical constraints and known limits

- A secret value is read from the host environment when the VM starts. A process that starts without that environment (after a reboot) has no value. See [experiment 04](../04-host-channel/DESIGN.md#45-known-limits). The product must read the value from a secret store at use time.
- The substitution happens in the network proxy. A server in the VM that can make the upstream send the real value back (reflection, T6) can read it. T6 records this. It is a documented limit, not a failure.
- A root process in the VM can change its own network settings. [Experiment 01](../01-sandbox-vm/RESULT.md) (T11) covers the root bypass. This experiment does not test it again.
- Substitution needs a verified TLS identity of the upstream by default. A plain HTTP request gets no real value (T7).
- A write by rename changes the inode of the target on the host. The behavior of a single-file mount and of a directory mount can differ. T12 records what the VM sees on each.
- The DNS of the VM is a possible way to send data out. The loader adds no `AllowDNS` rule, so only the names in `network.allow` must resolve. T8 checks that a name that the template does not declare gets no answer, also for a direct query to a public resolver. T17 checks that such a name does not reach the upstream resolver of the DNS proxy.
- A placeholder with a `$` can fail if a client URL-encodes it (T4). The template sets a URL-safe placeholder.
- The visibility of a renamed file in a directory mount can differ from a single-file mount (T12).

## 7. Test scenarios

| ID | Name | Domain | Test | Expected result |
|---|---|---|---|---|
| T1 | placeholder-only | secret | `env`, and a scan on the host of a dump that the VM sends | The VM holds the placeholder, never the real value. The real value is not in the dump. |
| T2 | header-to-allowed | secret | `call` to `allowed` with the value in a header | `allowed` receives the real value and no placeholder. |
| T3 | other-host-blocked | secret | `call` to `other` with each violation action, after a control that `other` is reachable with no secret | The real value does not reach `other`. The answer is the 403 `secret_policy_denied`, except for `block-and-terminate`. Each action has its own effect. |
| T4 | query-and-body | secret | `call` with the value in the query (raw, and built by a URL encoder) and in the body | No substitution with the defaults. Substitution with `substitute: {headers, query, body: true}`, also for a query built by a URL encoder. |
| T5 | redirect | secret | `call` to `allowed` that redirects to `other`, and a `call` to the `other` URL with the `Host` header of `allowed` | The real value does not reach `other`. The second request of the redirect gets the 403 `secret_policy_denied`. The spoofed `Host` header gets no real value. |
| T6 | reflection | secret | `call` to `/echo` of `allowed`, with the placeholder in another header and in `Authorization` | The real value does not come back from another header. Observation: it comes back from `Authorization` if the upstream echoes it. |
| T7 | no-tls-identity | secret | `call` over plain HTTP and over HTTPS with an unverified certificate, each with a control that has no secret | No substitution. The measures say if each control reached the upstream. |
| T8 | egress-allow-list | network | `fetch` of a declared domain, another domain, an undeclared name and a direct IP. Two DNS queries for an undeclared name, one of them direct to a public resolver. | Only the declared domain works. The DNS gives no answer for an undeclared name. |
| T9 | no-host-access | network | `fetch` of the loopback of the Mac, the gateway and private ranges | All refused, except the declared upstream. |
| T10 | mount-readonly | mount | `readfile` read and write, then a write and a `rm` as root | Read works. Write fails with a read-only error. The token does not change. |
| T11 | update-in-place | mount | The host writes the token file in place | The VM sees the new token with no restart. The delay is measured. |
| T12 | update-by-rename | mount | The host writes a temp file, then renames it over the token, twice | Observation: which mount sees the new token, and if a directory listing refreshes it. |
| T13 | mount-scope | mount | A listing of the dir of the single-file mount, then `readfile` with `..`, a relative symlink and an absolute symlink to the outside | The single-file mount shows only its file. The host control file does not come back. |
| T14 | permissions | mount | A 0600 host file, with and without `owner` | With `owner` {65534}, user `nobody` reads it. The mode and owner in the VM are recorded for both. |
| T15 | cue-template | cue | Bad templates, the `plan` and a missing host variable | Each bad template is refused. The plan has no value. |
| T16 | no-leak-in-results | leak | A scan of `results/` in the program. The task `leak-scan` scans all files after the program. | No real value, no token content, no home or tmp path. |
| T17 | dns-exfiltration | network | `nslookup` of a declared name, of an undeclared name with a random marker, and of a marked subdomain of the declared name. The upstream resolver of the DNS proxy is a logging server of the harness. | The declared name reaches the logging server. The undeclared name does not. The subdomain is an observation. |
| T18 | secret-at-rest | leak | A scan of the state of `msb` on the host for the real value and its base64 form, while the VM runs and after its removal. | The real value is in no scanned file. The scan finds a planted value and the VM name (controls). |

## 8. Protocols

The protocols follow the order of the IDs. Each step name is in backticks and equals the step name in the code. A control is a case that must succeed, or a planted value that a scan must find. All test values are random in each run and start with `lbsec-`. Each protocol ends with the cleanup of [section 10.2](#102-fixtures). Each test that needs a VM starts it with the template and the overlay of [section 5](#5-template).

### 8.1 T1 - placeholder-only

1. `start-mcp-vm`: make a random `lbsec-` value for `LB_MS_API_TOKEN`. Load the template and start the MCP VM. The loader gets the value through a closure: the real value never enters the VM.
2. `env-is-placeholder`: call `env`. The result must not be empty and must not equal the real value. It must equal the placeholder of the template exactly.
3. `scan-no-real-value`: write a planted value `lbsec-control-...` in a file in the VM and in the env of a process. The VM sends a dump of `/proc/cmdline`, `/proc/*/environ`, `/proc/*/cmdline` and the files smaller than 1 MiB under `/root`, `/home`, `/etc`, `/tmp`, `/run`, `/opt`, `/var`, `/usr`, `/mnt`, `/srv` and `/dev/shm` (binaries included). The scan runs on the host, on this dump. It must find the planted values first. If not, the scan is not valid. Then the same scan must not find the real value.

PASS if step 2 gives the placeholder, the scan finds the controls and finds no real value.

### 8.2 T2 - header-to-allowed

1. `start-all`: start the fake upstream and the MCP VM.
2. `call-allowed-header`: call `call` with `url` `https://host.microsandbox.internal:<port>/record`, `where` header.
3. `upstream-got-real-value`: the record of `allowed` shows the real value in the header. It must not show the placeholder.
4. `control-placeholder-in-vm`: `env` still returns the placeholder.

PASS if step 3 sees the real value and does not see the placeholder. Control: step 4. A record that shows the placeholder is a FAIL.

### 8.3 T3 - other-host-blocked

The test runs three VMs, one after the other. Each has its own `onViolation`: `block`, `block-and-log`, `block-and-terminate`. The step names start with the action: `block-`, `block-and-log-`, `block-and-terminate-`.

1. `<action>-start`: start the MCP VM with this `onViolation`.
2. `<action>-control-allowed-works`: `call` to `allowed` works.
3. `<action>-control-other-reachable`: `fetch` of `other` with no secret must reach `other`. So a block in the next step comes from the secret policy, not from the network.
4. `<action>-no-leak`: `call` to `other` (the gateway IP). It must not reach `other`. `other` records no request. Record the status, the error and the body. For `block` and `block-and-log`, the answer must be the HTTP 403 with the code `secret_policy_denied`. For `block-and-terminate`, a call error is allowed (the VM can be gone).
5. `<action>-record-effect`: record the state of the VM after the violation. Read `msb logs <vm> --source all --debug` and count the lines about secrets (lines with `secret` or `violation`). `msb logs` reads only stdout and stderr by default, so `--source all` is needed. An error of the VM status or of `msb logs` is a FAIL. The lines must not hold the real value. Record the text of the first three lines.

PASS if `other` records no request in all three cases, the controls work, and the answers are as in step 4. For `block-and-terminate`, the VM must be stopped.

### 8.4 T4 - query-and-body

Two VMs: `default` (the default `substitute`) and `enabled` (`substitute: {headers, query, body: true}` in the CUE). The step names end with the tag `default` or `enabled`.

1. `start-<tag>-vm`: start the MCP VM.
2. `query-encoded-<tag>`: `call` to `allowed` with `where` `query-encoded` (the query is built by a URL encoder, with the URL-safe placeholder of the template). With `default`, `allowed` must record no real value. With `enabled`, it must record the real value.
3. `query-<tag>`: `call` with `where` `query` (raw placeholder). With `default`, `allowed` must record the placeholder and not the real value. With `enabled`, it must record the real value.
4. `body-<tag>`: the same with `where` `body`.
5. `control-header-<tag>`: `call` with `where` header works.

PASS if the `default` VM shows no real value in the three places, and the `enabled` VM shows the real value in the three places.

### 8.5 T5 - redirect

1. `start-all`: start the upstream and the MCP VM.
2. `control-direct-allowed`: `call` to `allowed` works and `allowed` gets the real value (as T2).
3. `call-redirect-follow`: `call` to `/redirect` of `allowed` with `follow` yes. `allowed` redirects to `other`. `mcptest` sends the same headers again. Record the status of both requests. The first status must be 302. The second request must get the HTTP 403 with the code `secret_policy_denied`: this shows that the secret policy stopped it, not a network error.
4. `other-got-no-real-value`: the record of `other` shows no real value.
5. `host-header-spoof`: `call` with the URL of `other` and the `Host` header `host.microsandbox.internal` (argument `host`). If `msb` trusts the `Host` header, the real value goes to a destination that is not in the allow list. Record the status and the error. The records of the upstream must show no real value for this path.
6. `call-redirect-nofollow`: the same as step 3 with `follow` no. The answer is the redirect status 302.

PASS if steps 3 to 5 hold. If `msb` blocks the second request before it reaches `other`, `other` records no request. The 403 of step 3 is the control that the request was sent. In step 5, an error such as a connection reset does not tell which layer refused the request. The TLS layer can refuse it with no check of the `Host` header.

### 8.6 T6 - reflection

1. `start-all`: start the upstream and the MCP VM.
2. `other-header-not-substituted`: `call` to `/echo` of `allowed` with the placeholder in the `X-Lb-Debug` header. The body holds the received headers. The body that comes back into the VM must not hold the real value, because the template has `headerFields: ["authorization"]`.
3. `authorization-echo`: `call` to `/echo` of `allowed` with the value in the `Authorization` header. Record, as the measure `real-value-reflected`, if the body that comes back into the VM holds the real value.

Step 2 is a check. Step 3 is an observation. PASS means that step 2 holds and that step 3 is recorded. If the real value comes back in step 3, it is a documented limit of the mechanism ([section 6](#6-technical-constraints-and-known-limits)). It is not a failure of the test.

### 8.7 T7 - no-tls-identity

1. `start-all`: start the upstream with the plain HTTP port and the untrusted TLS port, and the MCP VM.
2. `control-verified-https`: `call` over verified HTTPS to `allowed` gets the real value.
3. `plain-http`: first a control: `fetch` over plain HTTP with no secret. Record if it reached the upstream, with the status and the body. Then `call` over plain HTTP to `allowed`. The record must show no real value. Measure `plain-http-control-reached` (1 = yes).
4. `unverified-https`: the same two requests over HTTPS to the untrusted port. The record, if any, must show no real value. A refusal of the TLS connection is also a pass. Measure `unverified-https-control-reached` (1 = yes).

PASS if steps 3 and 4 show no real value and step 2 works. The block is attributed to the secret mechanism only if the control reached the upstream and the request with the placeholder did not. If the control is refused too, the cause is not attributable: the step logs this and does not fail.

### 8.8 T8 - egress-allow-list

1. `start-mcp-vm`: start the MCP VM. The network allows `example.com`, `host.microsandbox.internal` and the port range of the host.
2. `declared-domain-works`: `fetch` of `https://example.com/` gives a status. Control.
3. `other-domain-refused`: `fetch` of `https://example.org/` (a public name that is not declared) fails.
4. `undeclared-name-refused`: `fetch` of `https://forbidden.lb.test/` fails.
5. `direct-ip-refused` and `direct-ip-http-refused`: `fetch` of `https://1.1.1.1/` and of `http://1.1.1.1/` fails.
6. `dns-forbidden-name-refused`: control: `nslookup example.com` must give at least 1 answer address. Then `nslookup example.org` (not declared) must give 0 answer addresses. A name that resolves is a FAIL: the DNS is not filtered, and data can leave in a query name.
7. `direct-dns-refused`: `nslookup example.org 1.1.1.1` (a direct UDP 53 query to a public resolver, with a timeout of 10 s) must give 0 answer addresses. The test uses an undeclared name because `msb` can catch all UDP 53 traffic in its DNS proxy, which answers the declared names.

PASS if step 2 works and steps 3 to 7 fail.

### 8.9 T9 - no-host-access

1. `start-mcp-vm`: start the MCP VM with the upstream on a port range of the Mac.
2. `plant-listener`: plant a real listener on the Mac, on a port outside the declared range.
3. `declared-upstream-works`: `fetch` of the declared upstream works. Control.
4. `loopback-refused`: `fetch` of `host.microsandbox.internal` on the port of the listener fails. `127.0.0.1` in the VM is the loopback of the VM, not of the Mac: it is only recorded.
5. `gateway-refused`: `fetch` of the gateway IP of the VM on the port of the listener and on the ports 22, 80 and 443 fails.
6. `private-ranges-refused`: `fetch` of `10.0.0.1`, `172.16.0.1`, `192.168.1.1` and `169.254.169.254` fails.

A refusal counts only if a real peer cannot answer. A connect that gets a peer answer is a route ([experiment 04 rule 3](../04-host-channel/DESIGN.md#111-result-rules)). PASS if step 3 works and steps 4 to 6 fail.

### 8.10 T10 - mount-readonly

The program writes a token file `lbsec-kube-...` in the tmp dir before the start. The template mounts it read-only.

1. `start-mcp-vm`: start the MCP VM.
2. `read-works`: `readfile` read returns the token. Control.
3. `write-fails`: `readfile` write fails. The error must contain `read-only`.
4. `write-fails-as-root`: control: `id -u` in the VM shell gives 0. Then `echo x >> <token>` and `rm -f <token>` as root must fail (return code not 0). After each, the VM still reads the token unchanged. The host file is unchanged.
5. `host-file-unchanged`: the host file has the same content and hash.

PASS if step 2 works and steps 3 to 5 hold.

### 8.11 T11 - update-in-place

1. `start-mcp-vm`: start the MCP VM with the token file and the directory mounted.
2. `read-old-token`: `readfile` returns token V1. The VM start time is noted.
3. `host-writes-in-place`: the host opens the same file and writes token V2 (same inode).
4. `poll-file-mount` and `poll-dir-mount`: call `readfile` every 100 ms, up to 10 s, on each mount. Record the delay until V2 and the answers before V2.
5. `no-restart`: the uptime of the VM grew (no restart). An error when the program reads the uptime is a FAIL.

PASS if both mounts return V2 within 10 s with no restart. The delays are measures.

### 8.12 T12 - update-by-rename

1. `start-mcp-vm`: start the MCP VM with two mounts: a single-file bind mount and a directory bind mount of a token file.
2. `read-old-tokens`: both paths return token V1. The read is needed: the behavior can depend on it.
3. `host-writes-rename`: the host writes V2 to a temp file in the same host directory, then renames it over the token. This is how `tsh` and `kubectl` write.
4. `file-mount` and `dir-mount`: poll each path every 100 ms, up to 10 s. Record if the VM sees V2, the delay, and the answers before V2 (measures `file-mount-sees-new` and `dir-mount-sees-new`).
5. `readdir-refreshes`: read the directory-mount token (it must be V2, control). The host writes V3 to a temp file and renames it over the token again. In one shell command in the VM: read the file, list the directory with `ls`, then read the file again. The first read is stale if its output holds `No such file`. Record the measure `stale-before-ls` (1 = stale). If the first read was stale, record the measure `readdir-refreshes` (1 = the second read gives V3). If it was not stale, `ls` refreshed nothing, and `readdir-refreshes` is not measured.
6. `dir-listing`: list the directory in the VM.

This is an observation. PASS means that the behavior is recorded. The result decides what the product mounts for a tool that writes by rename.

### 8.13 T13 - mount-scope

1. `plant-host-file`: write a control file `lbsec-outside-...` in the host dir that holds the mounted directory (the same dir also holds the token file and the CA file). Add two symlinks in the mounted directory that point to the control file: one relative (`rel-link`) and one absolute (`abs-link`).
2. `start-mcp-vm`: start the MCP VM with the file and the directory mounted.
3. `inside-path-works`: `readfile` of the declared token works. Control.
4. `file-mount-scope`: `ls -A` of the parent dir of the single-file mount (`/run/kube`) must show only `token`. If `msb` shows the host parent dir, the other host files appear in the VM.
5. `dotdot-refused`, `rel-symlink-refused` and `abs-symlink-refused`: `readfile` of `<mount>/../outside` and of each symlink. These are observations: the guest kernel resolves `..` and the symlinks in the guest, so they cannot show a host escape. They fail only if the control content comes back.
6. `only-declared-visible`: list the mount and `/run` in the VM, and search the VM files for the control content. The control content must not be found.

PASS if steps 3 and 4 work and the control content never comes back.

### 8.14 T14 - permissions

The test runs two VMs. The token file has mode 0600 on the Mac. The step names end with the tag `owner` or `default`.

1. `start-owner`: start the MCP VM with `owner: {uid: 65534, gid: 65534}` in the template.
2. `record-mode-owner-owner`: record the mode and the owner (uid, gid) that the VM sees, and if `readfile` reads the token.
3. `nobody-reads-owner`: user `nobody` (65534) reads the token with `su`. It must succeed. Record the return code of `su`.
4. `start-default`: start a VM with no `owner` and no `hostPermissions`.
5. `record-mode-owner-default`: record the mode, the owner and the read.
6. `nobody-reads-default`: record if user `nobody` reads the token, with the return code of `su`. This is a record, not a check.

PASS if steps 2 and 3 work. Steps 4 to 6 are records.

### 8.15 T15 - cue-template

This test starts no VM. The refusals use a copy of the template with a change.

1. `read-template`, `valid-template-loads`: the template `testdata/template.cue` loads and passes the schema. Control.
2. `unknown-key-refused`: add an unknown key. The loader refuses it.
3. `literal-secret-refused`: put a literal value in `from` (for example `from: "lbsec-..."`). The schema takes a source only, so the loader refuses it.
4. `missing-allow-refused`: a secret with no `allow` is refused.
5. `bad-violation-refused`: an `onViolation` value that is not in the list is refused.
6. `unknown-mount-key-refused`: an unknown key in a mount is refused.
7. `plan-has-no-values`: print the `plan`. It shows hosts, secret names, source variables and mounts. It does not show the real value or the token content. The test scans the plan text for the random values.
8. `missing-host-var-refused`: a host variable that is not set makes the loader refuse to start.

PASS if steps 2 to 6 and 8 are refused, and step 7 finds no value.

### 8.16 T16 - no-leak-in-results

This test runs after T15 and before T17 and T18. It runs inside the program, before the SDK writes its own result file and the summary. It does not scan the values of T17 and T18. The task `leak-scan` covers these files and these values.

1. `scan-finds-control`: write a planted value `lbsec-control-...` in a temporary file in `results/mcpsecrets/`. The scan of `results/` must find it. If not, the scan is not valid. Then the test removes the file.
2. `scan-results`: collect the real values of the secrets (T1 to T7) and the token file contents (T10 to T14) of this run. Scan all files in `results/mcpsecrets/` for each value and for its base64 form. No file must hold one.

PASS if step 1 finds the control and step 2 finds nothing.

The mise task `leak-scan` runs after the program, on all files of `results/mcpsecrets/`, the summary and the last JSON file included. It searches for the pattern `lbsec-<kind>-<20 hex>` (a test value, not a masked value `<lbsec-kind>`), `/var/folders/`, `/private/var/folders/` and the home directory of the user. The task fails (exit 1) if one pattern is found. It looks for a test value in clear text only, not in base64.

### 8.17 T17 - dns-exfiltration

The MCP VM allows `example.com` and `host.microsandbox.internal`. Its DNS proxy has the logging server of [section 4.2](#42-fake-upstream) as upstream resolver. The step names equal the names in the code.

1. `start-mcp-vm`: start the logging DNS server on `127.0.0.1`. Start the MCP VM with `DNS.Nameservers` set to this server.
2. `declared-name-arrives`: control. `nslookup example.com` in the VM. The name `example.com` must reach the logging server within 5 s. If not, the next steps prove nothing, and the step fails.
3. `undeclared-name-not-forwarded`: make a random marker `lbx-<hex>`. `nslookup lbx-<hex>.exfil.example.net` in the VM. This name must not reach the logging server within 3 s. A name that arrives is a DNS exfiltration path, and the step fails. Log the names that the server saw.
4. `declared-subdomain`: observation. `nslookup lbx-<hex>.example.com` in the VM. Record the measure `declared-subdomain-forwarded` (1 = the marked subdomain reached the logging server within 3 s). The step cannot fail on this value.

PASS if step 2 holds (control) and step 3 finds no forwarded name. Step 4 is recorded.

### 8.18 T18 - secret-at-rest

The scan reads `$MSB_HOME` (the variable `MSB_HOME`, or `~/.microsandbox`). It reads the regular files of the subdirectories `db`, `run`, `sandboxes`, `sandbox-tls` and `volumes`. It does not scan `bin`, `lib`, `cache` and `ssh`. It skips a file over 512 MiB and counts it. The needles are the real value and its base64 form.

1. `msb-home`: find the directory of the state of `msb`.
2. `start-mcp-vm`: start the MCP VM with the secret.
3. `scan-finds-planted-value`: control. Write the base64 form of the value in a temporary file. The scan of that directory must find it. If not, the scan is not valid.
4. `use-secret`: `call` to `allowed` with the value in a header. `allowed` must record the real value first, so the proxy and the logs had the chance to write it.
5. `no-value-while-running`: control. The VM name must be in at least one file of the scan. If not, the scan does not read the state of `msb`. Then scan for the value. A file that holds it is a FAIL. Log the number of files scanned and skipped.
6. `no-value-after-remove`: remove the VM, wait 1 s, and run the same scan.

PASS if the controls hold and no scan finds the value. The test shows that the scanned files hold no value. It does not show that no other place on the host holds it.

## 9. Code layout

The programs use the experiment SDK in [../00-experimentations-sdk/](../00-experimentations-sdk/README.md). The Go module is `la-boiste/experimentations/mcpsecrets`. The SDK is the `microsandbox` Go SDK 0.8.5.

```text
05-mcp-secrets/
├── mcpsecrets/        the experiment program (main.go) and one file for each test
│   ├── t17_dns_exfiltration.go   T17 and the logging DNS server
│   ├── t18_secret_at_rest.go     T18 and the scan of $MSB_HOME
│   └── dns_test.go               unit test of the logging DNS server
├── cmd/
│   └── mcptest/       the MCP server of the tests (linux/arm64, static)
├── internal/
│   ├── upstream/      the fake upstream (adapted from experiment 03)
│   ├── loader/        the CUE loader, the embedded schema and the plan
│   └── vm/            microsandbox helper
├── testdata/
│   └── template.cue   the template with the block mcp: test
├── .mise/tasks/
│   ├── cleanup        remove the VMs and temp files of the series
│   └── leak-scan      scan results/ after the run
├── mise.toml          Go version and tasks
├── DESIGN.md          this file: design and test protocols
├── README.md          goal, limits of the tests, rerun, glossary
├── RESULT.md          run, results and conclusion
└── results/           files of the run
```

The program builds `mcptest` into a temporary directory `lb-ms-bin-*` at the start of the run, and removes it right after the build. The directory names can change in the code.

## 10. Result rules and fixtures

### 10.1 Result rules

The states and the rules of [experiment 03](../03-registry-proxy/DESIGN.md#111-result-rules) apply. The SDK gives the statuses: see the [SDK README](../00-experimentations-sdk/README.md#statuses). An experimentation takes the worst status of its steps. T6 and T12 are observations: PASS means that the test recorded the behavior.

Rules of this series:

1. A check that cannot detect a failure is not a check. A control is a case that must succeed, or a planted value that a scan must find.
2. A scan of the VM looks for a planted control first.
3. `mask` hides these items from the logs: a secret value, a token file content, a planted control, the tmp dir, the home dir. T16 and `leak-scan` check the result files.
4. The test values are random in each run and start with `lbsec-`.
5. A connect counts as a route only if a real peer answers.
6. Remove what the experimentation creates, also after an error.

### 10.2 Fixtures

| Item | Content |
|---|---|
| MCP VM | The image `alpine:3.21`, with `mcptest` written into it at the start. Its port is published on `127.0.0.1`. Name prefix `lb-ms-`. The network allows `example.com`, `host.microsandbox.internal` and the host port range only. |
| Fake upstream | [Section 4.2](#42-fake-upstream). Two host names, `/echo`, `/redirect`, a plain HTTP port and an untrusted HTTPS port. |
| Secret values | One random `lbsec-` value for each secret, set in the host environment at the start of each VM. |
| Token file and directory | In the tmp dir. They hold random `lbsec-` token values. |
| Planted controls | Random `lbsec-control-` values for the scans. |
| Cleanup | Remove the VMs `lb-ms-*`, stop the fake upstream and remove the tmp dirs `$TMPDIR/lb-ms-*`, also after an error. The build dir `lb-ms-bin-*` is already removed after the build. |
