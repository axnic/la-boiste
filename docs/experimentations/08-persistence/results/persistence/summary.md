# Summary

| ID | Name | Domain | Status | Duration (ms) |
|---|---|---|---|---|
| T1 | cue-schema | schema | PASS | 80 |
| T2 | rebuild-new-image | persistence | PASS | 199119 |
| T3 | docker-storage-dir | engine | PASS | 7145 |
| T4 | docker-storage-disk | engine | PASS | 5699 |
| T5 | podman-storage-disk | engine | PASS | 331995 |
| T6 | compose-volume | engine | PASS | 19288 |
| T7 | no-instance-secret-in-volumes | secret | PASS | 196661 |
| T8 | orphan-and-owned | lifecycle | PASS | 1295 |
| T9 | hard-kill | crash | PASS | 11753 |
| T10 | host-disk | host | PASS | 4452 |
| T11 | no-leak-in-results | leak | PASS | 705 |

PASS: 11, FAIL: 0, PARTIAL: 0, SKIP: 0
