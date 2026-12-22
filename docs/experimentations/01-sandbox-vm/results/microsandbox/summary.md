# Summary

| ID | Name | Domain | Status | Duration (ms) |
|---|---|---|---|---|
| T1 | memory-limit | memory | PASS | 361941 |
| T2 | hot-grow | memory | PASS | 5803 |
| T3 | memory-consumption | memory | PASS | 96504 |
| T4 | memory-release | memory | PASS | 245008 |
| T5 | memory-load | memory | PASS | 143201 |
| T6 | density | memory | PASS | 63876 |
| T7 | cpu-limit | memory | PASS | 106470 |
| T8 | outgoing-filter | network | PARTIAL | 13172 |
| T9 | sandbox-isolation | network | PASS | 8921 |
| T10 | sandbox-communication | network | FAIL | 754 |
| T11 | root-bypass | network | PASS | 548 |
| T12 | mcp-access | network | PASS | 412 |
| T13 | microvm-isolation | network | PARTIAL | 250284 |
| T14 | volume-persistence | lifecycle | PASS | 708 |
| T15 | volume-rebuild | lifecycle | PASS | 695 |
| T16 | volume-lifecycle | lifecycle | PASS | 1975 |
| T17 | start-time | lifecycle | PASS | 65002 |
| T18 | stop-start | lifecycle | PASS | 1648 |
| T19 | guest-crash | lifecycle | PASS | 676 |
| T20 | virt-crash | lifecycle | PASS | 689 |
| T21 | resource-cleanup | lifecycle | PASS | 5097 |
| T22 | ssh-access | integration | PARTIAL | 1340 |
| T23 | no-host-key | integration | PASS | 3066 |
| T24 | signed-commit | integration | PASS | 1619 |
| T25 | ssh-agent | integration | PASS | 2007 |
| T26 | docker | integration | PASS | 7692 |
| T27 | workspace-rebuild | scenario | PASS | 1880 |

PASS: 23, FAIL: 1, PARTIAL: 3, SKIP: 0
