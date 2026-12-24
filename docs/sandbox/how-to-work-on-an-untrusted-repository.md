# How to work on a repository that you do not trust

This guide shows the most closed path to let an agent work on code that you do not trust. It holds the steps and the links only: each fact is on the linked page.

## Before you start

- la boiste is installed. See [Install](../../README.md#install).
- Read [the threat](../security-model.md#the-threat) and [What stays open](../../README.md#what-stays-open).

## Steps

1. Clone the repository on the Host. Do not open the clone in an editor, and do not run anything in it (see [Volumes and Host files](../security-model.md#volumes-and-host-files)).
2. Write a closed Boistefile in its own folder, with its own `name` and volumes. Do not add a forge host. Start from [Your first sandbox with Claude Code](../getting-started.md#step-2-write-the-configuration), and remove the rule `registry.npmjs.org:443` (a class A host: see [Hosts that any third party can use](../security-model.md#hosts-of-the-helpers-that-any-third-party-can-use)).
3. Set `strict: true` on the sandbox (see [Strict mode](network-reference.md#strict-mode)).
4. If the test suite needs dependencies, install them in the image build, so that the sandbox needs no registry at run time (not known). The install scripts then run in the build, with the hosts of `build_allow_outbound`, and the build list of a managed image holds class A hosts (see [Hosts that any third party can use](../security-model.md#hosts-of-the-helpers-that-any-third-party-can-use)). See [Building your own sandbox image](tutorial-custom-image.md).
5. If the agent needs a key or an MCP server, see [Secrets reference](secrets.md#the-secrets-field) first: each one is a channel that you open. Do not add one that the work does not need.
6. Run `la-boiste check`, then list what the agent can reach: [How to describe the access of an environment](how-to-describe-the-access-of-an-environment.md).
7. The code that you run can read the sign-in token of the agent CLI. Use an account or a key that you can revoke (see [Sign-in of an agent CLI](secrets.md#sign-in-of-an-agent-cli)).
8. Run `la-boiste start`.
9. Move the code in and the work out with no forge: [Files and code in and out with no forge](../cli/commands.md#files-and-code-in-and-out-with-no-forge). Fetch with `git fetch --no-tags`, and read the changes before you check them out.
10. After the work, remove the environment and its volumes: [How to remove a sandbox](how-to-remove-a-sandbox.md). Then revoke the session of the agent CLI at its provider.

## Related

- [Known limits](../security-model.md#known-limits)
