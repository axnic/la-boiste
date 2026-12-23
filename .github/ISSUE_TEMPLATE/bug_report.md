---
name: Bug report
about: Report unexpected or incorrect la-boiste behavior
labels: bug
---

# Bug report

Remove tokens, API keys and credentials from everything that you paste below (logs, `la-boiste
status`, `Boistefile.cue`, environment variables). Report a security vulnerability through a
[private advisory](https://github.com/axnic/la-boiste/security/advisories/new), not here.

## la-boiste version

Output of `la-boiste --version`, or the commit for a local build.

## Host

Operating system, version and processor. Only macOS on Apple Silicon (arm64) is tested.
Linux is not known to work. See
[Compatibility](https://github.com/axnic/la-boiste/blob/main/README.md#compatibility).

## msb version

Output of `msb --version`.

## Configuration

The part of `Boistefile.cue` that is related to the problem.

## Command run

The exact command, with its flags (for example `la-boiste start quickstart`).

## Expected behavior

## Actual behavior

The output of the command. For a failed start, add the end of the Daemon log
(`la-boiste logs <name>`).

## Minimal reproduction

Does the problem occur with a minimal `Boistefile.cue`, for example
[examples/smoke](https://github.com/axnic/la-boiste/tree/main/examples/smoke) with only the
related part added? If you did not try it, say so.
