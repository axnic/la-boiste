# Pull request

## What this changes and why

## Related

Issue that this relates to, if any:

## How this was tested

- [ ] `mise run ci` (build, unit tests, coverage floor)
- [ ] `mise run lint` (every linter of `hk.pkl`)
- [ ] `mise run test:e2e` on a Host with msb, if the change touches a MicroVM, the Daemon or a
      service (see
      [CONTRIBUTING.md](https://github.com/axnic/la-boiste/blob/main/CONTRIBUTING.md#tests))

Or manual steps, if the checks above do not cover the change:

## Checklist

- [ ] Commit messages follow the [gitsym](https://github.com/axnic/gitsym) convention
      (`type[scope]: Subject`)
- [ ] Commits are signed
- [ ] Docs updated if the behavior changed
