# Summary

| ID | Name | Domain | Status | Duration (ms) |
|---|---|---|---|---|
| T1 | cue-schema-generate | generator | PASS | 59 |
| T2 | image-build | image | PASS | 283163 |
| T3 | docker-daemon | docker | PASS | 1480 |
| T4 | docker-pull-run | docker | PASS | 2587 |
| T5 | docker-build | docker | PASS | 516 |
| T6 | docker-push | docker | PASS | 185 |
| T7 | podman-rootless | podman | PASS | 2624 |
| T8 | buildah-rootless | podman | PASS | 2094 |
| T9 | no-direct-egress | network | PASS | 5265 |
| T10 | token-scope | secret | PASS | 49587 |
| T11 | podman-root | podman | PASS | 4501 |
| T12 | no-leak-in-results | leak | PASS | 600 |

PASS: 12, FAIL: 0, PARTIAL: 0, SKIP: 0
