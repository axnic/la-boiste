# Experiment SDK

## Purpose

The `experiment` package (import path `la-boiste/experimentations/sdk`) runs experimentations. Each run writes a log and a JSON result for each experimentation, and a summary.

## Quick start

```text
example/
├── main.go             experiment.Main(experiment.Config{Name: "example"})
├── t1_echo_hello.go    T1, struct EchoHello
├── t2_echo_twice.go    T2, struct EchoTwice (depends on T1)
├── t3_echo_other.go    T3, struct EchoOther
└── t4_always_fails.go  T4, struct AlwaysFails
```

```go
package main

import experiment "la-boiste/experimentations/sdk"
type EchoOther struct{ experiment.Info }

var _ = experiment.Register(&EchoOther{experiment.Info{ID: "T3", Name: "echo-other", Domain: "other"}})
func (x *EchoOther) Run(e *experiment.E) { e.Skip("not-applicable", "demo of a SKIP step") }
```

## Info fields

Embed `experiment.Info` in the struct and pass it to `Register`. `Register` returns its argument. It panics on an invalid Info or a duplicate ID.

| Field | Meaning |
|---|---|
| `ID` | Unique. Letters, digits and `-` only, for example `T3`. |
| `Name` | Kebab-case, for example `echo-other`. |
| `Domain` | Group name, selected with `--domain`. |
| `Description` | Shown in `--list` and in the JSON result. |
| `DependsOn` | IDs that must be PASS first. |

## Optional hooks

`Setup(e *experiment.E) error` and `Teardown(e *experiment.E)` are optional. A typo in their names silently disables them, so check each one at compile time, for example `var _ experiment.Setuper = (*EchoTwice)(nil)`. A Setup error skips Run and gives FAIL. Teardown always runs, even after a Setup error or a panic.

## Statuses

- PASS: the step passed.
- FAIL: the step returned an error or panicked, or Setup returned an error.
- PARTIAL: `e.Partial`, the step is only partly satisfied.
- SKIP: `e.Skip`, or a dependency is not PASS.

An experimentation takes the worst status of its steps: FAIL, then PARTIAL, then PASS. It is SKIP with no step or only SKIP steps.

## Logs

Each experimentation writes `<ID>_<name>.txt`, and the run writes `run.txt`. Each line has this format: `[+S][lvl][domain][tx][step] message key=value`.

| Part | Meaning |
|---|---|
| `+S` | Seconds since the start of the run, with 3 decimals. |
| `lvl` | `D`, `I`, `W`, `E` or `F`. `F` (fatal) lines are always written. `--log-level` (`debug`, `info`, `warn` or `error`) sets the lowest level written. |
| `domain` | Domain of the experimentation, or `-` in run.txt. |
| `tx` | ID of the experimentation, or `-` in run.txt. |
| `step` | Current step, or `setup`, `run` or `teardown`. In run.txt: `select`, `order`, `requires` or `summary`. `-` when not applicable. |
| message | Free text on one line, with `key=value` data. A multi-line message gives one line for each line. |

Excerpt of `results/T2_echo-twice.txt` (`--log-level debug`):
```text
[+0.003s][I][demo][T2][-] experimentation start name=echo-twice description="two echo calls"
[+0.003s][I][demo][T2][setup] phase start
[+0.003s][I][demo][T2][setup] preparing
[+0.003s][I][demo][T2][setup] phase end status=PASS duration_ms=0
[+0.003s][I][demo][T2][run] phase start
[+0.003s][I][demo][T2][first] exec start name=echo cmd="echo one"
```
Excerpt of `results/run.txt`:
```text
[+0.000s][I][-][-][select] selection domains=[demo] ids=[] count=2
[+0.000s][I][-][-][order] order ids="[T1 T2]"
```
Filter one experimentation: `grep '\]\[T2\]\[' results/*.txt`

## Dependencies

`Config.Requires` lists other experiment programs. Each one needs a `results/` directory without FAIL. A failed requirement stops the run with exit code 2, and `--ignore-requires` skips the check.

## Command line

Flags: `--domain a,b` (run only these domains), `--id T1,T3` (run only these IDs), `--list` (list and exit), `--results dir` (default `results`), `--log-level level`, `--ignore-requires`, `--verbose` (also log to stderr), and `--exec-timeout d` (stop `e.Exec` commands after `d`). `0` means no limit.

Exit codes: 0 when no experimentation is FAIL, 1 when one is FAIL, 2 on a usage or configuration error.

## Result files

Each run writes `<ID>_<name>.json` for each experimentation, plus `run.txt`, `summary.json` and `summary.md`. Shortened result JSON:

```json
{"id": "T2", "status": "PARTIAL",
 "steps": [{"name": "second", "status": "PARTIAL", "reason": "only one echo checked"}]}
```

## Life of one experimentation

```mermaid
stateDiagram-v2
    [*] --> Setup
    Setup --> Run: no error
    Setup --> Teardown: error gives FAIL
    Run --> Teardown
    Teardown --> [*]
```
