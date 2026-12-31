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

## Other systems

| System | Status |
|---|---|
| Linux arm64 and x64, with [KVM](other-installs.md#linux) | Should work, not tested: the CLI runs, but no sandbox was started |
| macOS on Intel | Not supported: msb has no library for it |
| Windows | Not supported |

The Linux archives need glibc 2.28 or later. The records of the tests are in the branch
[`experimentations`](https://github.com/axnic/la-boiste/tree/experimentations/verification).
