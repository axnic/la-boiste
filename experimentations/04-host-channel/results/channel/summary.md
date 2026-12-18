# Summary

| ID | Name | Domain | Status | Duration (ms) |
|---|---|---|---|---|
| T1 | no-host-route | isolation | PASS | 4871 |
| T2 | vm-separation | isolation | PASS | 4953 |
| T3 | socket-identity | isolation | PASS | 2115 |
| T4 | registry-over-vsock | registry | PASS | 31410 |
| T5 | mcp-http | mcp | PASS | 8929 |
| T6 | mcp-stdio | mcp | PASS | 9042 |
| T7 | ssh-agent-filter | agent | PASS | 967 |
| T8 | git-ssh-sign-push | git | PASS | 1627 |
| T9 | daemon-kill | lifecycle | PASS | 3400 |
| T10 | vm-crash | lifecycle | PASS | 5968 |
| T11 | keeper-kill-revive | lifecycle | PASS | 15460 |
| T12 | vsock-reconnect | lifecycle | PASS | 22617 |
| T13 | no-listener-at-boot | lifecycle | PASS | 546 |
| T14 | down | lifecycle | PASS | 22017 |
| T15 | throughput | performance | PASS | 28441 |
| T16 | concurrency | performance | PASS | 20427 |
| T17 | msb-proxy | option | FAIL | 998 |

PASS: 16, FAIL: 1, PARTIAL: 0, SKIP: 0
