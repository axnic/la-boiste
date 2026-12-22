# Summary

| ID | Name | Domain | Status | Duration (ms) |
|---|---|---|---|---|
| T1 | placeholder-only | secret | PASS | 2070 |
| T2 | header-to-allowed | secret | PASS | 535 |
| T3 | other-host-blocked | secret | PASS | 7869 |
| T4 | query-and-body | secret | PASS | 984 |
| T5 | redirect | secret | PASS | 527 |
| T6 | reflection | secret | PASS | 473 |
| T7 | no-tls-identity | secret | PASS | 540 |
| T8 | egress-allow-list | network | PASS | 644 |
| T9 | no-host-access | network | PASS | 481 |
| T10 | mount-readonly | mount | PASS | 543 |
| T11 | update-in-place | mount | PASS | 468 |
| T12 | update-by-rename | mount | PASS | 5599 |
| T13 | mount-scope | mount | PASS | 612 |
| T14 | permissions | mount | PASS | 1069 |
| T15 | cue-template | cue | PASS | 6 |
| T16 | no-leak-in-results | leak | PASS | 4 |
| T17 | dns-exfiltration | network | PASS | 6717 |
| T18 | secret-at-rest | leak | PASS | 1667 |

PASS: 18, FAIL: 0, PARTIAL: 0, SKIP: 0
