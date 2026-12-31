# Compatibility

The versions that la boiste was tested with. Tested means that a sandbox ran on that system.

## Tested

| la boiste | msb | System | Status |
|---|---|---|---|
| v0.6.0 and later | 0.8.7 | macOS 27, Apple Silicon | Tested |
| v0.0.1 to v0.5.3 | 0.8.5 | macOS 27, Apple Silicon | Tested |

**The latest known tested msb version is 0.8.7.** Not each release of la boiste had a complete test.

## Other msb versions

| msb | Status |
|---|---|
| Other 0.8.x | Should work, not tested |
| 0.9 and later | Not known |

You can use the latest msb. If a sandbox fails with it, [install the tested version](day-2/update.md#msb).
`la-boiste doctor` shows your version and warns when it is not the tested one.

## Boistefile format

`schema: 1` at the top of a Boistefile names the version of its format: the fields and the library
`la-boiste.dev/boiste`. `la-boiste init` writes it. Without it, the CLI reads the file as its own version.

| `schema` | la boiste |
|---|---|
| 1 | v0.9.0 and later |
| No field | v0.8.7 and earlier: they refuse `schema` |

The number grows with a change that refuses a valid file or gives it another meaning. A new optional field, or a new
product of the library, does not change it.

- **Before v1.0**, a CLI reads one version. With another one, it stops and says what to do: update the CLI, or change
  the file as the release notes say.
- **From v1.0**, a new version of the format comes with a major release only. That release also reads the version
  before it, with a warning.

la boiste never changes your file. A change of the format that opens more access asks for
[an approval](security/README.md#approval), like each change.

## Other systems

| System | Status |
|---|---|
| Linux arm64 and x64, with [KVM](other-installs.md#linux) | Should work, not tested: the CLI runs, but no sandbox was started |
| macOS on Intel | Not supported: msb has no library for it |
| Windows | Not supported |

The Linux archives need glibc 2.28 or later. The records of the tests are in the branch
[`experimentations`](https://github.com/axnic/la-boiste/tree/experimentations/verification).
