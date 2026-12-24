---
title: POC - Results of the keychain test
status: run done
date: 2026-12-24
author: Alexandre
---

# POC - Results of the keychain test

## Context of the run

| Item | Value |
|---|---|
| Date | 2026-12-24 |
| Host | Apple Silicon, macOS 27.2.1 (26B131) |
| msb | 0.8.5, release assets verified |
| CLI | commit `8b2da7d`, Go SDK 0.8.5 |
| Items of the service before the test | 6 |

## No `secrets`

`start` made no item, with a new sandbox and with a stopped sandbox. `SecurityAgent` did not run during the two starts, so there was no dialog. Log: [nosecrets](results/nosecrets.log).

## With `secrets`

| Case | Items of the test | Log |
|---|---|---|
| 1 secret, `start` creates the sandbox | 1 | [one](results/one.log) |
| 2 secrets, `start` replaces the sandbox | 2 new, the first one is deleted | [two](results/two.log) |
| `stop` | 2, no change | [cycle](results/cycle.log) |
| `start` of the same sandbox | 2, same accounts and same dates | [cycle](results/cycle.log) |

- The creation date of an item is the second of the `start` that created the sandbox.
- No dialog came during the starts of `one`, `two` and `cycle`.
- Account `msb-managed/<uuid1>/<uuid2>/<uuid3>`: `uuid1` was the same for all items of the test, `uuid2` was new for each new sandbox, and `uuid3` was different for each item.

## Content of an item

The data of each item that the test read was the same as the dummy value of one secret, with the same length (28) and no other data. Each of the 2 secrets had its own item. Logs: [one](results/one.log), [two](results/two.log), [read2](results/read2.log).

## Removal

| Action | Dialog | Items of the sandbox |
|---|---|---|
| `la-boiste start` that replaces the sandbox ([two](results/two.log), [replace](results/replace.log)) | none | deleted |
| `msb remove`, button **Allow** | yes | deleted |
| `msb remove`, button **Deny** | yes | stay |
| `msb remove` of `lb-builder` ([remove](results/remove.log)) | not measured | the item that stayed does not change |

With **Deny**, `msb remove` still showed `Removed` and ended with exit code 0. The item then has no sandbox.

The dialog for `msb remove` and not for la boiste is probably because the two are different programs, and the item was written for la boiste. This cause is not verified.

## Dialogs of the run

The text of the dialogs is not known. The number of dialogs for each command is one for each item, deduced from the items that stayed. The user was busy and pressed **Deny** 5 times. This agrees with the 5 items that stayed.

| Command (time, UTC) | Duration | Button (from the result) | Evidence |
|---|---|---|---|
| `security find-generic-password` of `two` (09:14), 2 items | 10 s, 7 s | allowed: the value came back. A dialog is probable, not confirmed | [two](results/two.log) |
| `msb remove` of `remove` (09:15) | 14.1 s | 1 **Allow**, 1 **Deny** | [remove](results/remove.log) |
| `msb remove`, first `repeat` (09:16) | 3.0 s | 2 **Deny** | [repeat1](results/repeat1.log) |
| `msb remove`, second `repeat` (09:17) | 2.9 s | 2 **Deny** | [repeat2](results/repeat2.log) |
| `msb remove`, third `repeat` (09:17) | 40.8 s | 2 **Allow** | [repeat3](results/repeat3.log) |
| `msb remove`, fourth `repeat` (09:19), after the user was told | 6.0 s | 2 **Allow** | [repeat4](results/repeat4.log) |

A later read of the same items with `security` returned in 0 s ([read2](results/read2.log)).

## Cleanup

The script deleted the 5 items that stayed, with `security delete-generic-password`, with no dialog. The list of items was then the same as before the test. No file changed in the real `~/.microsandbox`. Log: [cleanup](results/cleanup.log).

## Conclusion

- No `secrets`: no item and no dialog.
- One item for each secret, written when `start` creates the sandbox. The item holds the value of the secret.
- The items stay after `stop`. La boiste deletes them when it replaces the sandbox.
- `msb remove` needs the approval of the user to delete them.
- `la-boiste remove` is not tested.

The cause of the old items on this Host, whose sandbox does not exist, is not known.

## Notes on the run

- `SecurityAgent` in the logs: the first steps, up to `repeat2`, counted the process. `repeat3` and later count the windows. The logs keep the two forms.
- The logs of `repeat1` and `repeat2` show the process `SecurityAgent` during `start`. The process is not proof of a dialog, and no window came during the starts of `repeat3`, `repeat4` and `replace`.
- The user name is replaced by `<user>` where it occurs.
