# POC - Design of the keychain test

## Environment

The [quickstart example](https://github.com/axnic/la-boiste/blob/30ab79bfba207c4a177b3f26397abd6ece10f0ab/examples/quickstart/Boistefile.cue). The [script](run.sh) adds one line for each secret. The value of each secret is a random dummy value `lbexp-dummy-...` in a file of the folder of the experiment, with `sendTo: ["api.anthropic.com"]`.

## Isolation

`MSB_HOME` and `XDG_RUNTIME_DIR` are in the folder of the experiment, as in [experiment 13](../13-update-msb/DESIGN.md#isolation). `HOME` is not redirected, because the login keychain needs the session of the user. It is redirected only for the install script of msb. The release assets of msb are verified with `gh release verify-asset`.

## Keychain

- The script lists the items of the service `dev.microsandbox.managed-secret` with `security dump-keychain`: account and dates only, no data.
- A list before the test gives the items that exist. Their data is never read, and their accounts are not in the logs.
- A new item is attributed to the test only if a UUID of its account is in the `MSB_HOME` of the experiment.
- The script reads the data of new items only, and it writes the length and the result of the comparison, not the value.
- The cleanup deletes the attributed items only, then compares the list with the first list.

## Dialogs

The script looks for the dialog of macOS while `start` and `msb remove` run. The first steps looked for the process `SecurityAgent`. This process can run with no dialog, so the script now counts the windows of `SecurityAgent` on the screen.

## Tests

| Step | Actions | Question |
|---|---|---|
| `nosecrets` | `check`, `start`, `stop`, `start` | With no `secrets`: an item or a dialog? |
| `one` | 1 secret, `start` | How many items? |
| `read` | Read the new items with `security` | What does an item hold? |
| `two` | 2 secrets, `start` | How many items? What occurs to the first one? |
| `cycle` | `stop`, `start`, same file | Do `stop` or a second `start` change the items? |
| `remove` | `msb remove` of the sandbox, then of `lb-builder` | Do the items stay? |
| `repeat` | New sandbox with 2 secrets, `msb remove` | The same question, with no read before |
| `replace` | Remove the secrets from the file, `start` | Does la boiste delete the items of the sandbox that it replaces? |
| `cleanup` | Delete the items of the test | Is the keychain as before? |
