# Summary

| ID | Name | Domain | Status | Duration (ms) |
|---|---|---|---|---|
| T1 | memory-limit | memory | PASS | 369674 |
| T2 | hot-grow | memory | PASS | 1549 |
| T3 | memory-consumption | memory | PASS | 106423 |
| T4 | memory-release | memory | PASS | 225806 |
| T5 | memory-load | memory | PASS | 105585 |
| T6 | density | memory | PASS | 75168 |
| T7 | cpu-limit | memory | PASS | 72529 |
| T8 | outgoing-filter | network | PARTIAL | 14179 |
| T9 | sandbox-isolation | network | PARTIAL | 4293 |
| T10 | sandbox-communication | network | FAIL | 3818 |
| T11 | root-bypass | network | PASS | 1456 |
| T12 | mcp-access | network | FAIL | 1660 |
| T13 | microvm-isolation | network | PARTIAL | 6775 |
| T14 | volume-persistence | lifecycle | SKIP | 26 |
| T15 | volume-rebuild | lifecycle | SKIP | 20 |
| T16 | volume-lifecycle | lifecycle | SKIP | 22 |
| T17 | start-time | lifecycle | PARTIAL | 122164 |
| T18 | stop-start | lifecycle | PASS | 2163 |
| T19 | guest-crash | lifecycle | PARTIAL | 5480 |
| T20 | virt-crash | lifecycle | PARTIAL | 2129 |
| T21 | resource-cleanup | lifecycle | PARTIAL | 10386 |
| T22 | ssh-access | integration | PARTIAL | 2588 |
| T23 | no-host-key | integration | PARTIAL | 1335 |
| T24 | signed-commit | integration | PASS | 1843 |
| T25 | ssh-agent | integration | PARTIAL | 1676 |
| T26 | docker | integration | PASS | 9029 |
| T27 | workspace-rebuild | scenario | PARTIAL | 3096 |

PASS: 11, FAIL: 2, PARTIAL: 11, SKIP: 3
