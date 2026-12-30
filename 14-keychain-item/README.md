---
title: POC - Keychain items of msb for secrets
status: run done
date: 2026-12-24
author: Alexandre
---

# POC - Keychain items of msb for secrets

> [!NOTE]\
> With msb 0.8.5, `start` wrote one item in the login keychain for each secret, and the item held the value of the secret. A Boistefile with no `secrets` made no item. La boiste deleted the items when it replaced the sandbox. `msb remove` asked the user first: with **Deny**, the items stayed. See [RESULT.md](RESULT.md).

## Why

At `start`, macOS can ask for the keychain password for the item `dev.microsandbox.managed-secret`. [Troubleshooting](https://github.com/axnic/la-boiste/blob/30ab79bfba207c4a177b3f26397abd6ece10f0ab/docs/cli/troubleshooting.md#macos-asks-for-the-keychain-password-at-each-start) gave the content of the item as not verified.

The questions: when does msb write an item, what does the item hold, and when does the item go away?

## Limits

- One Mac, msb 0.8.5, CLI from commit `8b2da7d`.
- The test cannot read the text of a dialog, and it does not record the click. The button comes from the result of the command and from the statement of the user.
- `la-boiste remove` is not tested: it writes in the real `~/.microsandbox`.
- A new version of la boiste (a new binary) with items that exist is not tested.
- A change of the value of a secret, with no other change, is not tested.
- The test does not separate the creation of the sandbox from its boot: `la-boiste start` does the two.

## How to run it again

You need macOS on Apple Silicon, `go`, `swiftc`, `gh` (signed in), `curl` and network access. **macOS opens keychain dialogs during the test: stay at the screen.** Run the steps of [run.sh](run.sh) in this order, with one new folder for all of them:

```sh
E=$(mktemp -d /private/tmp/x14.XXXXXX)
for s in setup nosecrets one read two cycle repeat replace cleanup; do
    sh run.sh "$E" "$s"
done
rm -rf "$E"
```

The tests are in [DESIGN.md](DESIGN.md). The logs are in [results/](results/).
